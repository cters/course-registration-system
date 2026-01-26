package grpc

import (
	"log"
	"net"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	grpc_server "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/grpc"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	domainsvc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/cache"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/repository"
	infraService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/service"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	decision "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/decision"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/registration"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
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

	// Initialize cache service
	cacheService := cache.NewCacheService(redisClient, courseClient, periodRepo, semesterRepo, registrationRepo, logger)

	// Initialize soft rule evaluator (JDM)
	var softRuleEvaluator domainsvc.SoftRuleEvaluator
	if config.DecisionServiceURL != "" {
		conn, err := grpc.Dial(
			config.DecisionServiceURL,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(50*1024*1024)),
			grpc.WithKeepaliveParams(keepalive.ClientParameters{
				Time:                2 * time.Minute,
				Timeout:             5 * time.Second,
				PermitWithoutStream: true,
			}),
		)
		if err != nil {
			logger.Warn("Failed to connect to Decision Service, soft rules will be disabled",
				zap.String("addr", config.DecisionServiceURL),
				zap.Error(err),
			)
		} else {
			decisionClient := decision.NewDecisionServiceClient(conn)
			softRuleEvaluator = infraService.NewJDMSoftRuleEvaluator(decisionClient, logger)
			logger.Info("GRPC: Soft rule evaluator initialized", zap.String("decision_service_url", config.DecisionServiceURL))
		}
	} else {
		logger.Warn("GRPC: Decision Service URL not configured, soft rules disabled")
	}

	// Initialize schedule conflict service
	conflictService := schedule.NewConflictServiceWithGRPC(courseClient, redisClient)
	logger.Info("GRPC: Schedule conflict service initialized")

	registrationService := service.NewRegistrationService(
		registrationRepo,
		logRepo,
		periodRepo,
		config,
		logger,
		redisClient,
		courseClient,
		authClient,
		cacheService,
		conflictService,
		softRuleEvaluator,
	)

	grpcServer := grpc.NewServer()
	registrationServer := grpc_server.NewRegistrationServer(registrationService)

	registration.RegisterRegistrationServiceServer(grpcServer, registrationServer)
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}