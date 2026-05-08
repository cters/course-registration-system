package initialize

import (
	"fmt"
	"net"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/application/service"
	grpcController "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/grpc"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/persistence/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/persistence/sqlc"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/proto/gen/auth"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func InitGRPCServer(
	config setting.Config,
	db *DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
) {
	// Initialize instructor repository and service
	instructorRepo := repository.NewInstructorRepository(sqlc.New(db.WriteDB), sqlc.New(db.ReadDB))
	instructorService := service.InstructorServiceImpl(instructorRepo)

	// Initialize auth repository and service
	authRepo := repository.NewAuthRepository(db.WriteDB, db.ReadDB, sqlc.New(db.WriteDB), sqlc.New(db.ReadDB))
	authService := service.NewAuthService(authRepo, config, nil, logger, redisClient)

	// Create gRPC server
	server := grpc.NewServer()
	authServer := grpcController.NewAuthServer(instructorService, authService)
	
	// Register the auth service
	auth.RegisterAuthServiceServer(server, authServer)
	
	// Enable reflection for debugging
	reflection.Register(server)

	// Start gRPC server in a goroutine
	go func() {
		grpcPort := config.GRPCPort
		if grpcPort == "" {
			grpcPort = "50050" // Default gRPC port
		}
		
		lis, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
		if err != nil {
			logger.Fatal("Failed to listen on gRPC port", zap.Error(err))
		}

		logger.Info("Starting gRPC server", zap.String("port", grpcPort))
		if err := server.Serve(lis); err != nil {
			logger.Fatal("Failed to serve gRPC server", zap.Error(err))
		}
	}()
}
