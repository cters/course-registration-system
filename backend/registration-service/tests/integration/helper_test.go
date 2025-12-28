package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/middleware"
	regappsvc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	httphandler "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/http"
	domainsvc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	infraCache "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/cache"
	regevent "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/event"
	reginfra "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
)

// StandardResponse represents the standard API response structure
type StandardResponse struct {
	Success  bool            `json:"success"`
	Data     json.RawMessage `json:"data,omitempty"`
	Error    interface{}     `json:"error,omitempty"`
	Metadata interface{}     `json:"metadata,omitempty"`
}

// newRouter builds a fresh Gin router wired with real services backed by the test database.
func newRouter(t *testing.T) (*gin.Engine, *sql.DB) {
	dbConn, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, dbConn.Ping())

	// Create repositories (use same connection for both write and read in tests)
	semesterRepo := reginfra.NewSemesterRepository(dbConn, dbConn)
	periodRepo := reginfra.NewRegistrationPeriodRepository(dbConn, dbConn)
	registrationRepo := reginfra.NewRegistrationRepository(dbConn, dbConn)
	logRepo := reginfra.NewLogRepository(dbConn, dbConn)

	
	mredis, err := miniredis.Run()
	require.NoError(t, err)
	
	redisClient := redis.NewClient(&redis.Options{Addr: mredis.Addr()})
	
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()
	
	cfg := setting.Config{
		SecretKey:     "test-secret",
		JwtExpiration: 15 * time.Minute,
		RedisExpire:   15,
	}
	
	// Create application services
	cacheService := infraCache.NewCacheService(redisClient, nil, periodRepo, semesterRepo, registrationRepo, logger)
	semesterService := regappsvc.NewSemesterService(semesterRepo, cfg, logger, redisClient)
	periodService := regappsvc.NewRegistrationPeriodService(periodRepo, semesterRepo, cacheService, cfg, logger, redisClient)
	
	// Create domain services for validation
	scheduleDetector := domainsvc.NewScheduleConflictDetector()
	validationService := domainsvc.NewRegistrationValidationService(periodRepo, registrationRepo, nil, scheduleDetector)
	
	registrationService := regappsvc.NewRegistrationService(registrationRepo, logRepo, periodRepo, cfg, logger, redisClient, nil, nil, validationService, nil, cacheService)
	eventBus := regevent.NewEventBus()

	cookieMgr := auth.NewCookieManager(15 * time.Minute)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{SecretKey: "test-secret", TokenExpiration: 15 * time.Minute})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ValidatorMiddleware())
	v1 := r.Group("/v1/api")

	// Register handlers
	semesterHandler := httphandler.NewSemesterHandler(semesterService, cookieMgr, tokenManager)
	periodHandler := httphandler.NewRegistrationPeriodHandler(periodService, cookieMgr, tokenManager)
	registrationHandler := httphandler.NewRegistrationHandler(registrationService, cookieMgr, tokenManager, eventBus)

	httphandler.RegisterSemesterRoutes(v1, semesterHandler)
	httphandler.RegisterRegistrationPeriodRoutes(v1, periodHandler)
	httphandler.RegisterRegistrationRoutes(v1, registrationHandler)

	return r, dbConn
}

// doJSONRequest performs an HTTP request and decodes the standard response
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

// doJSONRequestWithToken performs a request with authentication token in cookie
func doJSONRequestWithToken(t *testing.T, r *gin.Engine, method, path string, body interface{}, userID int32) (int, []byte) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		bodyReader = bytes.NewReader(b)
	}

	req := httptest.NewRequest(method, path, bodyReader)
	req.Header.Set("Content-Type", "application/json")

	// Generate and set JWT token
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
		SecretKey:       "test-secret",
		TokenExpiration: 15 * time.Minute,
	})
	token, err := tokenManager.CreateToken("test-uuid", "student", userID)
	require.NoError(t, err)
	req.AddCookie(&http.Cookie{
		Name:  "auth_token",
		Value: token,
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code, w.Body.Bytes()
}

// resetDB runs database migrations using goose
func resetDB(t *testing.T) {
	cmd := exec.Command("goose", "-dir", "../../internal/registration/infrastructure/persistence/schema", "postgres", dsn, "down-to", "0")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Logf("Goose down-to 0 output: %s", string(output))
		require.NoError(t, err, "goose down-to 0 failed: %s", string(output))
	}
	
	cmd = exec.Command("goose", "-dir", "../../internal/registration/infrastructure/persistence/schema", "postgres", dsn, "up")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Logf("Goose up output: %s", string(output))
		require.NoError(t, err, "goose up failed: %s", string(output))
	}
	time.Sleep(100 * time.Millisecond)
}

// Helper to assert response success
func assertSuccess(t *testing.T, respBody []byte) {
	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	require.True(t, sr.Success, fmt.Sprintf("Response should be successful, but got error: %v", sr.Error))
	require.Nil(t, sr.Error)
}

// Helper to extract and parse response data
func extractData(t *testing.T, respBody []byte, v interface{}) {
	var sr StandardResponse
	require.NoError(t, json.Unmarshal(respBody, &sr))
	require.True(t, sr.Success)
	require.NoError(t, json.Unmarshal(sr.Data, v))
}