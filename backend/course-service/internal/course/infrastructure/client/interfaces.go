package client

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/registration"
)

// IAuthClient defines the interface for auth service client
type IAuthClient interface {
	GetInstructorById(ctx context.Context, instructorID string) (*auth.Instructor, error)
	GetInstructorsByIds(ctx context.Context, instructorIDs []string) ([]*auth.Instructor, error)
	Close() error
}

// IRegistrationClient defines the interface for registration service client
type IRegistrationClient interface {
	GetClassIDsByPeriodID(ctx context.Context, req *registration.GetClassIDsByPeriodIDRequest) (*registration.GetClassIDsByPeriodIDResponse, error)
	GetClassEnrollmentCounts(ctx context.Context, req *registration.GetClassEnrollmentCountsRequest) (*registration.GetClassEnrollmentCountsResponse, error)
	InitializeClassShards(ctx context.Context, req *registration.InitializeClassShardsRequest) (*registration.InitializeClassShardsResponse, error)
	Close() error
}

// Ensure AuthClient implements IAuthClient
var _ IAuthClient = (*AuthClient)(nil)

// Ensure RegistrationClient implements IRegistrationClient
var _ IRegistrationClient = (*RegistrationClient)(nil)
