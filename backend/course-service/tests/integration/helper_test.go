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

	courseappsvc "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	httphandler "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/http"
	coursedomainsvc "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/service"
	cache "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/cache"
	courseinfra "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/middleware"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils/auth"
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
func newRouter(t *testing.T) (*gin.Engine, *sql.DB) {
	// create a fresh DB connection (reuse global dsn)
	dbConn, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, dbConn.Ping())

	// queries := coursesqlc.New(dbConn)

	// Create repository and services
	courseRepo := courseinfra.NewCourseRepository(dbConn, dbConn)
	classRepo := courseinfra.NewClassRepository(dbConn, dbConn)
	scheduleRepo := courseinfra.NewScheduleRepository(dbConn, dbConn)
	subjectRepo := courseinfra.NewSubjectRepository(dbConn, dbConn)
	studentCourseTermRepo := courseinfra.NewStudentCourseTermRepository(dbConn, dbConn)
	prerequisiteRepo := courseinfra.NewPrerequisiteRepository(dbConn, dbConn)
	classDomainSvc := coursedomainsvc.NewClassDomainService()
	asyncExecutor := cache.NewAsyncExecutor(10, 100*time.Millisecond, zap.NewNop())

	mredis, err := miniredis.Run()
	require.NoError(t, err)

	redisClient := redis.NewClient(&redis.Options{Addr: mredis.Addr()})

	logger := zap.NewNop()

	cfg := setting.Config{
		SecretKey:     "test-secret",
		JwtExpiration: 15 * time.Minute,
		RedisExpire:   15,
	}

	// Create mock gRPC clients
	mockAuthClient := &MockAuthClient{}
	mockRegistrationClient := &MockRegistrationClient{}

	// Create application services
	searchSubjectCache := cache.NewSearchSubjectCache()
	courseInfoService := courseappsvc.CourseInfoImpl(courseRepo, asyncExecutor, subjectRepo, cfg, logger, redisClient, searchSubjectCache)
	courseAdminService := courseappsvc.CourseAdminImpl(courseRepo, subjectRepo, cfg, logger, redisClient, asyncExecutor)
	scheduleService := courseappsvc.ScheduleServiceImpl(scheduleRepo, cfg, mockRegistrationClient, logger, redisClient, asyncExecutor)
	classService := courseappsvc.ClassServiceImpl(classRepo, cfg, classDomainSvc, scheduleRepo, scheduleService, mockAuthClient, mockRegistrationClient, logger, redisClient, asyncExecutor, studentCourseTermRepo, prerequisiteRepo)

	cookieMgr := auth.NewCookieManager(15 * time.Minute)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{SecretKey: "test-secret", TokenExpiration: 15 * time.Minute})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ValidatorMiddleware())
	v1 := r.Group("/v1/api")

	// Register handlers
	courseHandler := httphandler.NewCourseHandler(courseAdminService, courseInfoService, cookieMgr, tokenManager)
	classHandler := httphandler.NewClassHandler(classService)
	scheduleHandler := httphandler.NewScheduleHandler(scheduleService)

	httphandler.RegisterCourseRoutes(v1, courseHandler)
	httphandler.RegisterClassRoutes(v1, classHandler)
	httphandler.RegisterScheduleRoutes(v1, scheduleHandler)

	return r, dbConn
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
	// If test encountering server error, print body to stderr for debugging
	// if w.Code >= 400 {
	// 	t.Logf("HTTP %d response body: %s", w.Code, w.Body.String())
	// }
	return w.Code, w.Body.Bytes()
}
