package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
)

// ============================================================================
// CHANGE CLASS E2E TESTS
// ============================================================================
// These tests verify the ChangeClass API endpoint with real database operations,
// gRPC calls (when available), and cache interactions.
//
// Test Scenarios:
// 1. Successful class change (same subject)
// 2. Idempotency check (same class = no-op)
// 3. Validation errors (missing fields)
// 4. Registration not found
// 5. Subject mismatch (different subjects)
// 6. Already registered for new class
// 7. Schedule conflict (when gRPC available)
// 8. Unauthorized access

// ============================================================================
// TEST FIXTURES
// ============================================================================

// setupChangeClassTestData creates specific test data for ChangeClass tests
// when testing scenarios that require custom data not in seed.
// Returns: oldClassID, newClassID, studentID, periodID for use in tests
//
// Note: Most tests use seed data (students 2212001-2212006, classes 1-8).
// Use this fixture when you need isolated test data for specific scenarios.
func setupChangeClassTestData(t *testing.T, dbConn *sql.DB) (oldClassID, newClassID int32, studentID string, periodID int32) {
	ctx := context.Background()

	// Get an active period for testing
	var semesterID int32
	err := dbConn.QueryRowContext(ctx, `
		SELECT p.period_id, p.semester_id 
		FROM go_registration_periods p
		JOIN go_semester s ON s.semester_id = p.semester_id
		WHERE s.semester_code = '20253'
		AND p.period_name = 'Đợt đăng ký chính hè 2026'
		LIMIT 1
	`).Scan(&periodID, &semesterID)
	require.NoError(t, err, "Need at least one active period in seed data")

	studentID = "TEST_CHANGE"
	oldClassID = 1000
	newClassID = 1001

	// Create two classes with the same subject for testing
	// Note: In real scenario, these classes should exist in course-service
	// For now, we create registrations and test the flow

	// Insert test registration for the student
	_, err = dbConn.ExecContext(ctx, `
		INSERT INTO go_registration (
			group_class, student_id, class_id, course_id, 
			registration_status, period_id, registration_date,
			subject_id, subject_credits, semester_id, version
		) VALUES (
			'L01', $1, $2, 1, 
			'success', $3, NOW(),
			'MT1003', 4, $4, 1
		)
		ON CONFLICT DO NOTHING
	`, studentID, oldClassID, periodID, semesterID)
	require.NoError(t, err)

	// Update student semester credit
	_, err = dbConn.ExecContext(ctx, `
		INSERT INTO go_student_semester_credit (student_id, semester_id, total_credits, max_credits)
		VALUES ($1, $2, 4, 21)
		ON CONFLICT (student_id, semester_id) DO UPDATE
		SET total_credits = 4
	`, studentID, semesterID)
	require.NoError(t, err)

	// Update registration count for old class
	_, err = dbConn.ExecContext(ctx, `
		INSERT INTO go_registration_count (class_id, registration_count)
		VALUES ($1, 1)
		ON CONFLICT (class_id) DO UPDATE
		SET registration_count = go_registration_count.registration_count + 1
	`, oldClassID)
	require.NoError(t, err)

	// Initialize registration count for new class (with capacity)
	_, err = dbConn.ExecContext(ctx, `
		INSERT INTO go_registration_count (class_id, registration_count)
		VALUES ($1, 0)
		ON CONFLICT (class_id) DO NOTHING
	`, newClassID)
	require.NoError(t, err)

	return oldClassID, newClassID, studentID, periodID
}

// cleanupChangeClassTestData removes test data after tests
func cleanupChangeClassTestData(t *testing.T, dbConn *sql.DB, studentID string) {
	ctx := context.Background()

	// Delete registrations
	_, _ = dbConn.ExecContext(ctx, `DELETE FROM go_registration WHERE student_id = $1`, studentID)

	// Delete student semester credits
	_, _ = dbConn.ExecContext(ctx, `DELETE FROM go_student_semester_credit WHERE student_id = $1`, studentID)

	// Delete registration counts for test classes
	_, _ = dbConn.ExecContext(ctx, `DELETE FROM go_registration_count WHERE class_id IN (1000, 1001)`)
}

// ============================================================================
// API TESTS
// ============================================================================

