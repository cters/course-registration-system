package initialize

import (
	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/http"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/event"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"

	repository "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"

	"go.uber.org/zap"
)

func InitRegistration(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
) *http.RegistrationHandler {
	cookieManager := auth.NewCookieManager(config.JwtExpiration)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
		SecretKey:       config.SecretKey,
		TokenExpiration: config.JwtExpiration,
	})
	regisRepo := repository.NewRegistrationRepository(dbClients.WriteDB, dbClients.ReadDB)
	logRepo := repository.NewLogRepository(dbClients.WriteDB, dbClients.ReadDB)
	periodRepo := repository.NewRegistrationPeriodRepository(dbClients.WriteDB, dbClients.ReadDB)
	
	// Khởi tạo domain services cho validation
	scheduleDetector := domainService.NewScheduleConflictDetector()
	validationService := domainService.NewRegistrationValidationService(
		periodRepo,
		regisRepo,
		courseClient,
		scheduleDetector,
	)
	
	appService := service.NewRegistrationService(
		regisRepo,
		logRepo,
		periodRepo,
		config,
		logger,
		redisClient,
		courseClient,
		validationService,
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
	cookieManager := auth.NewCookieManager(config.JwtExpiration)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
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
) *http.RegistrationPeriodHandler {
	cookieManager := auth.NewCookieManager(config.JwtExpiration)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
		SecretKey:       config.SecretKey,
		TokenExpiration: config.JwtExpiration,
	})
	periodRepo := repository.NewRegistrationPeriodRepository(dbClients.WriteDB, dbClients.ReadDB)
	semesterRepo := repository.NewSemesterRepository(dbClients.WriteDB, dbClients.ReadDB)
	service := service.NewRegistrationPeriodService(
		periodRepo,
		semesterRepo,
		config,
		logger,
		redisClient,
	)
	handler := http.NewRegistrationPeriodHandler(service, cookieManager, tokenManager)
	return handler
}
