package integration

import (
	"context"
	"encoding/json"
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
// REGISTRATION TESTS
// ============================================================================

func TestAPI_Enroll_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.RegisterCourseReq{
		StudentId:  "2212006", // Student not in seed data
		CourseId:   1,
		ClassId:    1,
		PeriodId:   1,
		GroupClass: "L01",
		RegistrationDate: time.Date(2025, 8, 20, 14, 30, 0, 0, time.FixedZone("UTC+7", 7*3600)),
	}

	code, respBody := doJSONRequestWithToken(t, r, "POST", "/v1/api/registration/register", payload, 2212006)
	// Should return 202 Accepted for async processing
	assert.Equal(t, 202, code)
	assertSuccess(t, respBody)

	var res dto.EnrollResponse
	extractData(t, respBody, &res)
	assert.Equal(t, "started", res.Status)
	assert.Equal(t, int32(1), res.ClassID)
	assert.Equal(t, int32(1), res.CourseID)
}

func TestAPI_Enroll_AlreadyRegistered(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Student 2212001 is already registered for class 1 in seed data
	payload := dto.RegisterCourseReq{
		StudentId: "2212001",
		CourseId:  1,
		ClassId:   1,
		PeriodId:  2,
		GroupClass: "L03",
		RegistrationDate: time.Date(2025, 8, 20, 14, 30, 0, 0, time.FixedZone("UTC+7", 7*3600)),
	}

	code, respBody := doJSONRequestWithToken(t, r, "POST", "/v1/api/registration/register", payload, 2212001)
	// Should return 409 Conflict or similar error
	assert.True(t, code >= 400)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

func TestAPI_Enroll_InvalidData(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Missing required fields
	payload := map[string]interface{}{
		"student_id": "2212006",
		// Missing course_id, class_id, period_id
	}

	code, respBody := doJSONRequestWithToken(t, r, "POST", "/v1/api/registration/register", payload, 2212006)
	assert.Equal(t, 400, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

func TestAPI_Enroll_Unauthorized(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.RegisterCourseReq{
		StudentId: "2212006",
		CourseId:  1,
		ClassId:   1,
		PeriodId:  2,
		GroupClass: "L01",
		RegistrationDate: time.Date(2025, 8, 20, 14, 30, 0, 0, time.FixedZone("UTC+7", 7*3600)),
	}

	// Request without token
	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/registration/register", payload)
	assert.Equal(t, 401, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

func TestAPI_Withdraw_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Student 2212001 is registered for class 1
	payload := dto.WithdrawCourseReq{
		StudentID: "2212001",
	}

	code, respBody := doJSONRequestWithToken(t, r, "DELETE", "/v1/api/registration/1", payload, 2212001)
	// Should return 202 Accepted for async processing
	assert.Equal(t, 202, code)
	assertSuccess(t, respBody)

	var res dto.WithdrawResponse
	extractData(t, respBody, &res)
	assert.Equal(t, "started", res.Status)
	assert.Equal(t, int32(1), res.ClassID)
	
	// Allow goroutines to complete
	time.Sleep(100 * time.Millisecond)
}

func TestAPI_Withdraw_NotRegistered(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Student 9999999 is not registered
	payload := dto.WithdrawCourseReq{
		StudentID: "9999999",
	}

	code, respBody := doJSONRequestWithToken(t, r, "DELETE", "/v1/api/registration/1", payload, 9999999)
	// Should return 404 or similar error
	assert.True(t, code >= 400)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	
	// Allow goroutines to complete
	time.Sleep(100 * time.Millisecond)
}

func TestAPI_Withdraw_InvalidClassID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.WithdrawCourseReq{
		StudentID: "2212001",
	}

	code, respBody := doJSONRequestWithToken(t, r, "DELETE", "/v1/api/registration/invalid", payload, 2212001)
	assert.Equal(t, 400, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

func TestAPI_Withdraw_Unauthorized(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.WithdrawCourseReq{
		StudentID: "2212001",
	}

	// Request without token
	code, respBody := doJSONRequest(t, r, "DELETE", "/v1/api/registration/1", payload)
	assert.Equal(t, 401, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

// ============================================================================
// STREAM TESTS
// ============================================================================

func TestAPI_StreamStatus_Unauthorized(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Request without token
	code, _ := doJSONRequest(t, r, "GET", "/v1/api/registration/events", nil)
	assert.Equal(t, 401, code)
}

func TestAPI_StreamStatus_Authorized(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Create a context with timeout for SSE stream
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	
	// Request with valid token
	req := httptest.NewRequest("GET", "/v1/api/registration/events", nil)
	req = req.WithContext(ctx)
	req.Header.Set("Content-Type", "application/json")
	
	// Add token
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
		SecretKey:       "test-secret",
		TokenExpiration: 15 * time.Minute,
	})
	token, err := tokenManager.CreateToken("test-uuid", "student", 2212001)
	require.NoError(t, err)
	req.AddCookie(&http.Cookie{
		Name:  "auth_token",
		Value: token,
	})
	
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	code := w.Code
	
	// Should accept connection (200 for streaming)
	// Note: will timeout but should still return 200 before timeout
	assert.Equal(t, 200, code)
}