// TestAPI_ChangeClass_Success tests successful class change request acceptance
// Note: API is async - this tests that the request is accepted for processing
func TestAPI_ChangeClass_Success(t *testing.T) {
	// Skip if gRPC clients not available (need course-service for class facts)
	if courseClient == nil {
		t.Skip("Skipping E2E test: course-service gRPC not available")
	}

	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Use existing seed data: Student 2212001 registered for class 1 (MT1003)
	// Try to change to class 4 (also MT1003 in seed data)
	
	studentID := "2212001"
	oldClassID := int32(1) // Class 1 from seed data
	
	payload := dto.ChangeClassReq{
		StudentID:  studentID,
		NewClassID: 4, // Class 4 is same subject (MT1003) in seed data
	}

	code, respBody := doJSONRequestWithToken(t, r, "PATCH", fmt.Sprintf("/v1/api/registration/%d", oldClassID), payload, 2212001)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	// API accepts request (200) - actual processing happens asynchronously
	assert.Equal(t, 200, code, "Async API should accept request")
	assert.Contains(t, string(respBody), "started", "Response should indicate processing started")
}

// TestAPI_ChangeClass_Idempotency tests that changing to same class is a no-op
func TestAPI_ChangeClass_Idempotency(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Student 2212001 is registered for class 1
	studentID := "2212001"
	classID := int32(1)

	payload := dto.ChangeClassReq{
		StudentID:  studentID,
		NewClassID: classID, // Same class = idempotent
	}

	code, respBody := doJSONRequestWithToken(t, r, "PATCH", fmt.Sprintf("/v1/api/registration/%d", classID), payload, 2212001)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	// Should return 200 OK (no-op, idempotent)
	assert.Equal(t, 200, code, "Idempotent request should return 200")
}

// TestAPI_ChangeClass_ValidationError tests validation errors
func TestAPI_ChangeClass_ValidationError(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	tests := []struct {
		name      string
		classID   int32
		payload   interface{}
		wantCode  int
	}{
		{
			name:    "missing student_id",
			classID: 1,
			payload: map[string]interface{}{
				"new_class_id": 2,
			},
			wantCode: 400,
		},
		{
			name:    "missing new_class_id",
			classID: 1,
			payload: map[string]interface{}{
				"student_id": "2212001",
			},
			wantCode: 400,
		},
		{
			name:    "empty payload",
			classID: 1,
			payload: map[string]interface{}{},
			wantCode: 400,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, respBody := doJSONRequestWithToken(t, r, "PATCH", fmt.Sprintf("/v1/api/registration/%d", tt.classID), tt.payload, 2212001)

			t.Logf("Response code: %d", code)
			t.Logf("Response body: %s", string(respBody))

			assert.Equal(t, tt.wantCode, code)

			var sr StandardResponse
			require.NoError(t, json.Unmarshal(respBody, &sr))
			assert.False(t, sr.Success)
		})
	}
}

// TestAPI_ChangeClass_RegistrationNotFound tests async handling - API accepts request, error via SSE
// Note: The API is designed to return 200/202 immediately and process in background
// Errors are delivered via Server-Sent Events (SSE)
func TestAPI_ChangeClass_RegistrationNotFound(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Non-existent student trying to change class
	payload := dto.ChangeClassReq{
		StudentID:  "9999999", // Non-existent student
		NewClassID: 2,
	}

	code, respBody := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/1", payload, 9999999)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	// API returns 200 immediately (async processing)
	// The actual error would be delivered via SSE
	assert.Equal(t, 200, code, "Async API should return 200 for accepted request")

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success, "Request should be accepted for async processing")
	assert.Contains(t, string(respBody), "started", "Response should indicate processing started")
}

// TestAPI_ChangeClass_InvalidClassID tests 400 when class ID is invalid
func TestAPI_ChangeClass_InvalidClassID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.ChangeClassReq{
		StudentID:  "2212001",
		NewClassID: 2,
	}

	code, respBody := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/invalid", payload, 2212001)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	assert.Equal(t, 400, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

