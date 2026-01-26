package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/prerequisite"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// ============================================================================
// Mock Implementations
// ============================================================================

// MockRegistrationRepository mocks the registration repository
type MockRegistrationRepository struct {
	mock.Mock
}

func (m *MockRegistrationRepository) CreateRegistrationWithTx(ctx context.Context, registration *entity.Registration) (int32, error) {
	args := m.Called(ctx, registration)
	return args.Get(0).(int32), args.Error(1)
}

func (m *MockRegistrationRepository) CheckUserRegisteredClass(ctx context.Context, studentID string, classID int32) (bool, error) {
	args := m.Called(ctx, studentID, classID)
	return args.Bool(0), args.Error(1)
}

func (m *MockRegistrationRepository) UpdateRegistrationStatus(ctx context.Context, registrationID int32, status string) error {
	args := m.Called(ctx, registrationID, status)
	return args.Error(0)
}

func (m *MockRegistrationRepository) UpdateRegistrationStatusByClassIDAndStudentID(ctx context.Context, classID int32, studentID string, status string) (*entity.Registration, error) {
	args := m.Called(ctx, classID, studentID, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) GetRegistrationByID(ctx context.Context, registrationID int32) (*entity.Registration, error) {
	args := m.Called(ctx, registrationID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) GetRegistrationByClassIdAndStudentId(ctx context.Context, classID int32, studentID string) (*entity.Registration, error) {
	args := m.Called(ctx, classID, studentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) ListRegistrationsByStatus(ctx context.Context, status string, limit, offset int32) ([]*entity.Registration, error) {
	args := m.Called(ctx, status, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) ChangeClass(ctx context.Context, classID int32, studentID string, newClassID int32) error {
	args := m.Called(ctx, classID, studentID, newClassID)
	return args.Error(0)
}

func (m *MockRegistrationRepository) UpdateRegistrationChangeClass(ctx context.Context, req *repository.RegistrationChangeClassRequest) error {
	args := m.Called(ctx, req)
	return args.Error(0)
}

func (m *MockRegistrationRepository) GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*entity.Registration, error) {
	args := m.Called(ctx, studentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) GetRegistrationResults(ctx context.Context, periodID int32) ([]*entity.Registration, error) {
	args := m.Called(ctx, periodID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) GetRegistrationsByStudentIdAndPeriodId(ctx context.Context, studentID string, periodID int32) ([]*entity.Registration, error) {
	args := m.Called(ctx, studentID, periodID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) GetSuccessfulRegistrationsClassIdsByStudentId(ctx context.Context, studentID string) ([]int32, error) {
	args := m.Called(ctx, studentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]int32), args.Error(1)
}

func (m *MockRegistrationRepository) GetSuccessfulRegistrationsByStudentAndSemester(ctx context.Context, studentID string, semesterID int32) ([]*entity.Registration, error) {
	args := m.Called(ctx, studentID, semesterID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entity.Registration), args.Error(1)
}

func (m *MockRegistrationRepository) RecalculateStudentSemesterCredit(ctx context.Context, studentID string, semesterID int32) error {
	args := m.Called(ctx, studentID, semesterID)
	return args.Error(0)
}

func (m *MockRegistrationRepository) GetStudentSemesterTotalCredits(ctx context.Context, studentID string, semesterID int32) (int32, error) {
	args := m.Called(ctx, studentID, semesterID)
	return args.Get(0).(int32), args.Error(1)
}

func (m *MockRegistrationRepository) AtomicIncrementStudentCredits(ctx context.Context, studentID string, semesterID int32, classCredits int32, studentMaxCredits int32) (int64, error) {
	args := m.Called(ctx, studentID, semesterID, classCredits, studentMaxCredits)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRegistrationRepository) AtomicDecrementStudentCredits(ctx context.Context, studentID string, semesterID int32, classCredits int32) (int64, error) {
	args := m.Called(ctx, studentID, semesterID, classCredits)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRegistrationRepository) AtomicIncrementRegistrationCount(ctx context.Context, classID int32, theoryCapacity int32) (int64, error) {
	args := m.Called(ctx, classID, theoryCapacity)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRegistrationRepository) AtomicDecrementRegistrationCount(ctx context.Context, classID int32) (int64, error) {
	args := m.Called(ctx, classID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockRegistrationRepository) GetRegistrationCount(ctx context.Context, classID int32) (int32, error) {
	args := m.Called(ctx, classID)
	return args.Get(0).(int32), args.Error(1)
}

func (m *MockRegistrationRepository) GetRegistrationCounts(ctx context.Context, classIDs []int32) (map[int32]int32, error) {
	args := m.Called(ctx, classIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[int32]int32), args.Error(1)
}

func (m *MockRegistrationRepository) UpsertRegistrationCount(ctx context.Context, classID int32) (int32, error) {
	args := m.Called(ctx, classID)
	return args.Get(0).(int32), args.Error(1)
}

func (m *MockRegistrationRepository) ExecuteEnrollmentTx(ctx context.Context, input *repository.EnrollmentTxInput) (*repository.EnrollmentTxResult, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.EnrollmentTxResult), args.Error(1)
}

// MockCacheService mocks the cache service
type MockCacheService struct {
	mock.Mock
}

func (m *MockCacheService) GetClassFact(ctx context.Context, classID int32) (*course.GetClassFactResponse, error) {
	args := m.Called(ctx, classID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetClassFactResponse), args.Error(1)
}

func (m *MockCacheService) InvalidateClassFact(ctx context.Context, classID int32) error {
	args := m.Called(ctx, classID)
	return args.Error(0)
}

func (m *MockCacheService) GetPeriodInfo(ctx context.Context, periodID int32) (*entity.RegistrationPeriods, error) {
	args := m.Called(ctx, periodID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.RegistrationPeriods), args.Error(1)
}

func (m *MockCacheService) GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error) {
	args := m.Called(ctx, periodID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.RegistrationPeriodsRes), args.Error(1)
}

func (m *MockCacheService) InvalidatePeriodInfo(ctx context.Context, periodID int32) error {
	args := m.Called(ctx, periodID)
	return args.Error(0)
}

func (m *MockCacheService) GetRegistrationPeriodsFiltered(ctx context.Context, filter *dto.GetRegistrationPeriodsFilterReq) (*dto.PaginatedRegistrationPeriodsRes, error) {
	args := m.Called(ctx, filter)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.PaginatedRegistrationPeriodsRes), args.Error(1)
}

func (m *MockCacheService) GetRegistrationPeriods(ctx context.Context, isActive *bool) ([]*dto.RegistrationPeriodsRes, error) {
	args := m.Called(ctx, isActive)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*dto.RegistrationPeriodsRes), args.Error(1)
}

func (m *MockCacheService) InvalidateRegistrationPeriodsBySemester(ctx context.Context, semesterID int32) error {
	args := m.Called(ctx, semesterID)
	return args.Error(0)
}

func (m *MockCacheService) InvalidateRegistrationPeriods(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockCacheService) GetSemesterInfo(ctx context.Context, semesterID int32) (*entity.Semester, error) {
	args := m.Called(ctx, semesterID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.Semester), args.Error(1)
}

func (m *MockCacheService) InvalidateSemesterInfo(ctx context.Context, semesterID int32) error {
	args := m.Called(ctx, semesterID)
	return args.Error(0)
}

func (m *MockCacheService) ReserveSlot(ctx context.Context, classID int32, capacity int32) error {
	args := m.Called(ctx, classID, capacity)
	return args.Error(0)
}

func (m *MockCacheService) ReleaseSlot(ctx context.Context, classID int32) error {
	args := m.Called(ctx, classID)
	return args.Error(0)
}

// MockAuthClient mocks the auth gRPC client
type MockAuthClient struct {
	mock.Mock
}

func (m *MockAuthClient) GetStudentEnrollmentFacts(ctx context.Context, req *authproto.GetStudentEnrollmentFactsRequest, opts ...grpc.CallOption) (*authproto.GetStudentEnrollmentFactsResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*authproto.GetStudentEnrollmentFactsResponse), args.Error(1)
}

// MockCourseClient mocks the course gRPC client
type MockCourseClient struct {
	mock.Mock
}

func (m *MockCourseClient) GetEnrollmentFacts(ctx context.Context, req *course.GetEnrollmentFactsRequest, opts ...grpc.CallOption) (*course.GetEnrollmentFactsResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetEnrollmentFactsResponse), args.Error(1)
}

