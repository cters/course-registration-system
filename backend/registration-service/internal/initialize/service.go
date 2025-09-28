package initialize

import (
	// "database/sql"

	"database/sql"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/event"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"

	regisRepo "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"

	"go.uber.org/zap"
)

// initializes service, repository, and handler for registration
func InitRegistration(
	config setting.Config,
	db *sql.DB,
	logger *zap.Logger,
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
) *http.RegistrationHandler {
	cookieManager := auth.NewCookieManager(config.JwtExpiration)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
		SecretKey:       config.SecretKey,
		TokenExpiration: config.JwtExpiration,
	})
	regisRepo := regisRepo.NewRegistrationRepository(db)
	service := service.NewRegistrationService(
		regisRepo,
		config,
		tokenManager,
		logger,
		redisClient,
		courseClient,
	)
	eventBus := event.NewEventBus()
	handler := http.NewRegistrationHandler(service, cookieManager, tokenManager, eventBus)
	return handler
}
