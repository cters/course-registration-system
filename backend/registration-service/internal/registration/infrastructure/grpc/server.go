package grpc

import (
	"log"
	"net"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/registration"
	grpc_server "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/grpc"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/repository"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	registrationProto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/registration"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func InitializeGRPCServer(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
	authClient authproto.AuthServiceClient,
) {
	lis, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	registrationRepo := repo.NewRegistrationRepository(dbClients.WriteDB, dbClients.ReadDB)
	
	// Initialize usecases needed for gRPC endpoints
	getRegisteredClassIDsUsecase := registration.NewGetRegisteredClassIDsUseCase(registrationRepo, logger)
	getClassEnrollmentCountsUsecase := registration.NewGetClassEnrollmentCountsUseCase(registrationRepo, logger)
	initializeClassShardsUsecase := registration.NewInitializeClassShardsUseCase(registrationRepo, logger)
	
	grpcServer := grpc.NewServer()
	registrationServer := grpc_server.NewRegistrationServer(
		getRegisteredClassIDsUsecase,
		getClassEnrollmentCountsUsecase,
		initializeClassShardsUsecase,
	)

	registrationProto.RegisterRegistrationServiceServer(grpcServer, registrationServer)
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}