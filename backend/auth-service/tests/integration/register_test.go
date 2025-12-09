package integration

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	httpdto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/dto"
)

func TestAPI_Register_Success(t *testing.T) {
	resetDB(t)
	r, _, dbConn, redisServer := newRouter(t)
	defer redisServer.Close()
	defer dbConn.Close()

	email := fmt.Sprintf("itest_%d@hcmut.edu.vn", time.Now().UnixNano())
	identityCard := fmt.Sprintf("%012d", time.Now().UnixNano()%1000000000000)
	payload := httpdto.CreateAccountReq{
		Email:        email,
		Password:     "password123",
		Phone:        "0123456789",
		Role:         "student",
		Name:         "Integration User",
		IdentityCard: identityCard,
		Gender:       1,
		Address:      "123 Main Street, District 1, HCMC",
		Nationality:  "Vietnamese",
		Ethnicity:    "Kinh",
		Religion:     "Buddhist",
		IsForeign:    false,
	}

	code, respBody := doJSONRequest(t, r, "POST", "/v1/api/auth/register", payload)
	assert.Equal(t, 201, code)

	var sr standardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	assert.True(t, sr.Success)

	var res httpdto.CreateAccountRes
	require.NoError(t, json.Unmarshal(sr.Data, &res))
	assert.Equal(t, email, res.UserEmail)
	assert.Equal(t, "Integration User", res.Username)
}