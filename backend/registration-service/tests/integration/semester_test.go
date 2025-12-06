package integration

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
)

// ============================================================================
// SEMESTER TESTS
// ============================================================================

func TestAPI_CreateSemester_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.CreateSemesterReq{
		SemesterCode: "20263",
		SemesterName: "Học kỳ 3 Năm học 2026-2027",
		StartDate:    time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		EndDate:      time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
		IsActive:     true,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/semester/create", payload)
	assert.Equal(t, 201, code)
	assertSuccess(t, respBody)

	var res dto.CreateSemesterRes
	extractData(t, respBody, &res)
	assert.Equal(t, "20263", res.SemesterCode)
	assert.Equal(t, "Học kỳ 3 Năm học 2026-2027", res.SemesterName)
	assert.True(t, res.IsActive)
}

func TestAPI_CreateSemester_InvalidData(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Missing required fields
	payload := map[string]interface{}{
		"semester_code": "20263",
		// Missing semester_name, start_date, end_date
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/semester/create", payload)
	assert.Equal(t, 400, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	assert.NotNil(t, sr.Error)
}

func TestAPI_ListSemesters_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/semester/", nil)
	assert.Equal(t, 200, code)
	assertSuccess(t, respBody)

	var res dto.SemestersRes
	extractData(t, respBody, &res)
	// From seed data, we should have at least 3 semesters
	assert.Greater(t, len(res.Semesters), 0)
}

func TestAPI_GetSemesterByID_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Using semester ID from seed data (20251 typically gets ID 1)
	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/semester/1", nil)
	assert.Equal(t, 200, code)
	assertSuccess(t, respBody)

	var res dto.SemesterRes
	extractData(t, respBody, &res)
	assert.Greater(t, res.SemesterID, int32(0))
}

func TestAPI_GetSemesterByID_NotFound(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, _ := doJSONRequest(t, r, "GET", "/v1/api/semester/99999", nil)
	// Could be 404 or 400 depending on implementation
	assert.True(t, code == 404 || code == 400)
}

func TestAPI_GetSemesterByID_InvalidID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/semester/invalid", nil)
	assert.Equal(t, 400, code)

	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
}

func TestAPI_GetMultipleSemesters(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/semester/", nil)
	assert.Equal(t, 200, code)

	var res dto.SemestersRes
	extractData(t, respBody, &res)
	
	// Verify seed data includes expected semesters
	hasActiveSemester := false
	for _, sem := range res.Semesters {
		if sem.IsActive {
			hasActiveSemester = true
			break
		}
	}
	assert.True(t, hasActiveSemester, "Should have at least one active semester from seed data")
}