func (m *MockCourseClient) GetFullCourseInfoById(ctx context.Context, req *course.GetCourseByIdRequest, opts ...grpc.CallOption) (*course.GetCourseByIdResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetCourseByIdResponse), args.Error(1)
}

func (m *MockCourseClient) GetClassDetails(ctx context.Context, req *course.GetClassDetailsRequest, opts ...grpc.CallOption) (*course.GetClassDetailsResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetClassDetailsResponse), args.Error(1)
}

func (m *MockCourseClient) GetClassesByIds(ctx context.Context, req *course.GetClassesByIdsRequest, opts ...grpc.CallOption) (*course.GetClassesByIdsResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetClassesByIdsResponse), args.Error(1)
}

func (m *MockCourseClient) GetSchedulesByClassIDs(ctx context.Context, req *course.GetSchedulesByClassIDsRequest, opts ...grpc.CallOption) (*course.GetSchedulesByClassIDsResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetSchedulesByClassIDsResponse), args.Error(1)
}

func (m *MockCourseClient) GetStudentCourseHistoryByCourse(ctx context.Context, req *course.GetStudentCourseHistoryRequest, opts ...grpc.CallOption) (*course.GetStudentCourseHistoryResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetStudentCourseHistoryResponse), args.Error(1)
}

