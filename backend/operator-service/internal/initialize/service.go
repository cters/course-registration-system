package initialize

import (
	"database/sql"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/internal/operator/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/internal/operator/controller/http"
	operatorRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/internal/operator/infrastructure/persistence/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/pkg"
	"go.uber.org/zap"
)

// initializes service, repository, and handler for auth
func InitOperator(
	config setting.Config,
	db *sql.DB, 
	logger *zap.Logger,
	redisClient *redis.Client,
) *http.OperatorHandler {
	operatorRepo := operatorRepo.NewOperatorRepository(db)
	service := service.NewOperatorService(
		operatorRepo, 
		config,
		logger,
		redisClient,	
	)
	handler := http.NewOperatorHandler(service)
	return handler
}