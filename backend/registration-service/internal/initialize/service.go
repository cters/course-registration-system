package initialize

import (
	"context"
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
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/ruleengine"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/worker"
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

	// ════════════════════════════════════════════════════════════════════════
	// Soft Rule Evaluator (Local Embedded Zen Engine)
	// ════════════════════════════════════════════════════════════════════════
	// Architecture: Instead of calling Decision Service via gRPC on every enrollment,
	// we embed a minimal Zen Engine locally and cache rule payloads in-memory.
	//   - RuleSyncWorker polls Decision Service every N minutes for rule updates (background)
	//   - RuleCache stores JDM payloads in RAM (read-heavy, write-rare)
	//   - LocalSoftRuleEvaluator evaluates rules in-process (~0.1ms, no network I/O)
	//
	// Fallback: If Decision Service is unreachable, cached rules continue to work.
	//           If no rules are cached, enrollment is ALLOWED (graceful degradation).
	var softRuleEvaluator port.SoftRuleEvaluator

	// 1. Initialize embedded Zen Engine (once, reused for all evaluations)
	zenEngine := ruleengine.NewZenEngine()

	// 2. Initialize in-memory rule cache
	ruleCache := cache.NewInMemoryRuleCache()

	// Wire rule cache updates to invalidate the ZenEngine's cached Decision objects.
	// When rules are reloaded (gRPC sync or JSON file), the old CGO Decision objects
	// are swapped out atomically so new evaluations use freshly-parsed payloads.
	ruleCache.SetOnUpdate(zenEngine.InvalidateCache)

	// 3. Create the rule evaluator adapter (ZenEngine + RuleCache)
	ruleEvaluator := ruleengine.NewRuleEvaluator(zenEngine, ruleCache)

	// 4. Create the local soft rule evaluator (implements port.SoftRuleEvaluator)
	softRuleEvaluator = infraService.NewLocalSoftRuleEvaluator(ruleEvaluator, ruleCache, logger)
	logger.Info("Local soft rule evaluator initialized (embedded Zen Engine)")

	// 5. Bootstrap rule cache on startup (gRPC retry → JSON file fallback)
	//    Then start background rule sync worker for periodic updates.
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
			logger.Warn("Failed to connect to Decision Service for rule sync, will retry",
				zap.String("addr", config.DecisionServiceURL), zap.Error(err))
		} else {
			decisionClient := decision.NewDecisionServiceClient(conn)

			// 5a. Bootstrap: fetch rules with retry (5 attempts, 3s interval)
			//     On success → RAM + JSON file
			//     On failure → load from existing JSON file
			//     No source available → soft rules will return error
			bootstrapper := worker.NewRuleCacheBootstrapper(
				decisionClient,
				ruleCache,
				logger,
				worker.DefaultBootstrapConfig(),
			)

			if bootstrapErr := bootstrapper.Bootstrap(context.Background()); bootstrapErr != nil {
				logger.Error("Rule cache bootstrap failed — soft rule evaluation will be unavailable",
					zap.Error(bootstrapErr),
				)
			}

			// 5b. Start periodic sync worker (continues after boot)
			syncInterval := 10 * time.Minute
			if config.RuleSyncInterval > 0 {
				syncInterval = config.RuleSyncInterval
			}

			ruleSyncWorker := worker.NewRuleSyncWorker(
				decisionClient,
				ruleCache,
				logger,
				worker.RuleSyncConfig{Interval: syncInterval},
			)

			// Start polling in background goroutine (stops when app shuts down)
			go ruleSyncWorker.Start(context.Background())
			logger.Info("Rule sync worker started",
				zap.String("decision_service_url", config.DecisionServiceURL),
				zap.Duration("sync_interval", syncInterval),
			)
		}
	} else {
		logger.Warn("Decision Service URL not configured, rule cache will remain empty (soft rules will return error)")
	}

	// Log channel for async audit logs
	logChan := make(chan *entity.RegistrationLog, 50000)
	logRepo := repository.NewLogRepository(dbClients.WriteDB, dbClients.ReadDB)
	logWorker := worker.NewLogWorkerWithChannel(logChan, logRepo, logger)
	const logWorkerCount = 2
	for i := 0; i < logWorkerCount; i++ {
		go logWorker.Start(context.Background())
	}
	logger.Info("Registration log worker started",
		zap.Int("buffer_size", cap(logChan)),
		zap.Int("workers", logWorkerCount),
	)

	// Async cache executor for post-write cache invalidation
	asyncExecutor := cache.NewAsyncExecutor(100, 2*time.Second, logger)

	// Build usecases
	snapshotBuilder := builder.NewEnrollmentSnapshotBuilder(cacheService, authClient, courseClient, logger)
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

	// ════════════════════════════════════════════════════════════════════════
	// Slot Reconciliation Worker (background)
	// Periodically syncs Redis slot counters with DB truth to fix ghost slots
	// caused by crashes between DB commit and Redis update.
	// ════════════════════════════════════════════════════════════════════════
	slotReconciler := worker.NewSlotReconciliationWorker(
		redisClient,
		regisRepo,
		cacheService,
		logger,
		worker.DefaultSlotReconciliationConfig(),
	)
	go slotReconciler.Start(context.Background())
	logger.Info("Slot reconciliation worker started", zap.Duration("interval", worker.DefaultSlotReconciliationConfig().Interval))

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
		redisClient,
		cacheService,
		logger,
		config,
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
