package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	appsvc "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/application/service"
	httphandler "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/http"
	domainrepo "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/repository"
	authinfra "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/persistence/repository"
	sqlc "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/persistence/sqlc"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/middleware"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg"
	jwtauth "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/auth"
	"go.uber.org/zap"
)

// resetDB runs goose down-to 0 + up to apply fresh seed for test isolation. This is slower
// but guarantees a deterministic DB state per test. Call at test start when isolation is needed.
func resetDB(t *testing.T) {
	require.NoError(t, RunGooseCmd("reset"))
	// small sleep to avoid racing with postgres container file system
	time.Sleep(100 * time.Millisecond)
}

// newRouter builds a fresh Gin router wired with real services backed by the test database.
func newRouter(t *testing.T) (*gin.Engine, domainrepo.AuthRepository, *sql.DB, *miniredis.Miniredis) {
	// create a fresh DB connection (reuse global dsn)
	dbConn, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, dbConn.Ping())

	queries := sqlc.New(dbConn)
	authRepo := authinfra.NewAuthRepository(dbConn, dbConn, queries, queries)

	// start miniredis instance for Redis-dependent features
	mredis, err := miniredis.Run()
	require.NoError(t, err)

	redisClient := redis.NewClient(&redis.Options{Addr: mredis.Addr()})

	cfg := setting.Config{
		SecretKey:     "test-secret",
		JwtExpiration: 15 * time.Minute,
		RedisExpire:   15,
	}
	jwtCfg := &jwtauth.JWTCfg{SecretKey: cfg.SecretKey, TokenExpiration: cfg.JwtExpiration}
	tokenManager := jwtauth.NewTokenManager(jwtCfg)
	logger := zap.NewNop()
	authService := appsvc.NewAuthService(authRepo, cfg, tokenManager, logger, redisClient)
	cookieMgr := jwtauth.NewCookieManager(cfg.JwtExpiration)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ValidatorMiddleware())
	v1 := r.Group("/v1/api")
	h := httphandler.NewAuthHandler(authService, cookieMgr)
	httphandler.RegisterAuthRoutes(v1, h)

	return r, authRepo, dbConn, mredis
}

// helper to perform an HTTP request and decode standard response
func doJSONRequest(t *testing.T, r *gin.Engine, method, path string, body interface{}) (int, []byte) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		bodyReader = bytes.NewReader(b)
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}