package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/middleware"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg/response"
	"go.uber.org/zap"
)

func InitRouter(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
) *gin.Engine {
	var r *gin.Engine
	if config.LogLevel == "debug" {
		gin.SetMode(gin.DebugMode)
		gin.ForceConsoleColor()
		r = gin.Default()
	} else {
		gin.SetMode(gin.ReleaseMode)
		r = gin.New()
	}

	r.Use(middleware.CORS)

	r.GET("/ping/100", func(ctx *gin.Context) {
		response.SuccessResponse(ctx, 200, "pong", nil)
	})
	r.GET("/ping/200", response.Wrap(func(ctx *gin.Context) (res interface{}, err error) {
		return "pong", nil
	}))

	v1 := r.Group("/v1/api")

	decisionHandler := InitDecisionHandler(config, dbClients, logger, redisClient)
	http.RegisterDecisionRoutes(v1, decisionHandler)

	return r
}
