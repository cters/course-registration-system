package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/middleware"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg/response"
)

const testSecret = "test-secret-key-for-jwt"

// ==================== Helpers ====================

func createTestToken(t *testing.T, userID int32, username string, expiresAt time.Time) string {
	t.Helper()
	claims := &middleware.JWTClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "cters",
		},
		Username: username,
		UserID:   userID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(testSecret))
	require.NoError(t, err)
	return signed
}

func setupAuthRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	return r
}

func parseResponse(t *testing.T, w *httptest.ResponseRecorder) response.APIResponse {
	var resp response.APIResponse
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	return resp
}

// ==================== Tests — Missing Token ====================

func TestJWTAuth_NoAuthorizationHeader_Returns401(t *testing.T) {
	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	resp := parseResponse(t, w)
	assert.Contains(t, resp.Message, "Missing")
}

func TestJWTAuth_EmptyAuthorizationHeader_Returns401(t *testing.T) {
	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestJWTAuth_NoBearerPrefix_Returns401(t *testing.T) {
	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Basic sometoken")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestJWTAuth_BearerWithoutToken_Returns401(t *testing.T) {
	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer ")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ==================== Tests — Invalid Token ====================

func TestJWTAuth_MalformedToken_Returns401(t *testing.T) {
	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer not-a-valid-jwt")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	resp := parseResponse(t, w)
	assert.Contains(t, resp.Message, "Invalid")
}

func TestJWTAuth_WrongSecret_Returns401(t *testing.T) {
	token := createTestToken(t, 1, "testuser", time.Now().Add(1*time.Hour))

	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware("wrong-secret-key"))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestJWTAuth_ExpiredToken_Returns401(t *testing.T) {
	token := createTestToken(t, 1, "testuser", time.Now().Add(-1*time.Hour))

	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// ==================== Tests — Valid Token ====================

func TestJWTAuth_ValidToken_AllowsAccess(t *testing.T) {
	token := createTestToken(t, 42, "admin", time.Now().Add(1*time.Hour))

	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestJWTAuth_ValidToken_SetsUserIDInContext(t *testing.T) {
	token := createTestToken(t, 42, "admin", time.Now().Add(1*time.Hour))

	var capturedUserID int32
	var capturedUsername string

	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		userID, ok := middleware.GetUserIDFromContext(c)
		assert.True(t, ok)
		capturedUserID = userID

		username, ok := middleware.GetUsernameFromContext(c)
		assert.True(t, ok)
		capturedUsername = username

		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, int32(42), capturedUserID)
	assert.Equal(t, "admin", capturedUsername)
}

func TestJWTAuth_ValidToken_CaseInsensitiveBearer(t *testing.T) {
	token := createTestToken(t, 1, "user", time.Now().Add(1*time.Hour))

	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

// ==================== Tests — Context Helpers ====================

func TestGetUserIDFromContext_WhenNotSet_ReturnsFalse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	_, ok := middleware.GetUserIDFromContext(c)
	assert.False(t, ok)
}

func TestGetUsernameFromContext_WhenNotSet_ReturnsFalse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	_, ok := middleware.GetUsernameFromContext(c)
	assert.False(t, ok)
}

// ==================== Tests — Middleware Does Not Leak Info ====================

func TestJWTAuth_ErrorResponse_DoesNotLeakSecret(t *testing.T) {
	r := setupAuthRouter()
	r.Use(middleware.JWTAuthMiddleware(testSecret))
	r.GET("/protected", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	body := w.Body.String()
	assert.NotContains(t, body, testSecret)
	assert.NotContains(t, body, "test-secret")
}
