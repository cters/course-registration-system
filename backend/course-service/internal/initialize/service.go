package initialize

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/http"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/repository"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/utils/auth"
	"go.uber.org/zap"
)

// initializes service, repository, and handler for course
func InitCourse(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	cacheExecutor *cache.AsyncCacheExecutor,
) *http.CourseHandler {
	cookieManager := auth.NewCookieManager(config.JwtExpiration)
	tokenManager := auth.NewTokenManager(&auth.JWTCfg{
		SecretKey:       config.SecretKey,
		TokenExpiration: config.JwtExpiration,
	})
	courseRepo := repo.NewCourseRepository(dbClients.WriteDB, dbClients.ReadDB)
	subjectRepo := repo.NewSubjectRepository(dbClients.WriteDB, dbClients.ReadDB)
	courseAdmin := service.CourseAdminImpl(
		courseRepo,
		subjectRepo,
		config,
		logger,
		redisClient,
		cacheExecutor,
	)

	subjectSearchCache := cache.NewSearchSubjectCache()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		subjects, err := subjectRepo.GetAllSubjects(ctx)
		if err != nil {
			logger.Error("[search-cache] Failed to load subjects for warm-up", zap.Error(err))
			return
		}
		rawData := make([]cache.SearchSubject, 0, len(subjects))
		for _, s := range subjects {
			rawData = append(rawData, cache.SearchSubject{
				SubjectID:    s.SubjectID,
				SubjectTitle: s.SubjectTitle,
				SubjectCredit: int(s.SubjectCredit),
			})
		}
		subjectSearchCache.LoadData(rawData)
		logger.Info("[search-cache] Subject trigram index ready", zap.Int("subjects", len(rawData)))
	}()

	courseInfo := service.CourseInfoImpl(
		courseRepo,
		cacheExecutor,
		subjectRepo,
		config,
		logger,
		redisClient,
		subjectSearchCache,
	)
	handler := http.NewCourseHandler(courseAdmin, courseInfo, cookieManager, tokenManager)
	return handler
}

func InitClass(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	cacheExecutor *cache.AsyncCacheExecutor,
) *http.ClassHandler {
	classRepo := repo.NewClassRepository(dbClients.WriteDB, dbClients.ReadDB)
	studentCourseTermRepo := repo.NewStudentCourseTermRepository(dbClients.WriteDB, dbClients.ReadDB)
	prerequisiteRepo := repo.NewPrerequisiteRepository(dbClients.WriteDB, dbClients.ReadDB)

	// Initialize Auth Client
	authClient, err := client.NewAuthClient(config.AuthServiceURL)
	if err != nil {
		logger.Error("Failed to initialize auth client", zap.Error(err))
		panic(err)
	}
	defer authClient.Close()
	classDomainService := domainService.NewClassDomainService()
	scheduleRepo := repo.NewScheduleRepository(dbClients.WriteDB, dbClients.ReadDB)
	
	// Initialize Schedule Service
	registrationClient, err := client.NewRegistrationClient(config.RegistrationServiceURL)
	if err != nil {
		logger.Error("Failed to initialize registration client", zap.Error(err))
		panic(err)
	}
	scheduleService := service.ScheduleServiceImpl(scheduleRepo, registrationClient, logger, redisClient, cacheExecutor)
	
	classService := service.ClassServiceImpl(classRepo, classDomainService, scheduleRepo, scheduleService, authClient, registrationClient, logger, redisClient, cacheExecutor, studentCourseTermRepo, prerequisiteRepo)
	handler := http.NewClassHandler(classService)
	return handler
}

func InitSchedule(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	cacheExecutor *cache.AsyncCacheExecutor,
) *http.ScheduleHandler {
	scheduleRepo := repo.NewScheduleRepository(dbClients.WriteDB, dbClients.ReadDB)
	registrationClient, err := client.NewRegistrationClient(config.RegistrationServiceURL)
	if err != nil {
		logger.Error("Failed to initialize registration client", zap.Error(err))
		panic(err)
	}
	scheduleService := service.ScheduleServiceImpl(scheduleRepo, registrationClient, logger, redisClient, cacheExecutor)
	handler := http.NewScheduleHandler(scheduleService)
	return handler
}

func InitStudentCourseTerm(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
) service.StudentCourseTermService {
	studentCourseTermRepo := repo.NewStudentCourseTermRepository(dbClients.WriteDB, dbClients.ReadDB)
	prerequisiteRepo := repo.NewPrerequisiteRepository(dbClients.WriteDB, dbClients.ReadDB)
	studentCourseTermService := service.NewStudentCourseTermService(studentCourseTermRepo, prerequisiteRepo)
	return studentCourseTermService
}
