package grpc

import (
	"log"
	"net"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	grpc_server "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/grpc"
	domainsvc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/flowable"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/repository"
	infraService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/service"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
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
	authClient authproto.AuthServiceClient,
) {
	lis, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	registrationRepo := repo.NewRegistrationRepository(dbClients.WriteDB, dbClients.ReadDB)
	logRepo := repo.NewLogRepository(dbClients.WriteDB, dbClients.ReadDB)
	periodRepo := repo.NewRegistrationPeriodRepository(dbClients.WriteDB, dbClients.ReadDB)
	semesterRepo := repo.NewSemesterRepository(dbClients.WriteDB, dbClients.ReadDB)	

	// Create domain services for validation
	scheduleDetector := domainsvc.NewScheduleConflictDetector()
	validationService := domainsvc.NewRegistrationValidationService(periodRepo, registrationRepo, courseClient, scheduleDetector)

	// Create DMN service
	dmnClient := flowable.NewClient(
		config.FlowableBaseURL,
		config.FlowableUsername,
		config.FlowablePassword,
		config.FlowableDecisionKey,
		logger,
	)
	dmnService := infraService.NewRegistrationDMNService(dmnClient, logger)

	// Initialize cache service
	cacheService := cache.NewCacheService(redisClient, courseClient, periodRepo, semesterRepo, registrationRepo, logger)

	registrationService := service.NewRegistrationService(
		registrationRepo,
		logRepo,
		periodRepo,
		config,
		logger,
		redisClient,
		courseClient,
		authClient,
		validationService,
		dmnService,
		cacheService,
	)

	grpcServer := grpc.NewServer()
	registrationServer := grpc_server.NewRegistrationServer(registrationService)

	registration.RegisterRegistrationServiceServer(grpcServer, registrationServer)
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}