func (m *MockCourseClient) CheckIfStudentTakesSubject(ctx context.Context, req *course.CheckIfStudentTakesSubjectRequest, opts ...grpc.CallOption) (*course.CheckIfStudentTakesSubjectResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.CheckIfStudentTakesSubjectResponse), args.Error(1)
}

func (m *MockCourseClient) GetStudentPrerequisiteInfo(ctx context.Context, req *course.GetStudentPrerequisiteInfoRequest, opts ...grpc.CallOption) (*course.GetStudentPrerequisiteInfoResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetStudentPrerequisiteInfoResponse), args.Error(1)
}

func (m *MockCourseClient) GetClassFact(ctx context.Context, req *course.GetClassFactRequest, opts ...grpc.CallOption) (*course.GetClassFactResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetClassFactResponse), args.Error(1)
}

func (m *MockCourseClient) GetStudentPassedSubjectsMask(ctx context.Context, req *course.GetStudentPassedSubjectsMaskRequest, opts ...grpc.CallOption) (*course.GetStudentPassedSubjectsMaskResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetStudentPassedSubjectsMaskResponse), args.Error(1)
}

func (m *MockCourseClient) GetSubjectPrerequisiteMask(ctx context.Context, req *course.GetSubjectPrerequisiteMaskRequest, opts ...grpc.CallOption) (*course.GetSubjectPrerequisiteMaskResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetSubjectPrerequisiteMaskResponse), args.Error(1)
}

func (m *MockCourseClient) GetSubjectsMaskByClassIDs(ctx context.Context, req *course.GetSubjectsMaskByClassIDsRequest, opts ...grpc.CallOption) (*course.GetSubjectsMaskByClassIDsResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*course.GetSubjectsMaskByClassIDsResponse), args.Error(1)
}

// MockScheduleProvider mocks the schedule provider for conflict service
type MockScheduleProvider struct {
	mock.Mock
}

func (m *MockScheduleProvider) GetSchedulesByClassIDs(ctx context.Context, classIDs []int32) ([]*course.Schedule, error) {
	args := m.Called(ctx, classIDs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*course.Schedule), args.Error(1)
}

// ============================================================================
// Test Helpers
// ============================================================================

// testRegistrationService creates a test registration service with mocks
type testRegistrationService struct {
	service              *registrationService
	mockRegisRepo        *MockRegistrationRepository
	mockCacheService     *MockCacheService
	mockAuthClient       *MockAuthClient
	mockCourseClient     *MockCourseClient
	mockScheduleProvider *MockScheduleProvider
}

func newTestRegistrationService(t *testing.T) *testRegistrationService {
	logger := zap.NewNop()
	config := setting.Config{}

	mockRegisRepo := new(MockRegistrationRepository)
	mockCacheService := new(MockCacheService)
	mockAuthClient := new(MockAuthClient)
	mockCourseClient := new(MockCourseClient)
	mockScheduleProvider := new(MockScheduleProvider)

	// Create conflict service with mock provider
	cacheConfig := schedule.DefaultCacheConfig()
	cacheConfig.EnableL2 = false
	scheduleCache := schedule.NewScheduleCache(cacheConfig, nil)
	conflictService := schedule.NewConflictService(mockScheduleProvider, scheduleCache)

	svc := &registrationService{
		regisRepo:       mockRegisRepo,
		config:          config,
		logger:          logger,
		redisClient:     nil,
		courseClient:    mockCourseClient,
		authClient:      mockAuthClient,
		cacheService:    mockCacheService,
		logChan:         make(chan *entity.RegistrationLog, 1000),
		conflictService: conflictService,
	}

	return &testRegistrationService{
		service:              svc,
		mockRegisRepo:        mockRegisRepo,
		mockCacheService:     mockCacheService,
		mockAuthClient:       mockAuthClient,
		mockCourseClient:     mockCourseClient,
		mockScheduleProvider: mockScheduleProvider,
	}
}

