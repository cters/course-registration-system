package integration

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
)

func TestAPI_GetClassById_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Class ID 1 exists in seed data
	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/class/1", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
	assert.Nil(t, sr.Error)

	var res dto.GetClassRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Equal(t, int32(1), res.ClassID)
	assert.Equal(t, int32(1), res.CourseID)
}

func TestAPI_GetClassById_NotFound(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/class/99999", nil)
	assert.Equal(t, 404, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	assert.NotNil(t, sr.Error)
}

func TestAPI_GetClassById_InvalidID(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/class/invalid", nil)
	assert.Equal(t, 400, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	assert.NotNil(t, sr.Error)
}

func TestAPI_GetClassDetails_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/class/1/details", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
	assert.Nil(t, sr.Error)
}

func TestAPI_GetClassesByCourse_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	// Course ID 1 has multiple classes in seed data
	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/class/course/1", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
	assert.Nil(t, sr.Error)

	var res []dto.GetClassRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Greater(t, len(res), 0)
	for _, class := range res {
		assert.Equal(t, int32(1), class.CourseID)
	}
}

func TestAPI_GetClassesByCourse_NotFound(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/class/course/99999", nil)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)

	var res []dto.GetClassRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Equal(t, 0, len(res))
}

func TestAPI_CreateClass_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	roomID := int32(1)
	practiceRoomID := int32(1)
	language := "Vietnamese"
	theoryLecturer := "Dr. Test"
	practiceLecturer := "MSc. Test"
	theoryCapacity := int32(50)
	practiceCapacity := int32(30)
	theoryInstructorID := "INST001"
	practiceInstructorID := "INST001"

	payload := dto.CreateClassReq{
		CourseID:            1,
		SemesterID:          1,
		ClassSemester:       "251",
		GroupClass:          "L04",
		RoomID:              &roomID,
		Language:            language,
		TheoryLecturer:      &theoryLecturer,
		PracticeLecturer:    &practiceLecturer,
		PracticeRoomID:      &practiceRoomID,
		TheoryCapacity:      &theoryCapacity,
		PracticeCapacity:    &practiceCapacity,
		TheoryInstructorID:  &theoryInstructorID,
		PracticeInstructorID: &practiceInstructorID,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/class/create", payload)
	assert.Equal(t, 201, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)

	var res dto.CreateClassRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Greater(t, res.ClassID, int32(0))
	assert.Equal(t, int32(1), res.CourseID)
}

func TestAPI_UpdateClass_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	language := "English"
	theoryCapacity := int32(55)
	practiceCapacity := int32(35)

	payload := dto.UpdateClassReq{
		ClassID:         1,
		SemesterID:      1,
		CourseID:        1,
		ClassSemester:   "251",
		Language:        language,
		TheoryCapacity:  &theoryCapacity,
		PracticeCapacity: &practiceCapacity,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/class/update", payload)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
}

func TestAPI_DeleteClass_Success(t *testing.T) {
	resetDB(t)
	r, dbConn := newRouter(t)
	defer dbConn.Close()

	payload := map[string]interface{}{
		"class_id": 1,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/class/delete", payload)
	assert.Equal(t, 200, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)
}
