package integration

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
)

func TestAPI_GetCourseById_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Course ID 1 exists in seed data
	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/course/1", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
	assert.Nil(t, sr.Error)

	var res dto.GetCourseByIdRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Equal(t, int32(1), res.CourseID)
	assert.Equal(t, "MT1003", res.SubjectID)
}

func TestAPI_GetCourseById_NotFound(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/course/99999", nil)
	assert.Equal(t, 404, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	assert.NotNil(t, sr.Error)
}

func TestAPI_GetCourseById_InvalidID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/course/invalid", nil)
	assert.Equal(t, 400, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	assert.NotNil(t, sr.Error)
}

func TestAPI_GetFullCourseInfoById_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/course/full/1", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
	assert.Nil(t, sr.Error)

	var res dto.GetFullCourseInfoByIdRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Equal(t, int32(1), res.CourseID)
	assert.Equal(t, "MT1003", res.SubjectID)
	// assert.Greater(t, len(res.Classes), 0)
}

func TestAPI_SearchSubjectsByCode_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/subject/search?subject_code=MT1003", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
	assert.Nil(t, sr.Error)

	var res []dto.SearchSubjectRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Greater(t, len(res), 0)
	assert.Equal(t, "MT1003", res[0].SubjectID)
}

func TestAPI_SearchSubjectsByCode_NotFound(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/subject/search?subject_code=NONEXISTENT", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)

	var res []dto.SearchSubjectRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Equal(t, 0, len(res))
}

func TestAPI_CreateCourse_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.CreateCourseReq{
		SubjectID:     "MT1005",
		CourseSemester:    "251",
		CourseCurrentSlot: 0,
		CourseMaxSlot: 100,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/course/create", payload)
	assert.Equal(t, 201, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)

	var res dto.CreateCourseRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Greater(t, res.CourseID, int32(0))
	assert.Equal(t, "MT1005", res.SubjectID)
}

func TestAPI_UpdateCourse_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := dto.UpdateCourseReq{
		CourseID:      1,
		SubjectID:     "MT1003",
		CourseSemester: "251",
		CourseMaxSlot: 250,
		CourseCurrentSlot: 0,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/course/update", payload)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
}

func TestAPI_DeleteCourse_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := map[string]interface{}{
		"course_id": 1,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/course/delete", payload)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
}
