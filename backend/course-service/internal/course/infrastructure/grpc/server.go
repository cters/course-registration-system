package grpc

import (
	"context"
	"log"
	"net"
	"os/signal"
	"syscall"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	grpc_server "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/grpc"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/cache"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/course"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func InitializeGRPCServer(
	config setting.Config,
	dbClients *setting.DatabaseClients,
	logger *zap.Logger,
	redisClient *redis.Client,
	cacheExecutor *cache.AsyncCacheExecutor,
) {
	lis, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	courseRepo := repository.NewCourseRepository(dbClients.WriteDB, dbClients.ReadDB)
	subjectRepo := repository.NewSubjectRepository(dbClients.WriteDB, dbClients.ReadDB)
	classRepo := repository.NewClassRepository(dbClients.WriteDB, dbClients.ReadDB)
	scheduleRepo := repository.NewScheduleRepository(dbClients.WriteDB, dbClients.ReadDB)
	studentCourseTermRepo := repository.NewStudentCourseTermRepository(dbClients.WriteDB, dbClients.ReadDB)
	prerequisiteRepo := repository.NewPrerequisiteRepository(dbClients.WriteDB, dbClients.ReadDB)
	classDomainService := domainService.NewClassDomainService()
	// scheduleRepo := repository.NewScheduleRepository(dbClients.WriteDB, dbClients.ReadDB)

	courseInfo := service.CourseInfoImpl(
		courseRepo,
		cacheExecutor,
		subjectRepo,
		config,
		logger,
		redisClient,
	)

	// Initialize Auth Client
	authClient, err := client.NewAuthClient(config.AuthServiceURL)
	if err != nil {
		log.Fatalf("Failed to initialize auth client: %v", err)
	}
	defer authClient.Close()
	registrationClient, err := client.NewRegistrationClient(config.RegistrationServiceURL)
	if err != nil {
		log.Fatalf("Failed to initialize registration client: %v", err)
	}
	defer registrationClient.Close()

	scheduleService := service.ScheduleServiceImpl(
		scheduleRepo,
		registrationClient,
		logger,
		redisClient,
		cacheExecutor,
	)

	studentCourseTermService := service.NewStudentCourseTermService(studentCourseTermRepo, prerequisiteRepo)

	classService := service.ClassServiceImpl(
		classRepo,
		classDomainService,
		scheduleRepo,
		scheduleService,
		authClient,
		registrationClient,
		logger,
		redisClient,
		cacheExecutor,
		studentCourseTermRepo,
		prerequisiteRepo,
	)

	// scheduleService := service.ScheduleServiceImpl(
	// 	scheduleRepo,
	// 	registrationClient,
	// 	logger,
	// 	redisClient,
	// )

	grpcServer := grpc.NewServer()
	courseServer := grpc_server.NewCourseServer(courseInfo, classService, scheduleService, studentCourseTermService)

	course.RegisterCourseServiceServer(grpcServer, courseServer)
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("gRPC server listening at %v", lis.Addr())
		if err := grpcServer.Serve(lis); err != nil {
			log.Printf("gRPC stopped: %v", err)
		}
	}()

	// Wait for shutdown signal
	<-ctx.Done()
	log.Println("Shutdown signal received")

	// Graceful stop
	grpcServer.GracefulStop()

	lis.Close()
	authClient.Close()
	registrationClient.Close()

	log.Println("Server stopped gracefully")
}
