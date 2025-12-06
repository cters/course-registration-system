package integration

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	httpdto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/dto"
)

func TestAPI_Logout_MissingToken(t *testing.T) {
	resetDB(t)
	r, _, _, redisServer := newRouter(t)
	defer redisServer.Close()

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/auth/logout", nil)
	assert.Equal(t, http.StatusUnauthorized, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	require.NotNil(t, sr.Error)
}

func TestAPI_Me_MissingToken(t *testing.T) {
	resetDB(t)
	r, _, _, redisServer := newRouter(t)
	defer redisServer.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/auth/me", nil)
	assert.Equal(t, http.StatusUnauthorized, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	require.NotNil(t, sr.Error)
}

func TestAPI_GetUserById_Success(t *testing.T) {
	resetDB(t)
	r, _, _, redisServer := newRouter(t)
	defer redisServer.Close()

	code, respBody := doJSONRequest(t, r, "GET", "/v1/api/auth/user/1", nil)
	assert.Equal(t, http.StatusOK, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)

	var res httpdto.GetUserByIdRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Equal(t, int32(1), res.UserID)
	assert.Equal(t, "student1@hcmut.edu.vn", res.UserEmail)
}