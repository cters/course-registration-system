package initialize

import (
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/builder"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/enrollment"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	perioduc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/period"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/registration"
	semesteruc "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/semester"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/event"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/provider"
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
	periodRepo := repository.NewRegistrationPeriodRepository(dbClients.WriteDB, dbClients.ReadDB)
	semesterRepo := repository.NewSemesterRepository(dbClients.WriteDB, dbClients.ReadDB)
	
	// Cache service
	cacheService := cache.NewCacheService(redisClient, courseClient, periodRepo, semesterRepo, regisRepo, logger)
	
	// Schedule infrastructure components
	scheduleCache := cache.NewScheduleCache(cache.DefaultCacheConfig(), redisClient)
	scheduleProvider := provider.NewScheduleProvider(courseClient, scheduleCache)
	conflictDomainService := schedule.NewConflictService()
	
	// Soft Rule Evaluator (JDM)
	var softRuleEvaluator port.SoftRuleEvaluator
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
	
	// Log channel for async audit logs
	logChan := make(chan *entity.RegistrationLog, 1000)

	// Async cache executor for post-write cache invalidation
	asyncExecutor := cache.NewAsyncExecutor(100, 2*time.Second, logger)
	
	// Build usecases
	snapshotBuilder := builder.NewEnrollmentSnapshotBuilder(regisRepo, authClient, courseClient, logger)
	hardEvaluator := enrollment.NewHardRuleEvaluator(logger, scheduleProvider, conflictDomainService)
	
	enrollmentUsecase := registration.NewEnrollmentUseCase(
		snapshotBuilder,
		hardEvaluator,
		softRuleEvaluator,
		cacheService,
		asyncExecutor,
		regisRepo,
		logger,
		authClient,
		conflictDomainService,
		logChan,
	)
	
	checkUserRegisteredClassUsecase := registration.NewCheckUserRegisteredClassUseCase(regisRepo, logger)
	getClassEnrollmentCountsUsecase := registration.NewGetClassEnrollmentCountsUseCase(regisRepo, logger)
	getDetailedRegisteredClassesUsecase := registration.NewGetDetailedRegisteredClassesUseCase(regisRepo, logger, periodRepo, courseClient)
	getRegisteredClassIDsUsecase := registration.NewGetRegisteredClassIDsUseCase(regisRepo, logger)
	getRegistrationResultUsecase := registration.NewGetRegistrationResultUseCase(regisRepo, logger)
	getStudentRegistrationsUsecase := registration.NewGetStudentRegistrationsUseCase(regisRepo, logger)
	withdrawUsecase := registration.NewWithdrawUsecase(regisRepo, cacheService, asyncExecutor, logger, logChan)
	changeClassUsecase := registration.NewChangeClassUsecase(regisRepo, cacheService, asyncExecutor, logger, logChan, scheduleProvider)
	
	eventBus := event.NewEventBus()
	handler := http.NewRegistrationHandler(
		enrollmentUsecase,
		checkUserRegisteredClassUsecase,
		getClassEnrollmentCountsUsecase,
		getDetailedRegisteredClassesUsecase,
		getRegisteredClassIDsUsecase,
		getRegistrationResultUsecase,
		getStudentRegistrationsUsecase,
		withdrawUsecase,
		changeClassUsecase,
		cookieManager,
		tokenManager,
		eventBus,
		logger,
	)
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

	createSemesterUsecase := semesteruc.NewCreateSemesterUsecase(semesterRepo, logger)
	listSemestersUsecase := semesteruc.NewListSemestersUsecase(semesterRepo, logger)
	getSemesterByIDUsecase := semesteruc.NewGetSemesterByIDUsecase(semesterRepo, logger)

	handler := http.NewSemesterHandler(
		createSemesterUsecase,
		listSemestersUsecase,
		getSemesterByIDUsecase,
		cookieManager,
		tokenManager,
	)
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

	createPeriodUsecase := perioduc.NewCreateRegistrationPeriodUsecase(periodRepo, semesterRepo, cacheService, logger)
	getPeriodByIdUsecase := perioduc.NewGetRegistrationPeriodByIdUsecase(cacheService, logger)
	getPeriodsUsecase := perioduc.NewGetRegistrationPeriodsUsecase(cacheService, logger)
	openPeriodUsecase := perioduc.NewOpenRegistrationPeriodUsecase(periodRepo, cacheService, logger)
	closePeriodUsecase := perioduc.NewCloseRegistrationPeriodUsecase(periodRepo, cacheService, logger)

	handler := http.NewRegistrationPeriodHandler(
		createPeriodUsecase,
		getPeriodByIdUsecase,
		getPeriodsUsecase,
		openPeriodUsecase,
		closePeriodUsecase,
		cookieManager,
		tokenManager,
	)
	return handler
}