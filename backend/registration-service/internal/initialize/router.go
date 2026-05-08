package initialize

import (
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/middleware"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/http"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"go.uber.org/zap"
)

func InitRouter(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
	authClient authproto.AuthServiceClient,
) *gin.Engine {
	// Initialize the router
	// This function will set up the routes and middlware for the application
	// It will return a gin.Engine instance that can be used to run the server
	var r *gin.Engine
	// Set the mode based on the environment
	if config.LogLevel == "debug" {
		gin.SetMode(gin.DebugMode)
		gin.ForceConsoleColor()
		r = gin.Default()
		// Start pprof profiling server in debug mode only
		go func() {
			debugRouter := gin.Default()
			pprof.Register(debugRouter)
			debugRouter.Run(":9090")
			logger.Info("Pprof server started on :9090")
		}()
	} else {
		gin.SetMode(gin.ReleaseMode)
		r = gin.New()
	}
	// middlewares
	r.Use(middleware.CORS) // cross
	// r.Use(middleware.ValidatorMiddleware()) // validation now uses package-level singleton in utils
	// r.Use(middleware.LoggerMiddleware(logger)) // logging

	// r.Use() // limiter global
	// r.Use(middlewares.Validator())      // middleware

	// r.Use(middlewares.NewRateLimiter().GlobalRateLimiter()) // 100 req/s

	// === Đăng ký routes theo module
	v1 := r.Group("/v1/api")
	// Register the auth routes
	// === DI các handler
	regisHandler := InitRegistration(
		config,
		dbClients,
		logger,
		redisClient,
		courseClient,
		authClient,
	)
	semesterHandler := InitSemester(
		config,
		dbClients,
		logger,
		redisClient,
	)
	periodHandler := InitPeriod(
		config,
		dbClients,
		logger,
		redisClient,
		courseClient,
	)
	http.RegisterRegistrationRoutes(v1, regisHandler)
	http.RegisterSemesterRoutes(v1, semesterHandler)
	http.RegisterRegistrationPeriodRoutes(v1, periodHandler)

	return r

}
