package integration

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/infrastructure/client"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/proto/gen/registration"
)

// MockAuthClient is a mock implementation of IAuthClient for testing
type MockAuthClient struct {
	GetInstructorByIdFunc    func(ctx context.Context, instructorID string) (*auth.Instructor, error)
	GetInstructorsByIdsFunc  func(ctx context.Context, instructorIDs []string) ([]*auth.Instructor, error)
	CloseFunc                func() error
}

func (m *MockAuthClient) GetInstructorById(ctx context.Context, instructorID string) (*auth.Instructor, error) {
	if m.GetInstructorByIdFunc != nil {
		return m.GetInstructorByIdFunc(ctx, instructorID)
	}
	// Default: return a dummy instructor
	return &auth.Instructor{
		InstructorId:    instructorID,
		InstructorName:  "Mock Instructor",
		InstructorEmail: "mock@test.com",
	}, nil
}

func (m *MockAuthClient) GetInstructorsByIds(ctx context.Context, instructorIDs []string) ([]*auth.Instructor, error) {
	if m.GetInstructorsByIdsFunc != nil {
		return m.GetInstructorsByIdsFunc(ctx, instructorIDs)
	}
	// Default: return dummy instructors for each ID
	var instructors []*auth.Instructor
	for _, id := range instructorIDs {
		instructors = append(instructors, &auth.Instructor{
			InstructorId:    id,
			InstructorName:  "Mock Instructor " + id,
			InstructorEmail: "mock" + id + "@test.com",
		})
	}
	return instructors, nil
}

func (m *MockAuthClient) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}

// Ensure MockAuthClient implements IAuthClient
var _ client.IAuthClient = (*MockAuthClient)(nil)

// MockRegistrationClient is a mock implementation of IRegistrationClient for testing
type MockRegistrationClient struct {
	GetClassIDsByPeriodIDFunc    func(ctx context.Context, req *registration.GetClassIDsByPeriodIDRequest) (*registration.GetClassIDsByPeriodIDResponse, error)
	GetClassEnrollmentCountsFunc func(ctx context.Context, req *registration.GetClassEnrollmentCountsRequest) (*registration.GetClassEnrollmentCountsResponse, error)
	InitializeClassShardsFunc    func(ctx context.Context, req *registration.InitializeClassShardsRequest) (*registration.InitializeClassShardsResponse, error)
	CloseFunc                    func() error
}

func (m *MockRegistrationClient) GetClassIDsByPeriodID(ctx context.Context, req *registration.GetClassIDsByPeriodIDRequest) (*registration.GetClassIDsByPeriodIDResponse, error) {
	if m.GetClassIDsByPeriodIDFunc != nil {
		return m.GetClassIDsByPeriodIDFunc(ctx, req)
	}
	// Default: return empty response
	return &registration.GetClassIDsByPeriodIDResponse{
		ClassIDs: []int32{},
	}, nil
}

func (m *MockRegistrationClient) GetClassEnrollmentCounts(ctx context.Context, req *registration.GetClassEnrollmentCountsRequest) (*registration.GetClassEnrollmentCountsResponse, error) {
	if m.GetClassEnrollmentCountsFunc != nil {
		return m.GetClassEnrollmentCountsFunc(ctx, req)
	}
	// Default: return empty response
	return &registration.GetClassEnrollmentCountsResponse{
		Enrollments: make(map[int32]int32),
	}, nil
}

func (m *MockRegistrationClient) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}

func (m *MockRegistrationClient) InitializeClassShards(ctx context.Context, req *registration.InitializeClassShardsRequest) (*registration.InitializeClassShardsResponse, error) {
	if m.InitializeClassShardsFunc != nil {
		return m.InitializeClassShardsFunc(ctx, req)
	}
	return &registration.InitializeClassShardsResponse{Success: true}, nil
}

// Ensure MockRegistrationClient implements IRegistrationClient
var _ client.IRegistrationClient = (*MockRegistrationClient)(nil)
