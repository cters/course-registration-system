package initialize

import (
	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/http"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/event"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/flowable"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	authutil "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"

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
	
	// Khởi tạo domain services cho validation
	scheduleDetector := domainService.NewScheduleConflictDetector()
	validationService := domainService.NewRegistrationValidationService(
		periodRepo,
		regisRepo,
		courseClient,
		scheduleDetector,
	)
	
	// Khởi tạo DMN service
	dmnClient := createDMNClient(config, logger)
	dmnService := infraService.NewRegistrationDMNService(dmnClient, logger)
	
	// Khởi tạo Cache service
	cacheService := cache.NewCacheService(redisClient, courseClient, periodRepo, semesterRepo, regisRepo, logger)
	
	appService := service.NewRegistrationService(
		regisRepo,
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
	eventBus := event.NewEventBus()
	handler := http.NewRegistrationHandler(appService, cookieManager, tokenManager, eventBus)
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

// Helper function to create DMN client
func createDMNClient(config setting.Config, logger *zap.Logger) flowable.DecisionEvaluator {
	return flowable.NewClient(
		config.FlowableBaseURL,
		config.FlowableUsername,
		config.FlowablePassword,
		config.FlowableDecisionKey,
		logger,
	)
}
