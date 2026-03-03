package grpc

import (
	"context"
	"database/sql"
	"errors"

	usecase "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/usecase/registration"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/registration"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RegistrationServer struct {
	getRegisteredClassIDsUsecase    *usecase.GetRegisteredClassIDsUsecase
	getClassEnrollmentCountsUsecase *usecase.GetClassEnrollmentCountsUsecase
	initializeClassShardsUsecase    *usecase.InitializeClassShardsUseCase
	registration.UnimplementedRegistrationServiceServer
}

func (s *RegistrationServer) GetClassIDsByPeriodID(ctx context.Context, req *registration.GetClassIDsByPeriodIDRequest) (resp *registration.GetClassIDsByPeriodIDResponse, err error) {
	out, err := s.getRegisteredClassIDsUsecase.Execute(ctx, req.StudentID, req.PeriodID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, status.Errorf(codes.NotFound, "class not found")
		}
		return nil, status.Errorf(codes.Internal, "failed to retrieve class: %v", err)
	}

	resp = &registration.GetClassIDsByPeriodIDResponse{
		ClassIDs: out,
	}

	return resp, nil
}

func (s *RegistrationServer) GetClassEnrollmentCounts(ctx context.Context, req *registration.GetClassEnrollmentCountsRequest) (resp *registration.GetClassEnrollmentCountsResponse, err error) {
	counts, err := s.getClassEnrollmentCountsUsecase.Execute(ctx, req.ClassIDs)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to retrieve class enrollment counts: %v", err)
	}

	resp = &registration.GetClassEnrollmentCountsResponse{
		Enrollments: counts,
	}

	return resp, nil
}

func (s *RegistrationServer) InitializeClassShards(ctx context.Context, req *registration.InitializeClassShardsRequest) (*registration.InitializeClassShardsResponse, error) {
	err := s.initializeClassShardsUsecase.Execute(ctx, req.ClassID, req.TotalCapacity)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to initialize class shards: %v", err)
	}
	return &registration.InitializeClassShardsResponse{Success: true}, nil
}

func NewRegistrationServer(
	getRegisteredClassIDsUsecase *usecase.GetRegisteredClassIDsUsecase,
	getClassEnrollmentCountsUsecase *usecase.GetClassEnrollmentCountsUsecase,
	initializeClassShardsUsecase *usecase.InitializeClassShardsUseCase,
) *RegistrationServer {
	return &RegistrationServer{
		getRegisteredClassIDsUsecase:    getRegisteredClassIDsUsecase,
		getClassEnrollmentCountsUsecase: getClassEnrollmentCountsUsecase,
		initializeClassShardsUsecase:    initializeClassShardsUsecase,
	}
}
