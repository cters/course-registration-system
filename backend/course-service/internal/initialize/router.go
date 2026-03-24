package initialize

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/middleware"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"go.uber.org/zap"
)

func InitRouter(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	cacheExecutor *cache.AsyncCacheExecutor,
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
		// go func() {
		// 	debugRouter := gin.Default()
		// 	pprof.Register(debugRouter)
		// 	debugRouter.Run(":9090")
		// }()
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

	authClient, err := client.NewAuthClient(config.AuthServiceURL)
	if err != nil {
		log.Fatalf("Failed to initialize auth client: %v", err)
	}
	registrationClient, err := client.NewRegistrationClient(config.RegistrationServiceURL)
	if err != nil {
		log.Fatalf("Failed to initialize registration client: %v", err)
	}

	// === Đăng ký routes theo module
	v1 := r.Group("/v1/api")
	// Register the auth routes
	// === DI các handler
	courseHandler, courseSystemHandler := InitCourse(
		config,
		dbClients,
		logger,
		redisClient,
		cacheExecutor,
	)
	classHandler := InitClass(config, dbClients, logger, redisClient, cacheExecutor, authClient, registrationClient)
	scheduleHandler := InitSchedule(
		config,
		dbClients,
		logger,
		redisClient,
		cacheExecutor,
		registrationClient,
	)
	http.RegisterScheduleRoutes(v1, scheduleHandler)
	http.RegisterCourseRoutes(v1, courseHandler)
	http.RegisterClassRoutes(v1, classHandler)

	systemGroup := v1.Group("/system")
	{
		systemGroup.POST("/cache-warmup/subject-facts", courseSystemHandler.WarmUpSubjectFactsCache)
	}

	return r

}
