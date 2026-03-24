package initialize

import (
	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/http"
	authRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/persistence/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/infrastructure/persistence/sqlc"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/utils/auth"
	"go.uber.org/zap"
)

// initializes service, repository, and handler for auth
func InitAuth(
	config setting.Config,
	dbClients *DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
) (*http.AuthHandler, *http.SystemHandler) {
	cookieManager := auth.NewCookieManager(config.JwtExpiration)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
		SecretKey: config.SecretKey,
		TokenExpiration: config.JwtExpiration,
	})
	authRepo := authRepo.NewAuthRepository(dbClients.WriteDB, dbClients.ReadDB,
		sqlc.New(dbClients.WriteDB), sqlc.New(dbClients.ReadDB))
	service := service.NewAuthService(
		authRepo, 
		config,
		tokenManager,
		logger,
		redisClient,	
	)
	handler := http.NewAuthHandler(service, cookieManager)
	systemHandler := http.NewSystemHandler(service)
	return handler, systemHandler
}