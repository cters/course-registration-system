package initialize

import (
	"context"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	grpc_server "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/grpc"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

func Run() (*gin.Engine, string) {
	// 1> Read config -> environment variables
	config, err := LoadConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}

	// 2> initialize logger
	logger, err := NewLogger(LoggerConfig{
		LogLevel:    config.LogLevel,
		LogFile:     config.LogFile,
		MaxSize:     config.LogMaxSize,
		MaxBackups:  config.LogMaxBackup,
		MaxAge:      config.LogMaxAge,
		Compress:    config.LogCompress,
	})
	if err != nil {
		log.Fatalf("Could not initialize logger: %v", err)
	}

	// 3> initialize redis
	ctx, cancel :=  context.WithTimeout(context.Background(), 10*time.Second)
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

	// 5> Initialize service clients
	// gRPC connections with production-grade keepalive parameters
	var courseClient course.CourseServiceClient
	var authClient authproto.AuthServiceClient
	
	courseConn, err := grpc.Dial(
		config.CourseAddr, 
		grpc.WithInsecure(),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(50*1024*1024)),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                2 * time.Minute,
			Timeout:             5 * time.Second,
			PermitWithoutStream: true,
		}),
	)
	if err != nil {
		logger.Fatal("Failed to connect to Course Service",
			zap.String("addr", config.CourseAddr),
			zap.Error(err),
		)
	}
	courseClient = course.NewCourseServiceClient(courseConn)
	logger.Info("Course Service gRPC connection established", zap.String("addr", config.CourseAddr))

	authConn, err := grpc.Dial(
		config.AuthAddr,
		grpc.WithInsecure(),
		grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(50*1024*1024)),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                2 * time.Minute,
			Timeout:             5 * time.Second,
			PermitWithoutStream: true,
		}),
	)
	if err != nil {
		logger.Fatal("Failed to connect to Auth Service",
			zap.String("addr", config.AuthAddr),
			zap.Error(err),
		)
	}
	authClient = authproto.NewAuthServiceClient(authConn)
	logger.Info("Auth Service gRPC connection established", zap.String("addr", config.AuthAddr))

	// 6> Initialize gRPC server
	go grpc_server.InitializeGRPCServer(
		config,
		dbClients,
		logger,
		redisClient,
		courseClient,
		authClient,
	)

	// 7> Initialize router
	r := InitRouter(config, dbClients, logger, redisClient, courseClient, authClient)

	return r, config.ServerPort
}
