package builder

import (
"context"
"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
"github.com/stretchr/testify/mock"
"google.golang.org/grpc"
)

type mockCacheService struct {
service.CacheService
mock.Mock
}

func (m *mockCacheService) GetStudentEnrollmentFacts(ctx context.Context, studentID string) (*entity.CacheableStudentEnrollmentFacts, error) {
args := m.Called(ctx, studentID)
if args.Get(0) == nil {
return nil, args.Error(1)
}
return args.Get(0).(*entity.CacheableStudentEnrollmentFacts), args.Error(1)
}

func (m *mockCacheService) GetSubjectRuleFact(ctx context.Context, subjectID string) (*entity.CacheableSubjectPrereqMask, error) {
args := m.Called(ctx, subjectID)
if args.Get(0) == nil {
return nil, args.Error(1)
}
return args.Get(0).(*entity.CacheableSubjectPrereqMask), args.Error(1)
}

func (m *mockCacheService) GetStudentPassedMask(ctx context.Context, studentID string) (*entity.CacheableStudentPassedMask, error) {
args := m.Called(ctx, studentID)
if args.Get(0) == nil {
return nil, args.Error(1)
}
return args.Get(0).(*entity.CacheableStudentPassedMask), args.Error(1)
}

func (m *mockCacheService) GetClassFact(ctx context.Context, classID int32) (*course.GetClassFactResponse, error) {
args := m.Called(ctx, classID)
if args.Get(0) == nil {
return nil, args.Error(1)
}
return args.Get(0).(*course.GetClassFactResponse), args.Error(1)
}

func (m *mockCacheService) GetStudentRegistrations(ctx context.Context, studentID string, periodID int32) ([]*entity.Registration, error) {
args := m.Called(ctx, studentID, periodID)
if args.Get(0) == nil {
return nil, args.Error(1)
}
return args.Get(0).([]*entity.Registration), args.Error(1)
}

type mockAuthClient struct {
auth.AuthServiceClient
mock.Mock
}

func (m *mockAuthClient) GetStudentEnrollmentFacts(ctx context.Context, in *auth.GetStudentEnrollmentFactsRequest, opts ...grpc.CallOption) (*auth.GetStudentEnrollmentFactsResponse, error) {
args := m.Called(ctx, in)
if args.Get(0) == nil {
return nil, args.Error(1)
}
return args.Get(0).(*auth.GetStudentEnrollmentFactsResponse), args.Error(1)
}

type mockCourseClient struct {
course.CourseServiceClient
mock.Mock
}