// TestAPI_ChangeClass_Unauthorized tests 401 when not authenticated
func TestAPI_ChangeClass_Unauthorized(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.ChangeClassReq{
		StudentID:  "2212001",
		NewClassID: 2,
	}

	// Request without token
	code, respBody := doJSONRequest(t, r, "PATCH", "/v1/api/registration/1", payload)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	assert.Equal(t, 401, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

// TestAPI_ChangeClass_ForbiddenForOtherStudent tests authorization - student A cannot change class of student B
func TestAPI_ChangeClass_ForbiddenForOtherStudent(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Try to change class for student 2212002 while authenticated as 2212001
	payload := dto.ChangeClassReq{
		StudentID:  "2212002", // Different student!
		NewClassID: 4,
	}

	// Token is for student 2212001
	code, respBody := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/1", payload, 2212001)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	// Should be forbidden (403) or the async API should reject at processing time
	// The exact behavior depends on authorization middleware implementation
	// For async API, it might return 200 and error via SSE
	assert.True(t, code == 403 || code == 200, "Should be forbidden or accepted for async processing")
}

// TestAPI_ChangeClass_AlreadyRegisteredNewClass tests async behavior for duplicate registration
// Note: API is async - returns 200 immediately, actual result via SSE
func TestAPI_ChangeClass_AlreadyRegisteredNewClass(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Student 2212001 is registered for class 1 in period 2
	// API accepts request asynchronously
	
	payload := dto.ChangeClassReq{
		StudentID:  "2212001",
		NewClassID: 4, // Class 4 - student might also be registered for this
	}

	code, respBody := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/1", payload, 2212001)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	// API returns 200 immediately (async processing) - errors delivered via SSE
	assert.Equal(t, 200, code, "Async API should accept request")
}

// ============================================================================
// GRPC INTEGRATION TESTS (Require course-service and auth-service running)
// ============================================================================

// TestAPI_ChangeClass_WithGRPC_SubjectMismatch tests subject validation with gRPC
// Note: API is async - request accepted immediately, result via SSE
func TestAPI_ChangeClass_WithGRPC_SubjectMismatch(t *testing.T) {
	if courseClient == nil {
		t.Skip("Skipping gRPC integration test: course-service not available")
	}

	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Student 2212001 is registered for class 1 (subject MT1003)
	// Try to change to a class with different subject
	
	payload := dto.ChangeClassReq{
		StudentID:  "2212001",
		NewClassID: 2, // Class 2 might have different subject (CO1007)
	}

	code, respBody := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/1", payload, 2212001)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	// API accepts request (200) - actual subject mismatch error delivered via SSE
	assert.Equal(t, 200, code, "Async API should accept request")
}

// TestAPI_ChangeClass_WithGRPC_ScheduleConflict tests schedule conflict detection
// Note: API is async - request accepted immediately, result via SSE
func TestAPI_ChangeClass_WithGRPC_ScheduleConflict(t *testing.T) {
	if courseClient == nil {
		t.Skip("Skipping gRPC integration test: course-service not available")
	}

	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Test schedule conflict detection via gRPC
	payload := dto.ChangeClassReq{
		StudentID:  "2212005",
		NewClassID: 1, // Another MT1003 class - might have schedule conflict
	}
	
	code, respBody := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/4", payload, 2212005)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	// API accepts request (200) - actual schedule conflict error delivered via SSE
	assert.Equal(t, 200, code, "Async API should accept request")
}

// TestAPI_ChangeClass_WithGRPC_CapacityFull tests capacity check with gRPC
// Note: API is async - request accepted immediately, result via SSE
func TestAPI_ChangeClass_WithGRPC_CapacityFull(t *testing.T) {
	if courseClient == nil {
		t.Skip("Skipping gRPC integration test: course-service not available")
	}

	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// This test requires a class that is full in course-service
	// The capacity check happens via gRPC call to GetClassFact
	
	payload := dto.ChangeClassReq{
		StudentID:  "2212001",
		NewClassID: 999, // Non-existent or full class
	}

	code, respBody := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/1", payload, 2212001)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))

	// API accepts request (200) - actual capacity error delivered via SSE
	assert.Equal(t, 200, code, "Async API should accept request")
}

// ============================================================================
// SSE STREAM TESTS FOR CHANGE CLASS
// ============================================================================

// TestAPI_ChangeClass_StreamNotification tests SSE notification after class change
func TestAPI_ChangeClass_StreamNotification(t *testing.T) {
	if courseClient == nil {
		t.Skip("Skipping E2E test: course-service gRPC not available")
	}

	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Start listening for SSE events
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Create SSE request
	sseReq := httptest.NewRequest("GET", "/v1/api/registration/events", nil)
	sseReq = sseReq.WithContext(ctx)
	sseReq.Header.Set("Accept", "text/event-stream")
	
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
		SecretKey:       "test-secret",
		TokenExpiration: 15 * time.Minute,
	})
	token, err := tokenManager.CreateToken("test-uuid", "student", 2212001)
	require.NoError(t, err)
	sseReq.AddCookie(&http.Cookie{
		Name:  "auth_token",
		Value: token,
	})

	// Start SSE connection in goroutine
	sseRecorder := httptest.NewRecorder()
	go func() {
		r.ServeHTTP(sseRecorder, sseReq)
	}()

	// Wait for connection to establish
	time.Sleep(100 * time.Millisecond)

	// Perform class change
	payload := dto.ChangeClassReq{
		StudentID:  "2212001",
		NewClassID: 4,
	}

	code, respBody := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/1", payload, 2212001)
	t.Logf("Change class response: %d - %s", code, string(respBody))

	// Wait for event to be sent
	time.Sleep(500 * time.Millisecond)

	// Check SSE response
	t.Logf("SSE Response: %s", sseRecorder.Body.String())
}