// ============================================================================
// HARD RULE TESTS - Tests for prerequisite and schedule conflict checks
// ============================================================================

// TestEnroll_PrerequisiteCheck_MissingRequired tests that enrollment fails
// when required prerequisites are not met (bitmask check)
func TestEnroll_PrerequisiteCheck_MissingRequired(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	// Setup: Student wants to register for class 401 (subject CS401)
	// CS401 requires CS201 (bitmask index 5) but student hasn't completed it
	req := &dto.RegisterClassReq{
		StudentId:        "2012345",
		ClassId:          401,
		CourseId:         401,
		PeriodId:         1,
		GroupClass:       "L01",
		RegistrationDate: time.Now(),
	}

	// Mock: No existing registrations in this period
	ts.mockRegisRepo.On("GetRegistrationsByStudentIdAndPeriodId", mock.Anything, "2012345", int32(1)).Return(
		[]*entity.Registration{},
		nil,
	)

	// Mock: Student is not already registered for this class (pre-check)
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(401)).Return(
		false, // Not already registered
		nil,
	)

	// Mock: Student facts from Auth Service
	ts.mockAuthClient.On("GetStudentEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&authproto.GetStudentEnrollmentFactsResponse{
			Facts: &authproto.StudentEnrollmentFacts{
				StudentType: "REGULAR",
				MaxCredits:  24,
			},
		},
		nil,
	)

	// Mock: GetEnrollmentFacts - CS401 requires CS201 (bit 5) but student passed nothing
	// RequiredMask = 0b100000 (bit 5 set = CS201 required)
	// PassedSubjectsMask = 0 (student hasn't passed anything)
	ts.mockCourseClient.On("GetEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&course.GetEnrollmentFactsResponse{
			ClassId:            401,
			SubjectId:          "CS401",
			TheoryCapacity:     50,
			PracticeCapacity:   30,
			SubjectCredits:     3,
			RequiredMask:       1 << 5, // CS201 is bit 5
			ParallelMask:       0,
			PassedSubjectsMask: 0, // Student hasn't passed CS201
			TotalCreditsEarned: 0,
		},
		nil,
	)

	// Execute
	err := ts.service.Enroll(ctx, req)

	// Assert: Should fail with prerequisite error
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "PREREQUISITE")
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockAuthClient.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestEnroll_PrerequisiteCheck_RequiredMet tests successful enrollment
// when all required prerequisites are met
func TestEnroll_PrerequisiteCheck_RequiredMet(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	req := &dto.RegisterClassReq{
		StudentId:        "2012345",
		ClassId:          401,
		CourseId:         401,
		PeriodId:         1,
		GroupClass:       "L01",
		RegistrationDate: time.Now(),
	}

	// Mock: No existing registrations
	ts.mockRegisRepo.On("GetRegistrationsByStudentIdAndPeriodId", mock.Anything, "2012345", int32(1)).Return(
		[]*entity.Registration{},
		nil,
	)

	// Mock: Student is not already registered for this class (pre-check)
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(401)).Return(
		false,
		nil,
	)

	// Mock: Student facts
	ts.mockAuthClient.On("GetStudentEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&authproto.GetStudentEnrollmentFactsResponse{
			Facts: &authproto.StudentEnrollmentFacts{
				StudentType: "REGULAR",
				MaxCredits:  24,
			},
		},
		nil,
	)

	// Mock: GetEnrollmentFacts - Student HAS completed CS201 (bit 5)
	ts.mockCourseClient.On("GetEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&course.GetEnrollmentFactsResponse{
			ClassId:            401,
			SubjectId:          "CS401",
			TheoryCapacity:     50,
			PracticeCapacity:   30,
			SubjectCredits:     3,
			RequiredMask:       1 << 5,      // CS201 required
			ParallelMask:       0,
			PassedSubjectsMask: 1 << 5,      // Student passed CS201!
			TotalCreditsEarned: 3,
		},
		nil,
	)

	// Mock: Period info for saga
	ts.mockCacheService.On("GetPeriodInfo", mock.Anything, int32(1)).Return(
		&entity.RegistrationPeriods{
			PeriodID:   1,
			SemesterID: 1,
		},
		nil,
	)

	// Mock: Class fact for transaction
	ts.mockCacheService.On("GetClassFact", mock.Anything, int32(401)).Return(
		&course.GetClassFactResponse{
			SubjectID:        "CS401",
			TheoryCapacity:   50,
			PracticeCapacity: 30,
		},
		nil,
	)

	// Mock: ExecuteEnrollmentTx 
	ts.mockRegisRepo.On("ExecuteEnrollmentTx", mock.Anything, mock.Anything).Return(
		&repository.EnrollmentTxResult{RegistrationID: 1},
		nil,
	)

	// Execute
	err := ts.service.Enroll(ctx, req)

	// Assert: Should succeed (hard rules pass)
	assert.NoError(t, err)
	ts.mockRegisRepo.AssertExpectations(t)
}

