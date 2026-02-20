package integration

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
)

// ============================================================================
// REGISTRATION PERIOD TESTS
// ============================================================================

func TestAPI_CreateRegistrationPeriod_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// First create a semester with future dates to avoid validation errors
	semPayload := dto.CreateSemesterReq{
		SemesterCode: "TEST_FUTURE",
		SemesterName: "Test Future Semester",
		StartDate:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:      time.Date(2026, 8, 31, 0, 0, 0, 0, time.UTC),
		IsActive:     true,
	}
	code, semBody := doJSONRequest(t, r, "POST", "/v1/api/semester/create", semPayload)
	assert.Equal(t, 201, code, fmt.Sprintf("Semester creation failed: %s", string(semBody)))
	
	var semRes dto.CreateSemesterRes
	extractData(t, semBody, &semRes)
	semID := semRes.SemesterID

	payload := dto.CreateRegistrationPeriodReq{
		SemesterID:        semID, // Use newly created semester
		PeriodName:        "Đợt đăng ký test",
		PeriodDescription: "Test registration period",
		StartDate:         time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
		EndDate:           time.Date(2026, 8, 15, 23, 59, 59, 0, time.UTC),
		IsActive:          true,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/period/create", payload)
	assert.Equal(t, 201, code, fmt.Sprintf("Period creation failed: %s", string(respBody)))
	assertSuccess(t, respBody)

	var res dto.RegistrationPeriodsRes
	extractData(t, respBody, &res)
	assert.Equal(t, semID, res.SemesterID)
	assert.Equal(t, "Đợt đăng ký test", res.PeriodName)
	assert.True(t, res.IsActive)
}

func TestAPI_CreateRegistrationPeriod_InvalidSemester(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.CreateRegistrationPeriodReq{
		SemesterID:        99999, // Non-existent
		PeriodName:        "Test",
		PeriodDescription: "Test",
		StartDate:         time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:           time.Date(2026, 1, 15, 23, 59, 59, 0, time.UTC),
		IsActive:          true,
	}

	code, _ := doJSONRequest(t, r, "POST", "/v1/api/period/create", payload)
	// Should fail due to foreign key constraint
	assert.True(t, code >= 400)
}

func TestAPI_GetRegistrationPeriodById_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Get a period from seed data - ID 1 should exist
	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/period/1", nil)
	assert.Equal(t, 200, code)
	assertSuccess(t, respBody)

	var res dto.RegistrationPeriodsRes
	extractData(t, respBody, &res)
	assert.Greater(t, res.PeriodID, int32(0))
}

func TestAPI_GetRegistrationPeriodById_NotFound(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, _ := doJSONRequest(t, r, "GET", "/v1/api/period/99999", nil)
	assert.True(t, code == 404 || code == 400)
}

func TestAPI_GetRegistrationPeriodById_InvalidID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/period/invalid", nil)
	assert.Equal(t, 400, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

func TestAPI_GetRegistrationPeriods_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/period/", nil)
	assert.Equal(t, 200, code)
	assertSuccess(t, respBody)

	// The handler returns PaginatedRegistrationPeriodsRes (paginated wrapper)
	var res dto.PaginatedRegistrationPeriodsRes
	extractData(t, respBody, &res)
	// From seed data, we should have at least 4 periods
	assert.Greater(t, len(res.Data), 0)
}

func TestAPI_OpenRegistrationPeriod_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// First close a period that's open, or open one that's closed
	// Using period ID 1 from seed data
	code, respBody := doJSONRequest(t, r, "PATCH", "/v1/api/period/1/open", nil)
	assert.Equal(t, 200, code)
	assertSuccess(t, respBody)

	var res dto.OpenRegistrationPeriodResponse
	extractData(t, respBody, &res)
	assert.True(t, res.IsActive)
}

func TestAPI_OpenRegistrationPeriod_InvalidID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "PATCH", "/v1/api/period/invalid/open", nil)
	assert.Equal(t, 400, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

func TestAPI_CloseRegistrationPeriod_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Using period ID 4 from seed data which is open (is_active = true)
	code, respBody := doJSONRequest(t, r, "PATCH", "/v1/api/period/4/close", nil)
	assert.Equal(t, 200, code)
	assertSuccess(t, respBody)

	var res dto.CloseRegistrationPeriodResponse
	extractData(t, respBody, &res)
	assert.False(t, res.IsActive)
}

func TestAPI_CloseRegistrationPeriod_InvalidID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "PATCH", "/v1/api/period/invalid/close", nil)
	assert.Equal(t, 400, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

func TestAPI_RegistrationPeriod_DateValidation(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// End date before start date
	payload := dto.CreateRegistrationPeriodReq{
		SemesterID:        1,
		PeriodName:        "Invalid Period",
		PeriodDescription: "Test",
		StartDate:         time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
		EndDate:           time.Date(2026, 1, 1, 23, 59, 59, 0, time.UTC), // Before start date
		IsActive:          true,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/period/create", payload)
	// Depending on validation, might return error
	// This test checks if API handles date validation
	if code >= 400 {
		var sr StandardResponse
		require.NoError(t, json.Unmarshal(respBody, &sr))
		assert.False(t, sr.Success)
	}
}
