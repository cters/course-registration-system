package initialize

import (
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Run bootstraps the agent-service and returns the Gin engine and server port.
func Run() (*gin.Engine, string) {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	logger, err := NewLogger(cfg.LogLevel)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	redisClient, err := NewRedisClient(ctx, cfg, logger)
	if err != nil {
		logger.Fatal("init redis", zap.Error(err))
	}

	handler, err := InitAgentHandler(cfg, redisClient, logger)
	if err != nil {
		logger.Fatal("init agent handler", zap.Error(err))
	}

	r := InitRouter(handler)
	return r, cfg.ServerPort
}
