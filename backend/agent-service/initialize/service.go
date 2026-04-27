package initialize

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	agentAdapter "gitlab.com/dacn9315724/course-registration-ddd/agent/adapter"
	appService "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/application/usecase"
	agentHttp "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/controller/http"
	decisionClient "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/infrastructure/client/decision"
	redisRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/infrastructure/persistence/redis"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/agent-service/internal/infrastructure/service"
	"go.uber.org/zap"
)

func InitAgentHandler(cfg Config, redisClient *redis.Client, logger *zap.Logger) (*agentHttp.AgentHandler, error) {
	// Gemini adapter
	geminiAdapter, err := agentAdapter.NewGeminiAdapter(context.Background(), cfg.GeminiAPIKey, cfg.GeminiModelName)
	if err != nil {
		return nil, fmt.Errorf("init gemini adapter: %w", err)
	}

	// Domain AI service
	aiSvc, err := geminisvc.NewDecisionAgentServiceImpl(geminiAdapter, logger)
	if err != nil {
		return nil, fmt.Errorf("init agent service: %w", err)
	}

	// Redis-backed conversation repository
	convRepo := redisRepo.NewConversationRepository(redisClient, cfg.ConversationTTL, cfg.MaxMessagesPerConversation)

	// Decision HTTP client
	client := decisionClient.NewClient(cfg.DecisionServiceURL)

	// Use case
	uc := usecase.NewModifyGraphUseCase(logger, client, aiSvc, convRepo, cfg.MaxHistoryMessages, cfg.MaxMessageLength)

	// Application service
	svc := appService.NewAgentServiceImpl(uc)

	return agentHttp.NewAgentHandler(svc), nil
}
