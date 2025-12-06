package integration

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
)

func TestAPI_GetSchedulesByClassIDs_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Classes 1, 2, 3 exist in seed data with schedules
	payload := dto.GetScheduleByClassIDsReq{
		ClassIDs: []int32{1, 2, 3},
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/schedule/classes", payload)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
	assert.Nil(t, sr.Error)

	var res []dto.GetScheduleRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Greater(t, len(res), 0)
}

func TestAPI_GetSchedulesByClassIDs_Empty(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.GetScheduleByClassIDsReq{
		ClassIDs: []int32{},
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/schedule/classes", payload)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)

	var res []dto.GetScheduleRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Equal(t, 0, len(res))
}

func TestAPI_GetSchedulesByClassIDs_NotFound(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.GetScheduleByClassIDsReq{
		ClassIDs: []int32{9999999},
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/schedule/classes", payload)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)

	var res []dto.GetScheduleRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Equal(t, 0, len(res))
}

func TestAPI_GetSchedulesByStudentIdAndPeriodId_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Using a valid period ID from seed data
	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/schedule/student/2212001/period/2", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
	assert.Nil(t, sr.Error)
}

func TestAPI_GetSchedulesByStudentIdAndPeriodId_InvalidStudentID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/schedule/student/invalid/period/2", nil)
	assert.Equal(t, 400, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	assert.NotNil(t, sr.Error)
}

func TestAPI_GetSchedulesByStudentIdAndPeriodId_InvalidPeriodID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/schedule/student/2212001/period/invalid", nil)
	assert.Equal(t, 400, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	assert.NotNil(t, sr.Error)
}

func TestAPI_GetSchedulesByStudentIdAndPeriodId_NotFound(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/schedule/student/9999999/period/1", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
}