// TestEnroll_PrerequisiteCheck_ParallelNotMet tests enrollment fails
// when parallel (corequisite) prerequisites are not met
func TestEnroll_PrerequisiteCheck_ParallelNotMet(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	req := &dto.RegisterClassReq{
		StudentId:        "2012345",
		ClassId:          501,
		CourseId:         501,
		PeriodId:         1,
		GroupClass:       "L01",
		RegistrationDate: time.Now(),
	}

	// Mock: No existing registrations (not registering for Lab101)
	ts.mockRegisRepo.On("GetRegistrationsByStudentIdAndPeriodId", mock.Anything, "2012345", int32(1)).Return(
		[]*entity.Registration{},
		nil,
	)

	// Mock: Student is not already registered for this class (pre-check)
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(501)).Return(
		false,
		nil,
	)

	// Mock: Student facts
	ts.mockAuthClient.On("GetStudentEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&authproto.GetStudentEnrollmentFactsResponse{
			Facts: &authproto.StudentEnrollmentFacts{
				StudentType: "REGULAR",
				MaxCredits:  24,
			},
		},
		nil,
	)

	// Mock: CS501 requires Lab101 (bit 8) as parallel/corequisite
	// Student neither passed nor registering for Lab101
	ts.mockCourseClient.On("GetEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&course.GetEnrollmentFactsResponse{
			ClassId:                 501,
			SubjectId:               "CS501",
			TheoryCapacity:          50,
			RequiredMask:            0,
			ParallelMask:            1 << 8, // Lab101 as corequisite
			PassedSubjectsMask:      0,      // Not passed
			RegisteringSubjectsMask: 0,      // Not registering either
			TotalCreditsEarned:      0,
		},
		nil,
	)

	// Execute
	err := ts.service.Enroll(ctx, req)

	// Assert: Should fail with parallel prerequisite error
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "PREREQUISITE")
	assert.Contains(t, err.Error(), "parallel")
}

// TestEnroll_PrerequisiteCheck_ParallelMetByRegistering tests enrollment succeeds
// when parallel prerequisites are met by concurrent registration
func TestEnroll_PrerequisiteCheck_ParallelMetByRegistering(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	req := &dto.RegisterClassReq{
		StudentId:        "2012345",
		ClassId:          501, // CS501 requires Lab101 as corequisite
		CourseId:         501,
		PeriodId:         1,
		GroupClass:       "L01",
		RegistrationDate: time.Now(),
	}

	// Mock: Student IS registering for class 801 (Lab101) in same period
	ts.mockRegisRepo.On("GetRegistrationsByStudentIdAndPeriodId", mock.Anything, "2012345", int32(1)).Return(
		[]*entity.Registration{
			{ClassID: 801}, // Lab101 class
		},
		nil,
	)

	// Mock: Student is not already registered for this class (pre-check)
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(501)).Return(
		false,
		nil,
	)

	// Mock: Student facts
	ts.mockAuthClient.On("GetStudentEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&authproto.GetStudentEnrollmentFactsResponse{
			Facts: &authproto.StudentEnrollmentFacts{
				StudentType: "REGULAR",
				MaxCredits:  24,
			},
		},
		nil,
	)

	// Mock: CS501 requires Lab101 (bit 8) as parallel
	// RegisteringSubjectsMask includes Lab101 because student registered for class 801
	ts.mockCourseClient.On("GetEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&course.GetEnrollmentFactsResponse{
			ClassId:                 501,
			SubjectId:               "CS501",
			TheoryCapacity:          50,
			RequiredMask:            0,
			ParallelMask:            1 << 8, // Lab101 as corequisite
			PassedSubjectsMask:      0,
			RegisteringSubjectsMask: 1 << 8, // Lab101 IS being registered!
			TotalCreditsEarned:      0,
		},
		nil,
	)

	// Mock: Period info for saga
	ts.mockCacheService.On("GetPeriodInfo", mock.Anything, int32(1)).Return(
		&entity.RegistrationPeriods{PeriodID: 1, SemesterID: 1},
		nil,
	)

	// Mock: Class fact for saga
	ts.mockCacheService.On("GetClassFact", mock.Anything, int32(501)).Return(
		&course.GetClassFactResponse{SubjectID: "CS501", TheoryCapacity: 50},
		nil,
	)

	// Mock: No schedule conflict (different days)
	ts.mockScheduleProvider.On("GetSchedulesByClassIDs", mock.Anything, mock.Anything).Return(
		[]*course.Schedule{
			{ClassID: 801, DayOfWeek: 2, PeriodStart: 1, PeriodEnd: 3}, // Monday
			{ClassID: 501, DayOfWeek: 3, PeriodStart: 1, PeriodEnd: 3}, // Tuesday
		},
		nil,
	)

	// Mock: ExecuteEnrollmentTx (replaces Saga operations)
	ts.mockRegisRepo.On("ExecuteEnrollmentTx", mock.Anything, mock.Anything).Return(
		&repository.EnrollmentTxResult{RegistrationID: 1},
		nil,
	)

	// Execute
	err := ts.service.Enroll(ctx, req)

	// Assert: Should succeed (parallel met by registering)
	assert.NoError(t, err)
}

