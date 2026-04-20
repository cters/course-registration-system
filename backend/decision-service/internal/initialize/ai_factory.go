package initialize

import (
	"context"
	"fmt"

	agentAdapter "gitlab.com/dacn9315724/course-registration-ddd/agent/adapter"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/domain/service"
	infraService "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision-agent/infrastructure/service"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg"
	"go.uber.org/zap"
)

// NewAIService builds the DecisionAgentService from config.
// Default provider is "gemini" (backward compatible with GEMINI_API_KEY / GEMINI_MODEL_NAME).
// Set AI_PROVIDER=gemini (or leave blank) to keep the current behavior.
// Set CANARY_WEIGHT > 0 to enable canary routing to a secondary provider.
func NewAIService(config setting.Config, logger *zap.Logger) (domainService.DecisionAgentService, error) {
	primary, err := buildProvider(config.AIProvider, config, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to build primary AI provider: %w", err)
	}

	if config.CanaryWeight <= 0 || config.CanaryAIProvider == "" {
		return primary, nil
	}

	canary, err := buildProvider(config.CanaryAIProvider, config, logger)
	if err != nil {
		logger.Warn("Failed to build canary provider, falling back to primary only",
			zap.String("canary_provider", config.CanaryAIProvider),
			zap.Error(err),
		)
		return primary, nil
	}

	logger.Info("Canary routing enabled",
		zap.String("primary", config.AIProvider),
		zap.String("canary", config.CanaryAIProvider),
		zap.Float64("weight", config.CanaryWeight),
	)
	return infraService.NewCanaryAIProvider(primary, canary, config.CanaryWeight, logger), nil
}

// buildProvider constructs a single provider service by name.
// Currently only "gemini" is supported; extend this switch to add new providers.
func buildProvider(provider string, config setting.Config, logger *zap.Logger) (domainService.DecisionAgentService, error) {
	if provider == "" {
		provider = "gemini"
	}

	switch provider {
	case "gemini":
		modelName := config.AIModel
		if modelName == "" {
			modelName = config.GeminiModelName
		}
		adapter, err := agentAdapter.NewGeminiAdapter(context.Background(), config.GeminiAPIKey, modelName)
		if err != nil {
			return nil, fmt.Errorf("gemini adapter: %w", err)
		}
		return infraService.NewDecisionAgentServiceImplWithAdapter(adapter, logger)

	default:
		return nil, fmt.Errorf("unsupported AI provider %q; supported: gemini", provider)
	}
}
