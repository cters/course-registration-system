package initialize

import (
	"github.com/redis/go-redis/v9"
	agentAppService "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/service"
	agentUseCase "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/application/usecase"
	agentHttp "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/controller/http"
	domainAgentService "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/service"
	agentRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/persistence/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	cacheRedis "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/cache/redis"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/engine"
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
	cache := cacheRedis.NewCacheManager(redisClient, cacheRedis.DefaultCacheManagerConfig())
	zenExecutor := engine.NewZenEngineExecutor()
	decisionService := service.NewDecisionApplicationService(
		unitOfWorkInstance,
		validator,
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

// AgentHandler ← AgentServiceImpl ← ModifyGraphUseCase ← aiService (DecisionAgentService)
// The aiService is built by NewAIService in ai_factory.go and injected here.
func InitAgentHandler(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	aiService domainAgentService.DecisionAgentService,
) (*agentHttp.AgentHandler, error) {
	decisionRepo := postgres.NewDecisionRepository(dbClients.WriteDB)
	agentRepository := agentRepo.NewAgentRepository(dbClients.WriteDB)
	modifyGraphUC := agentUseCase.NewModifyGraphUseCase(
		logger,
		decisionRepo,
		aiService,
		agentRepository,
	)
	appService := agentAppService.NewAgentServiceImpl(modifyGraphUC)
	handler := agentHttp.NewAgentHandler(appService)

	logger.Info("Agent handler initialized successfully")
	return handler, nil
}
