package service

import (
	"github.com/redis/go-redis/v9"
	operatorRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/internal/operator/domain/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/operator-service/pkg"
	"go.uber.org/zap"
)

type operatorService struct {
	operatorRepo operatorRepo.OperatorRepository	
	config setting.Config
	logger *zap.Logger
	redisClient *redis.Client
}

func NewOperatorService(
	operatorRepo operatorRepo.OperatorRepository, 
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
) OperatorService {
	return &operatorService{
		operatorRepo: operatorRepo,
		config: config,
		logger: logger,
		redisClient: redisClient,
	}
}
