package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/cmd/swag/docs"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/initialize"
)

// @title Go Course Registration Backend API by DDD
// @version 1.0
// @description This is a server for a Go Course Registration Backend API, demonstrating DDD principles.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:9094
// @BasePath /v1/api

// @externalDocs.description OpenAPI
// @externalDocs.url https://swagger.io/resources/open-api/
func main() {
	// Initialize HTTP server
	r, httpPort := initialize.Run()
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Initialize gRPC server
	config, err := initialize.LoadConfig()
	if err != nil {
		log.Fatalf("Could not load config for gRPC: %v", err)
	}

	logger, err := initialize.NewLogger(initialize.LoggerConfig{
		LogLevel:    config.LogLevel,
		LogFile:     config.LogFile,
		MaxSize:     config.LogMaxSize,
		MaxBackups:  config.LogMaxBackup,
		MaxAge:      config.LogMaxAge,
		Compress:    config.LogCompress,
	})
	if err != nil {
		log.Fatalf("Could not initialize logger for gRPC: %v", err)
	}

	ctx := context.Background()
	redisClient, err := initialize.InitRedis(ctx, initialize.RedisConfig{
		Host:     config.RedisHost,
		Port:     config.RedisPort,
		Password: config.RedisPassword,
		Database: config.RedisDB,
	}, logger)
	if err != nil {
		log.Fatalf("Could not initialize Redis for gRPC: %v", err)
	}

	db, err := initialize.InitDB(config, logger)
	if err != nil {
		log.Fatalf("Could not initialize database for gRPC: %v", err)
	}

	grpcServer := initialize.InitGrpcServer(config, db, logger, redisClient)

	// Channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start gRPC server in a goroutine
	go func() {
		if err := initialize.RunGrpcServer(grpcServer, config.GrpcPort, logger); err != nil {
			logger.Fatal("Failed to start gRPC server: " + err.Error())
		}
	}()

	// Start HTTP server in a goroutine
	go func() {
		if err := r.Run(":" + httpPort); err != nil {
			logger.Fatal("Failed to start HTTP server: " + err.Error())
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the servers
	<-quit
	logger.Info("Shutting down servers...")

	// Create a deadline for shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Gracefully stop gRPC server
	grpcServer.GracefulStop()
	logger.Info("gRPC server stopped")

	// Shutdown HTTP server (if we need graceful shutdown, we can use http.Server)
	<-shutdownCtx.Done()
	logger.Info("HTTP server stopped")
	logger.Info("All servers stopped successfully")
}