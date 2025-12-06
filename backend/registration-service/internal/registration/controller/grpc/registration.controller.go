package grpc

import (
	"context"
	"database/sql"
	"errors"

	registration_service "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/registration"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RegistrationServer struct {
	registrationService registration_service.RegistrationService
	registration.UnimplementedRegistrationServiceServer
}

func (s *RegistrationServer) GetClassIDsByPeriodID(ctx context.Context, req *registration.GetClassIDsByPeriodIDRequest) (resp *registration.GetClassIDsByPeriodIDResponse, err error) {
	out, err := s.registrationService.GetClassIDsByPeriodID(ctx, req.StudentID, req.PeriodID)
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

func NewRegistrationServer(
	registrationService registration_service.RegistrationService,
) *RegistrationServer {
	return &RegistrationServer{
		registrationService: registrationService,
	}
}
