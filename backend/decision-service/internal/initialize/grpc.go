package initialize

import (
	"fmt"
	"net"

	"github.com/redis/go-redis/v9"
	grpcController "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/controller/grpc"
	pb "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/proto/gen/decision"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// InitGrpcServer initializes the gRPC server
func InitGrpcServer(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
) *grpc.Server {
	// Initialize decision service (reuse existing service initialization)
	decisionService := InitDecision(config, dbClients, logger, redisClient)

	// Create gRPC server with decision service
	decisionGrpcServer := grpcController.NewDecisionGrpcServer(decisionService, logger)

	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register decision service
	pb.RegisterDecisionServiceServer(grpcServer, decisionGrpcServer)

	// Register reflection service for debugging (optional, useful in development)
	reflection.Register(grpcServer)

	logger.Info("gRPC server initialized successfully")
	return grpcServer
}

// RunGrpcServer runs the gRPC server on the specified port
func RunGrpcServer(grpcServer *grpc.Server, port string, logger *zap.Logger) error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %w", port, err)
	}

	logger.Info("gRPC server starting", zap.String("port", port))

	if err := grpcServer.Serve(listener); err != nil {
		return fmt.Errorf("failed to serve gRPC: %w", err)
	}

	return nil
}
