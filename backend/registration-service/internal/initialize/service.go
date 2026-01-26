package initialize

import (
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/event"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	decision "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/decision"
	authutil "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"

	repository "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/repository"
	infraService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/service"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"

	"go.uber.org/zap"
)

func InitRegistration(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
	authClient authproto.AuthServiceClient,
) *http.RegistrationHandler {
	cookieManager := authutil.NewCookieManager(config.JwtExpiration)
	tokenManager := authutil.NewTokenManager(&authutil.JWTCfg{
		SecretKey:       config.SecretKey,
		TokenExpiration: config.JwtExpiration,
	})
	regisRepo := repository.NewRegistrationRepository(dbClients.WriteDB, dbClients.ReadDB)
	logRepo := repository.NewLogRepository(dbClients.WriteDB, dbClients.ReadDB)
	periodRepo := repository.NewRegistrationPeriodRepository(dbClients.WriteDB, dbClients.ReadDB)
	semesterRepo := repository.NewSemesterRepository(dbClients.WriteDB, dbClients.ReadDB)
	
	// Khởi tạo Cache service
	cacheService := cache.NewCacheService(redisClient, courseClient, periodRepo, semesterRepo, regisRepo, logger)
	
	// Khởi tạo Schedule Conflict Service
	// Uses gRPC to fetch schedules from course-service and caches them
	conflictService := schedule.NewConflictServiceWithGRPC(courseClient, redisClient)
	logger.Info("Schedule conflict service initialized")
	
	// Khởi tạo Soft Rule Evaluator (JDM)
	var softRuleEvaluator domainService.SoftRuleEvaluator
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
				zap.String("addr", config.DecisionServiceURL), zap.Error(err))
		} else {
			decisionClient := decision.NewDecisionServiceClient(conn)
			softRuleEvaluator = infraService.NewJDMSoftRuleEvaluator(decisionClient, logger)
			logger.Info("Soft rule evaluator initialized", zap.String("decision_service_url", config.DecisionServiceURL))
		}
	} else {
		logger.Warn("Decision Service URL not configured, soft rules disabled")
	}
	
	appService := service.NewRegistrationService(
		regisRepo,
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
	eventBus := event.NewEventBus()
	handler := http.NewRegistrationHandler(appService, cookieManager, tokenManager, eventBus, logger)
	return handler
}


func InitSemester(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
) *http.SemesterHandler {
	cookieManager := authutil.NewCookieManager(config.JwtExpiration)
	tokenManager := authutil.NewTokenManager(&authutil.JWTCfg{
		SecretKey:       config.SecretKey,
		TokenExpiration: config.JwtExpiration,
	})
	semesterRepo := repository.NewSemesterRepository(dbClients.WriteDB, dbClients.ReadDB)
	service := service.NewSemesterService(
		semesterRepo,
		config,
		logger,
		redisClient,
	)
	handler := http.NewSemesterHandler(service, cookieManager, tokenManager)
	return handler
}


func InitPeriod(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
) *http.RegistrationPeriodHandler {
	cookieManager := authutil.NewCookieManager(config.JwtExpiration)
	tokenManager := authutil.NewTokenManager(&authutil.JWTCfg{
		SecretKey:       config.SecretKey,
		TokenExpiration: config.JwtExpiration,
	})
	periodRepo := repository.NewRegistrationPeriodRepository(dbClients.WriteDB, dbClients.ReadDB)
	semesterRepo := repository.NewSemesterRepository(dbClients.WriteDB, dbClients.ReadDB)
	regisRepo := repository.NewRegistrationRepository(dbClients.WriteDB, dbClients.ReadDB)
	cacheService := cache.NewCacheService(redisClient, courseClient, periodRepo, semesterRepo, regisRepo, logger)
	service := service.NewRegistrationPeriodService(
		periodRepo,
		semesterRepo,
		cacheService,
		config,
		logger,
		redisClient,
	)
	handler := http.NewRegistrationPeriodHandler(service, cookieManager, tokenManager)
	return handler
}