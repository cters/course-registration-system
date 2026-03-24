package initialize

import (
	"context"
	"log"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/worker"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func Run() (*gin.Engine, string) {
	// 1> Read config -> environment variables
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}

	// 2> initialize logger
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

	// 3> initialize redis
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

	// 4> Initialize database connection
	dbClients, err := InitDB(config, logger)
	if err != nil {
		log.Fatalf("Could not initialize database: %v", err)
	}

	// 5> Initialize gRPC server
	InitGRPCServer(config, dbClients, logger, redisClient)

	// 6> Initialize router
	r := InitRouter(config, dbClients, logger, redisClient)

	// 7> Initialize other services if needed (e.g., background workers)
	worker.StartViewRefreshWorker(context.Background(), dbClients.WriteDB, logger)

	return r, config.ServerPort
}
