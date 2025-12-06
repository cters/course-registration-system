package initialize

import (
	"database/sql"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils/auth"
	"go.uber.org/zap"
)

// initializes service, repository, and handler for course
func InitCourse(
	config setting.Config,
	db *sql.DB, 
	logger *zap.Logger,
	redisClient *redis.Client,
) *http.CourseHandler {
	cookieManager := auth.NewCookieManager(config.JwtExpiration)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
		SecretKey:        config.SecretKey,
		TokenExpiration:  config.JwtExpiration,
	})
	courseRepo := repo.NewCourseRepository(db)
	subjectRepo := repo.NewSubjectRepository(db)
	courseAdmin := service.CourseAdminImpl(
		courseRepo, 
		subjectRepo,
		config,
		logger,
		redisClient,	
	)
	courseInfo := service.CourseInfoImpl(
		courseRepo, 
		subjectRepo,
		config,
		logger,
		redisClient,
	)
	handler := http.NewCourseHandler(courseAdmin, courseInfo, cookieManager, tokenManager)
	return handler
}

func InitClass(
	config setting.Config,
	db *sql.DB,
	logger *zap.Logger,
	redisClient *redis.Client,
) *http.ClassHandler {
	classRepo := repo.NewClassRepository(db)
	
	// Initialize Auth Client	
	authClient, err := client.NewAuthClient(config.AuthServiceURL)
	if err != nil {
		logger.Error("Failed to initialize auth client", zap.Error(err))
		panic(err)
	}
	defer authClient.Close()
	classService := service.ClassServiceImpl(classRepo, authClient, logger, redisClient)
	handler := http.NewClassHandler(classService)
	return handler
}


func InitSchedule(
	config setting.Config,
	db *sql.DB,
	logger *zap.Logger,
	redisClient *redis.Client,
) *http.ScheduleHandler {
	scheduleRepo := repo.NewScheduleRepository(db)
	registrationClient, err := client.NewRegistrationClient(config.RegistrationServiceURL)
	if err != nil {
		logger.Error("Failed to initialize registration client", zap.Error(err))
		panic(err)
	}
	scheduleService := service.ScheduleServiceImpl(scheduleRepo, registrationClient, logger, redisClient)
	handler := http.NewScheduleHandler(scheduleService)
	return handler
}