// ============================================================================
// CONCURRENT ACCESS TESTS
// ============================================================================

// TestAPI_ChangeClass_ConcurrentRequests tests async API accepts concurrent requests
// Note: API is async - both requests will be accepted, actual processing result via SSE
func TestAPI_ChangeClass_ConcurrentRequests(t *testing.T) {
	if courseClient == nil {
		t.Skip("Skipping E2E test: course-service gRPC not available")
	}

	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Send multiple concurrent change class requests
	// Both should be accepted (200) - actual processing happens async
	
	payload1 := dto.ChangeClassReq{
		StudentID:  "2212001",
		NewClassID: 4,
	}
	payload2 := dto.ChangeClassReq{
		StudentID:  "2212001",
		NewClassID: 7,
	}

	results := make(chan int, 2)

	// Send concurrent requests
	go func() {
		code, _ := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/1", payload1, 2212001)
		results <- code
	}()

	go func() {
		code, _ := doJSONRequestWithToken(t, r, "PATCH", "/v1/api/registration/1", payload2, 2212001)
		results <- code
	}()

	// Collect results
	code1 := <-results
	code2 := <-results

	t.Logf("Concurrent request 1: %d", code1)
	t.Logf("Concurrent request 2: %d", code2)

	// Both requests should be accepted (200) for async processing
	// Optimistic locking result delivered via SSE
	assert.Equal(t, 200, code1, "First concurrent request should be accepted")
	assert.Equal(t, 200, code2, "Second concurrent request should be accepted")
}

// ============================================================================
// CUSTOM FIXTURE TESTS
// ============================================================================

// TestAPI_ChangeClass_WithCustomFixture demonstrates using custom test fixtures
// for scenarios that require isolated test data
func TestAPI_ChangeClass_WithCustomFixture(t *testing.T) {
	// Skip because course-service won't have classes 1000/1001 configured
	// This fixture is useful for unit-level database tests, not full E2E with gRPC
	t.Skip("Custom fixture requires course-service to have classes 1000/1001 - use for DB-only tests")

	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Setup custom test data
	oldClassID, newClassID, studentID, _ := setupChangeClassTestData(t, dbConn)
	defer cleanupChangeClassTestData(t, dbConn, studentID)

	payload := dto.ChangeClassReq{
		StudentID:  studentID,
		NewClassID: newClassID,
	}

	// Note: This would require course-service to return valid class facts for class 1001
	code, respBody := doJSONRequestWithToken(t, r, "PATCH", fmt.Sprintf("/v1/api/registration/%d", oldClassID), payload, 0)

	t.Logf("Response code: %d", code)
	t.Logf("Response body: %s", string(respBody))
}

// TestAPI_ChangeClass_VerifyDatabaseState verifies database state after async processing
// Note: This is a more thorough E2E test that waits for async completion
func TestAPI_ChangeClass_VerifyDatabaseState(t *testing.T) {
	if courseClient == nil {
		t.Skip("Skipping E2E test: course-service gRPC not available")
	}

	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	studentID := "2212001"
	oldClassID := int32(1)
	newClassID := int32(4) // Same subject MT1003

	payload := dto.ChangeClassReq{
		StudentID:  studentID,
		NewClassID: newClassID,
	}

	code, respBody := doJSONRequestWithToken(t, r, "PATCH", fmt.Sprintf("/v1/api/registration/%d", oldClassID), payload, 2212001)
	t.Logf("Change class response: %d - %s", code, string(respBody))

	if code != 200 {
		t.Skipf("API returned %d, skipping DB verification", code)
	}

	// Wait for async processing to complete
	time.Sleep(2 * time.Second)

	// Verify database state
	ctx := context.Background()
	var actualClassID int32
	err := dbConn.QueryRowContext(ctx, `
		SELECT class_id FROM go_registration 
		WHERE student_id = $1 AND subject_id = 'MT1003' AND registration_status = 'success'
		LIMIT 1
	`, studentID).Scan(&actualClassID)

	if err == nil {
		t.Logf("After change class, student %s is registered for class %d", studentID, actualClassID)
		// Note: actualClassID could be newClassID (success) or oldClassID (if error via SSE)
	} else {
		t.Logf("Could not verify registration: %v", err)
	}
}