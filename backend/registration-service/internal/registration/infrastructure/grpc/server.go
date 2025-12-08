package grpc

import (
	"log"
	"net"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	grpc_server "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/grpc"
	domainsvc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/registration"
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
) {
	lis, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	registrationRepo := repo.NewRegistrationRepository(dbClients.WriteDB, dbClients.ReadDB)
	logRepo := repo.NewLogRepository(dbClients.WriteDB, dbClients.ReadDB)
	periodRepo := repo.NewRegistrationPeriodRepository(dbClients.WriteDB, dbClients.ReadDB)	

	// Create domain services for validation
	scheduleDetector := domainsvc.NewScheduleConflictDetector()
	validationService := domainsvc.NewRegistrationValidationService(periodRepo, registrationRepo, courseClient, scheduleDetector)

	registrationService := service.NewRegistrationService(
		registrationRepo,
		logRepo,
		periodRepo,
		config,
		logger,
		redisClient,
		courseClient,
		validationService,
	)

	grpcServer := grpc.NewServer()
	registrationServer := grpc_server.NewRegistrationServer(registrationService)

	registration.RegisterRegistrationServiceServer(grpcServer, registrationServer)
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}