// TestEnroll_ScheduleConflict_HasOverlap tests enrollment fails
// when there's a schedule conflict with existing registration
func TestEnroll_ScheduleConflict_HasOverlap(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	req := &dto.RegisterClassReq{
		StudentId:        "2012345",
		ClassId:          402,
		CourseId:         402,
		PeriodId:         1,
		GroupClass:       "L01",
		RegistrationDate: time.Now(),
	}

	// Mock: Student already registered for class 401 (potential conflict)
	ts.mockRegisRepo.On("GetRegistrationsByStudentIdAndPeriodId", mock.Anything, "2012345", int32(1)).Return(
		[]*entity.Registration{
			{ClassID: 401},
		},
		nil,
	)

	// Mock: Student is not already registered for this class (pre-check)
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(402)).Return(
		false,
		nil,
	)

	// Mock: Student facts
	ts.mockAuthClient.On("GetStudentEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&authproto.GetStudentEnrollmentFactsResponse{
			Facts: &authproto.StudentEnrollmentFacts{
				StudentType: "REGULAR",
				MaxCredits:  24,
			},
		},
		nil,
	)

	// Mock: No prerequisite requirements
	ts.mockCourseClient.On("GetEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&course.GetEnrollmentFactsResponse{
			ClassId:            402,
			SubjectId:          "CS402",
			TheoryCapacity:     50,
			RequiredMask:       0, // No prereqs
			ParallelMask:       0,
			PassedSubjectsMask: 0,
		},
		nil,
	)

	// Mock: Schedule CONFLICT - both classes on Monday periods 1-3
	ts.mockScheduleProvider.On("GetSchedulesByClassIDs", mock.Anything, mock.Anything).Return(
		[]*course.Schedule{
			{
				ClassID:       401,
				DayOfWeek:     2,
				PeriodStart:   1,
				PeriodEnd:     3,
				ScheduleWeeks: &course.ScheduleWeeks{WeeksMask: 0xFFFFFFFFFFFFFFFF},
			},
			{
				ClassID:       402,
				DayOfWeek:     2, // Same day!
				PeriodStart:   2, // Overlapping periods!
				PeriodEnd:     4,
				ScheduleWeeks: &course.ScheduleWeeks{WeeksMask: 0xFFFFFFFFFFFFFFFF},
			},
		},
		nil,
	)

	// Execute
	err := ts.service.Enroll(ctx, req)

	// Assert: Should fail with schedule conflict error
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "SCHEDULE_CONFLICT")
}

