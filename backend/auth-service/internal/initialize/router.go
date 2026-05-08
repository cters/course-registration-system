package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/middleware"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg"
	"go.uber.org/zap"
)

func InitRouter(
	config setting.Config,
	dbClients *DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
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

	// === Đăng ký routes theo module
	v1 := r.Group("/v1/api")
	// Register the auth routes
	// === DI các handler
	authHandler, systemHandler := InitAuth(
		config,
		dbClients,
		logger,
		redisClient,
	)
	http.RegisterAuthRoutes(v1, authHandler)

	systemGroup := v1.Group("/system")
	{
		systemGroup.POST("/cache-warmup/student-facts", systemHandler.WarmUpStudentFactsCache)
	}

	return r

}
