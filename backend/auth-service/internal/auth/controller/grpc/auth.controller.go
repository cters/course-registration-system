package grpc

import (
	"context"
	"database/sql"
	"errors"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/proto/gen/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthServer struct {
	instructorService service.IInstructorService
	auth.UnimplementedAuthServiceServer
}

func (s *AuthServer) GetInstructorById(ctx context.Context, req *auth.GetInstructorByIdRequest) (*auth.GetInstructorByIdResponse, error) {
	instructor, err := s.instructorService.GetInstructorById(ctx, req.InstructorId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Errorf(codes.NotFound, "instructor not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to get instructor: %v", err)
	}

	return &auth.GetInstructorByIdResponse{
		Instructor: &auth.Instructor{
			InstructorId:   instructor.InstructorID,
			InstructorName: instructor.InstructorName,
			InstructorEmail: instructor.InstructorEmail,
		},
	}, nil
}

func (s *AuthServer) GetInstructorsByIds(ctx context.Context, req *auth.GetInstructorsByIdsRequest) (*auth.GetInstructorsByIdsResponse, error) {
	instructors, err := s.instructorService.GetInstructorsByIds(ctx, req.InstructorIds)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get instructors: %v", err)
	}

	authInstructors := make([]*auth.Instructor, 0, len(instructors))
	for _, instructor := range instructors {
		authInstructors = append(authInstructors, &auth.Instructor{
			InstructorId:   instructor.InstructorID,
			InstructorName: instructor.InstructorName,
			InstructorEmail: instructor.InstructorEmail,
		})
	}

	return &auth.GetInstructorsByIdsResponse{
		Instructors: authInstructors,
	}, nil
}

func NewAuthServer(instructorService service.IInstructorService) *AuthServer {
	return &AuthServer{
		instructorService: instructorService,
	}
}
