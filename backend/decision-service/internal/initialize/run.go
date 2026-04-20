package initialize

import (
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Run() (*gin.Engine, string) {
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}

	logger, err := NewLogger(LoggerConfig{
		LogLevel:   config.LogLevel,
		LogFile:    config.LogFile,
		MaxSize:    config.LogMaxSize,
		MaxBackups: config.LogMaxBackup,
		MaxAge:     config.LogMaxAge,
		Compress:   config.LogCompress,
	})
	if err != nil {
		log.Fatalf("Could not initialize logger: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	redisClient, err := InitRedis(ctx, RedisConfig{
		Host:     config.RedisHost,
		Port:     config.RedisPort,
		Password: config.RedisPassword,
		Database: config.RedisDB,
	}, logger)
	if err != nil {
		logger.Fatal("Could not initialize Redis", zap.Error(err))
	}

	dbClients, err := InitDB(config, logger)
	if err != nil {
		log.Fatalf("Could not initialize database: %v", err)
	}

	// Build AI service via factory — provider chosen by AI_PROVIDER config (default: gemini).
	aiService, err := NewAIService(config, logger)
	if err != nil {
		logger.Fatal("Could not initialize AI service", zap.Error(err))
	}

	r := InitRouter(config, dbClients, logger, redisClient, aiService)

	return r, config.ServerPort
}