// TestEnroll_ScheduleConflict_NoOverlap tests enrollment succeeds
// when there's no schedule conflict
func TestEnroll_ScheduleConflict_NoOverlap(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	req := &dto.RegisterClassReq{
		StudentId:        "2012345",
		ClassId:          402,
		CourseId:         402,
		PeriodId:         1,
		GroupClass:       "L01",
		RegistrationDate: time.Now(),
	}

	// Mock: Student registered for class 401
	ts.mockRegisRepo.On("GetRegistrationsByStudentIdAndPeriodId", mock.Anything, "2012345", int32(1)).Return(
		[]*entity.Registration{{ClassID: 401}},
		nil,
	)

	// Mock: Student is not already registered for this class (pre-check)
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(402)).Return(
		false,
		nil,
	)

	// Mock: Student facts
	ts.mockAuthClient.On("GetStudentEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&authproto.GetStudentEnrollmentFactsResponse{
			Facts: &authproto.StudentEnrollmentFacts{StudentType: "REGULAR", MaxCredits: 24},
		},
		nil,
	)

	// Mock: No prereqs
	ts.mockCourseClient.On("GetEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&course.GetEnrollmentFactsResponse{
			ClassId: 402, SubjectId: "CS402", TheoryCapacity: 50,
		},
		nil,
	)

	// Mock: NO conflict - different days
	ts.mockScheduleProvider.On("GetSchedulesByClassIDs", mock.Anything, mock.Anything).Return(
		[]*course.Schedule{
			{ClassID: 401, DayOfWeek: 2, PeriodStart: 1, PeriodEnd: 3, ScheduleWeeks: &course.ScheduleWeeks{WeeksMask: 0xFFFFFFFFFFFFFFFF}},
			{ClassID: 402, DayOfWeek: 3, PeriodStart: 1, PeriodEnd: 3, ScheduleWeeks: &course.ScheduleWeeks{WeeksMask: 0xFFFFFFFFFFFFFFFF}}, // Tuesday!
		},
		nil,
	)

	// Mock: ExecuteEnrollmentTx
	ts.mockCacheService.On("GetPeriodInfo", mock.Anything, int32(1)).Return(&entity.RegistrationPeriods{PeriodID: 1, SemesterID: 1}, nil)
	ts.mockCacheService.On("GetClassFact", mock.Anything, int32(402)).Return(&course.GetClassFactResponse{SubjectID: "CS402", TheoryCapacity: 50}, nil)
	ts.mockRegisRepo.On("ExecuteEnrollmentTx", mock.Anything, mock.Anything).Return(
		&repository.EnrollmentTxResult{RegistrationID: 1},
		nil,
	)

	// Execute
	err := ts.service.Enroll(ctx, req)

	// Assert: Should succeed
	assert.NoError(t, err)
}

// TestEnroll_HardRules_PrerequisiteFailsFirst tests that prerequisite check
// runs before schedule check (fail fast)
func TestEnroll_HardRules_PrerequisiteFailsFirst(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	req := &dto.RegisterClassReq{
		StudentId:        "2012345",
		ClassId:          401,
		CourseId:         401,
		PeriodId:         1,
		GroupClass:       "L01",
		RegistrationDate: time.Now(),
	}

	// Mock: Existing registration (would cause schedule conflict)
	ts.mockRegisRepo.On("GetRegistrationsByStudentIdAndPeriodId", mock.Anything, "2012345", int32(1)).Return(
		[]*entity.Registration{{ClassID: 400}},
		nil,
	)

	// Mock: Student is not already registered for this class (pre-check)
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(401)).Return(
		false,
		nil,
	)

	// Mock: Student facts
	ts.mockAuthClient.On("GetStudentEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&authproto.GetStudentEnrollmentFactsResponse{
			Facts: &authproto.StudentEnrollmentFacts{StudentType: "REGULAR", MaxCredits: 24},
		},
		nil,
	)

	// Mock: Missing prerequisites
	ts.mockCourseClient.On("GetEnrollmentFacts", mock.Anything, mock.Anything).Return(
		&course.GetEnrollmentFactsResponse{
			ClassId:            401,
			SubjectId:          "CS401",
			TheoryCapacity:     50,
			RequiredMask:       1 << 5, // Requires CS201
			PassedSubjectsMask: 0,      // Not passed!
		},
		nil,
	)

	// Note: Schedule provider should NOT be called because prereq fails first!

	// Execute
	err := ts.service.Enroll(ctx, req)

	// Assert: Should fail with PREREQUISITE (not schedule)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "PREREQUISITE")
	assert.NotContains(t, err.Error(), "SCHEDULE_CONFLICT")

	// Verify schedule provider was NOT called
	ts.mockScheduleProvider.AssertNotCalled(t, "GetSchedulesByClassIDs", mock.Anything, mock.Anything)
}

// ============================================================================
// Unit Tests for Prerequisite Checker Integration (Pure Domain Logic)
// These tests should PASS as they test existing domain logic
// ============================================================================

