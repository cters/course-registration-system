package grpc

import (
	"database/sql"
	"log"
	"net"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service"
	grpc_server "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/grpc"
	repo "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/persistence/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/course"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/pkg"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

func InitializeGRPCServer(
	config setting.Config,
	db *sql.DB,
	logger *zap.Logger,
	redisClient *redis.Client) {
	lis, err := net.Listen("tcp", ":"+config.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	courseRepo := repo.NewCourseRepository(db)
	subjectRepo := repo.NewSubjectRepository(db)
	courseInfo := service.CourseInfoImpl(
		courseRepo,
		subjectRepo,
		config,
		logger,
		redisClient,
	)

	grpcServer := grpc.NewServer()
	courseServer := grpc_server.NewCourseServer(courseInfo)

	course.RegisterCourseServiceServer(grpcServer, courseServer)
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
