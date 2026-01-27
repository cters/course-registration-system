package initialize

import (
	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	cacheRedis "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/cache/redis"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/engine"
	messagingRedis "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/messaging/redis"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/persistence/decision/postgres"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg"
	"go.uber.org/zap"
)

// initializes service, repository for decision
func InitDecision(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
) *service.DecisionApplicationService {
	unitOfWorkInstance := postgres.NewUnitOfWork(dbClients.WriteDB, dbClients.ReadDB)
	validator := decision.DecisionValidator{}
	eventPublisher := messagingRedis.NewEventPublisher(redisClient)
	cache := cacheRedis.NewCacheManager(redisClient, cacheRedis.DefaultCacheManagerConfig())
	zenExecutor := engine.NewZenEngineExecutor()
	decisionService := service.NewDecisionApplicationService(
		unitOfWorkInstance,
		validator,
		eventPublisher,
		cache,
		zenExecutor,
		config,
		logger,
	)
	return decisionService
}

// initializes HTTP handler for decision
func InitDecisionHandler(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
) *http.DecisionHandler {
	decisionService := InitDecision(config, dbClients, logger, redisClient)
	handler := http.NewDecisionHandler(decisionService)
	return handler
}