func TestPrerequisiteChecker_Integration(t *testing.T) {
	tests := []struct {
		name            string
		completedMask   prerequisite.Bitmask64
		registeringMask prerequisite.Bitmask64
		prereqSpec      prerequisite.SubjectPrerequisiteSpec
		wantBlocked     bool
	}{
		{
			name:          "all required met",
			completedMask: maskFromIndices(5, 6), // CS201, CS301 completed
			prereqSpec: prerequisite.SubjectPrerequisiteSpec{
				Required: []prerequisite.SinglePrerequisite{
					{SubjectIndex: 5}, // CS201
				},
			},
			wantBlocked: false,
		},
		{
			name:          "required not met",
			completedMask: maskFromIndices(6), // Only CS301 completed
			prereqSpec: prerequisite.SubjectPrerequisiteSpec{
				Required: []prerequisite.SinglePrerequisite{
					{SubjectIndex: 5}, // CS201 required but not completed
				},
			},
			wantBlocked: true,
		},
		{
			name:            "parallel met by registering",
			completedMask:   prerequisite.Bitmask64(0),
			registeringMask: maskFromIndices(8, 9), // Lab101 and target
			prereqSpec: prerequisite.SubjectPrerequisiteSpec{
				Parallel: []prerequisite.SinglePrerequisite{
					{SubjectIndex: 8}, // Lab101 as corequisite
				},
			},
			wantBlocked: false,
		},
		{
			name:            "parallel not met",
			completedMask:   prerequisite.Bitmask64(0),
			registeringMask: maskFromIndices(9), // Only target, not Lab101
			prereqSpec: prerequisite.SubjectPrerequisiteSpec{
				Parallel: []prerequisite.SinglePrerequisite{
					{SubjectIndex: 8}, // Lab101 required but not registering
				},
			},
			wantBlocked: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.prereqSpec.PrecomputeMasks()

			result := prerequisite.CheckSubjectPrerequisites(
				"TARGET",
				"2024-1",
				tt.completedMask,
				tt.registeringMask,
				tt.prereqSpec,
			)

			assert.Equal(t, tt.wantBlocked, result.IsBlocked())
		})
	}
}

// ============================================================================
// Unit Tests for Schedule Conflict Policy Integration (Pure Domain Logic)
// These tests should PASS as they test existing domain logic
// ============================================================================

func TestScheduleConflictPolicy_Integration(t *testing.T) {
	tests := []struct {
		name            string
		existingBitsets []*schedule.ScheduleBitset
		candidateBitset *schedule.ScheduleBitset
		wantConflict    bool
	}{
		{
			name:            "no conflict - different days",
			existingBitsets: []*schedule.ScheduleBitset{mondayClass(100)},
			candidateBitset: tuesdayClass(200),
			wantConflict:    false,
		},
		{
			name:            "conflict - same day and period",
			existingBitsets: []*schedule.ScheduleBitset{mondayClass(100)},
			candidateBitset: mondayClass(200),
			wantConflict:    true,
		},
		{
			name:            "no conflict - different weeks",
			existingBitsets: []*schedule.ScheduleBitset{mondayWeek35(100)},
			candidateBitset: mondayWeek40(200),
			wantConflict:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := schedule.NewScheduleConflictPolicy().
				WithExistingSchedules(tt.existingBitsets).
				WithCandidateSchedules([]*schedule.ScheduleBitset{tt.candidateBitset})

			assert.Equal(t, tt.wantConflict, policy.HasConflict())
		})
	}
}

// ============================================================================
// Helper Functions
// ============================================================================

func maskFromIndices(indices ...uint8) prerequisite.Bitmask64 {
	var mask prerequisite.Bitmask64
	for _, idx := range indices {
		mask.Set(idx)
	}
	return mask
}

func mondayClass(classID int32) *schedule.ScheduleBitset {
	b := schedule.NewScheduleBitset(classID)
	b.SetPeriodRange(2, 1, 3) // Monday, periods 1-3
	b.SetWeeksMask(0xFFFFFFFFFFFFFFFF) // All weeks
	return b
}

func tuesdayClass(classID int32) *schedule.ScheduleBitset {
	b := schedule.NewScheduleBitset(classID)
	b.SetPeriodRange(3, 1, 3) // Tuesday, periods 1-3
	b.SetWeeksMask(0xFFFFFFFFFFFFFFFF)
	return b
}

func mondayWeek35(classID int32) *schedule.ScheduleBitset {
	b := schedule.NewScheduleBitset(classID)
	b.SetPeriodRange(2, 1, 3)
	b.SetWeek(35)
	return b
}

func mondayWeek40(classID int32) *schedule.ScheduleBitset {
	b := schedule.NewScheduleBitset(classID)
	b.SetPeriodRange(2, 1, 3)
	b.SetWeek(40)
	return b
}
