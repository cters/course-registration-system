package integration

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pkgresp "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg/response"
	crypto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/crypto"
)

// Basic repo-level check: ensure seeded user password hash does not match wrong password.
func TestRepo_PasswordMismatch(t *testing.T) {
	resetDB(t)
	r, repo, _, redisServer := newRouter(t)
	defer redisServer.Close()

	ctx := context.Background()
	user, err := repo.GetUserByEmail(ctx, "student1@hcmut.edu.vn")
	require.NoError(t, err)
	require.NotNil(t, user)

	ok := crypto.MatchingPassword(user.UserPassword, "wrong-password", user.UserSalt)
	assert.False(t, ok)

	// router not used here, but ensures infra constructed correctly
	_ = r
}

// API-level test: POST /auth/login with wrong password must return 401
func TestAPI_Login_InvalidPassword(t *testing.T) {
	resetDB(t)
	r, _, _, redisServer := newRouter(t)
	defer redisServer.Close()

	body := map[string]string{"email": "student1@hcmut.edu.vn", "password": "wrong-password"}
	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/auth/login", body)
	assert.Equal(t, 401, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.False(t, sr.Success)
	require.NotNil(t, sr.Error)
	assert.Equal(t, pkgresp.ErrUnauthorized, sr.Error.Code)
}