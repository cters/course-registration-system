package integration

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/middleware"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/builder"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/enrollment"
	perioduc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/period"
	registrationuc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/registration"
	semesteruc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/semester"
	httphandler "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	infraCache "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/cache"
	regevent "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/event"
	reginfra "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/provider"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
)

// gRPC client connections (initialized once in TestMain)
var (
	courseClient course.CourseServiceClient
	authClient   authproto.AuthServiceClient
	courseConn   *grpc.ClientConn
	authConn     *grpc.ClientConn
)

// StandardResponse represents the standard API response structure
type StandardResponse struct {
	Success  bool            `json:"success"`
	Data     json.RawMessage `json:"data,omitempty"`
	Error    interface{}     `json:"error,omitempty"`
	Metadata interface{}     `json:"metadata,omitempty"`
}

// initGRPCClients initializes gRPC clients for course-service and auth-service
func initGRPCClients() error {
	courseAddr := getEnvDefault("TEST_COURSE_GRPC_ADDR", "localhost:50052")
	authAddr := getEnvDefault("TEST_AUTH_GRPC_ADDR", "localhost:50051")

	var err error

	// Connect to course-service
	courseConn, err = grpc.Dial(courseAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("failed to connect to course-service at %s: %w", courseAddr, err)
	}
	courseClient = course.NewCourseServiceClient(courseConn)

	// Connect to auth-service
	authConn, err = grpc.Dial(authAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("failed to connect to auth-service at %s: %w", authAddr, err)
	}
	authClient = authproto.NewAuthServiceClient(authConn)

	return nil
}

// closeGRPCClients closes gRPC connections
func closeGRPCClients() {
	if courseConn != nil {
		courseConn.Close()
	}
	if authConn != nil {
		authConn.Close()
	}
}

func getEnvDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

// newRouter builds a fresh Gin router wired with real services backed by the test database.
// Uses real gRPC clients for course-service and auth-service if available.
func newRouter(t *testing.T) (*gin.Engine, *sql.DB) {
	dbConn, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	require.NoError(t, dbConn.Ping())

	// Create repositories (use same connection for both write and read in tests)
	semesterRepo := reginfra.NewSemesterRepository(dbConn, dbConn)
	periodRepo := reginfra.NewRegistrationPeriodRepository(dbConn, dbConn)
	registrationRepo := reginfra.NewRegistrationRepository(dbConn, dbConn)
	_ = reginfra.NewLogRepository(dbConn, dbConn)

	mredis, err := miniredis.Run()
	require.NoError(t, err)

	redisClient := redis.NewClient(&redis.Options{Addr: mredis.Addr()})

	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	// Create cache service with course client for gRPC calls
	cacheService := infraCache.NewCacheService(redisClient, courseClient, periodRepo, semesterRepo, registrationRepo, logger)

	// Schedule infrastructure
	scheduleCache := infraCache.NewScheduleCache(infraCache.DefaultCacheConfig(), redisClient)
	scheduleProvider := provider.NewScheduleProvider(courseClient, scheduleCache)
	conflictDomainService := schedule.NewConflictService()

	// Async cache executor
	asyncExecutor := infraCache.NewAsyncExecutor(100, 2*time.Second, logger)

	// Log channel for async audit logs
	logChan := make(chan *entity.RegistrationLog, 1000)

	// Build registration usecases
	snapshotBuilder := builder.NewEnrollmentSnapshotBuilder(cacheService, authClient, courseClient, logger)
	hardEvaluator := enrollment.NewHardRuleEvaluator(logger, scheduleProvider, conflictDomainService)

	enrollmentUsecase := registrationuc.NewEnrollmentUseCase(
		snapshotBuilder, hardEvaluator, nil, cacheService, asyncExecutor,
		registrationRepo, logger, authClient, conflictDomainService, logChan,
	)
	checkUserRegisteredClassUsecase := registrationuc.NewCheckUserRegisteredClassUseCase(registrationRepo, logger)
	getClassEnrollmentCountsUsecase := registrationuc.NewGetClassEnrollmentCountsUseCase(registrationRepo, logger)
	getDetailedRegisteredClassesUsecase := registrationuc.NewGetDetailedRegisteredClassesUseCase(registrationRepo, logger, periodRepo, courseClient)
	getRegisteredClassIDsUsecase := registrationuc.NewGetRegisteredClassIDsUseCase(registrationRepo, logger)
	getRegistrationResultUsecase := registrationuc.NewGetRegistrationResultUseCase(registrationRepo, logger)
	getStudentRegistrationsUsecase := registrationuc.NewGetStudentRegistrationsUseCase(registrationRepo, logger)
	withdrawUsecase := registrationuc.NewWithdrawUsecase(registrationRepo, cacheService, asyncExecutor, logger, logChan)
	changeClassUsecase := registrationuc.NewChangeClassUsecase(registrationRepo, cacheService, asyncExecutor, logger, logChan, scheduleProvider)

	// Build semester usecases
	createSemesterUsecase := semesteruc.NewCreateSemesterUsecase(semesterRepo, logger)
	listSemestersUsecase := semesteruc.NewListSemestersUsecase(semesterRepo, logger)
	getSemesterByIDUsecase := semesteruc.NewGetSemesterByIDUsecase(semesterRepo, logger)

	// Build period usecases
	createPeriodUsecase := perioduc.NewCreateRegistrationPeriodUsecase(periodRepo, semesterRepo, cacheService, logger)
	getPeriodByIdUsecase := perioduc.NewGetRegistrationPeriodByIdUsecase(cacheService, logger)
	getPeriodsUsecase := perioduc.NewGetRegistrationPeriodsUsecase(cacheService, logger)
	openPeriodUsecase := perioduc.NewOpenRegistrationPeriodUsecase(periodRepo, cacheService, logger)
	closePeriodUsecase := perioduc.NewCloseRegistrationPeriodUsecase(periodRepo, cacheService, logger)

	eventBus := regevent.NewEventBus()
	handlerConfig := setting.Config{
		EnrollQueueSize:            20000,
		EnrollWorkerCount:          80,
		EnrollOverflowSlots:        24,
		EnrollQueueWait:            800 * time.Millisecond,
		EnrollWorkerTotalTimeout:   60 * time.Second,
		EnrollLockReleaseTimeout:   2 * time.Second,
		EnrollSetCacheWriteTimeout: 2 * time.Second,
	}

	cookieMgr := auth.NewCookieManager(15 * time.Minute)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{SecretKey: "test-secret", TokenExpiration: 15 * time.Minute})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.ValidatorMiddleware())
	v1 := r.Group("/v1/api")

	// Register handlers
	semesterHandler := httphandler.NewSemesterHandler(createSemesterUsecase, listSemestersUsecase, getSemesterByIDUsecase, cookieMgr, tokenManager)
	periodHandler := httphandler.NewRegistrationPeriodHandler(createPeriodUsecase, getPeriodByIdUsecase, getPeriodsUsecase, openPeriodUsecase, closePeriodUsecase, cookieMgr, tokenManager)
	registrationHandler := httphandler.NewRegistrationHandler(
		enrollmentUsecase,
		checkUserRegisteredClassUsecase,
		getClassEnrollmentCountsUsecase,
		getDetailedRegisteredClassesUsecase,
		getRegisteredClassIDsUsecase,
		getRegistrationResultUsecase,
		getStudentRegistrationsUsecase,
		withdrawUsecase,
		changeClassUsecase,
		cookieMgr,
		tokenManager,
		eventBus,
		redisClient,
		cacheService,
		logger,
		handlerConfig,
	)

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
