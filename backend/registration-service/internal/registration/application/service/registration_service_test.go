package service

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	domainerrors "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/errors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/prerequisite"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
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

func (m *MockRegistrationRepository) ExecuteWithdrawTx(ctx context.Context, input *repository.WithdrawTxInput) error {
	args := m.Called(ctx, input)
	return args.Error(0)
}

func (m *MockRegistrationRepository) ExecuteChangeClassTx(ctx context.Context, input *repository.ChangeClassTxInput) error {
	args := m.Called(ctx, input)
	return args.Error(0)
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

// newTestRegistrationService creates a test service WITH conflict service enabled
func newTestRegistrationService(t *testing.T) *testRegistrationService {
	return newTestRegistrationServiceWithOptions(t, true)
}

// newTestRegistrationServiceWithoutConflict creates a test service WITHOUT conflict service
// Use this for tests that don't need schedule conflict checking
func newTestRegistrationServiceWithoutConflict(t *testing.T) *testRegistrationService {
	return newTestRegistrationServiceWithOptions(t, false)
}

func newTestRegistrationServiceWithOptions(t *testing.T, enableConflictService bool) *testRegistrationService {
	logger := zap.NewNop()
	config := setting.Config{}

	mockRegisRepo := new(MockRegistrationRepository)
	mockCacheService := new(MockCacheService)
	mockAuthClient := new(MockAuthClient)
	mockCourseClient := new(MockCourseClient)
	mockScheduleProvider := new(MockScheduleProvider)

	var conflictService *schedule.ConflictService
	if enableConflictService {
		// Create conflict service with mock provider
		cacheConfig := schedule.DefaultCacheConfig()
		cacheConfig.EnableL2 = false
		scheduleCache := schedule.NewScheduleCache(cacheConfig, nil)
		conflictService = schedule.NewConflictService(mockScheduleProvider, scheduleCache)
	}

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

// ============================================================================
// CHANGE CLASS TESTS - Tests for ChangeClass functionality
// Following testing-patterns skill: Factory pattern, Behavior-driven testing
// ============================================================================

// getMockRegistration creates a mock registration with sensible defaults
// Following testing-patterns: Factory Pattern for test data
func getMockRegistration(overrides ...func(*entity.Registration)) *entity.Registration {
	reg := &entity.Registration{
		RegistrationID:     1,
		ClassID:            100,
		StudentID:          "2012345",
		PeriodID:           1,
		CourseID:           100,
		GroupClass:         "L01",
		RegistrationDate:   time.Now(),
		RegistrationStatus: valueobject.StatusApproved, // "success"
		SemesterID:         1,
		SubjectCredits:     3,
		SubjectID:          "CS101",
		Version:            1,
	}
	for _, override := range overrides {
		override(reg)
	}
	return reg
}

// getMockClassFactResponse creates a mock class fact response with sensible defaults
func getMockClassFactResponse(overrides ...func(*course.GetClassFactResponse)) *course.GetClassFactResponse {
	resp := &course.GetClassFactResponse{
		ClassID:          200,
		SubjectID:        "CS101",
		TheoryCapacity:   50,
		PracticeCapacity: 30,
		SubjectCredits:   3,
	}
	for _, override := range overrides {
		override(resp)
	}
	return resp
}

// TestChangeClass_Idempotency tests that changing to the same class is a no-op
// Following clean-code: Guard clauses, idempotency
func TestChangeClass_Idempotency(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	// Same class ID = no-op, should return nil immediately
	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 100})

	// Assert: Should succeed without calling any repository methods
	assert.NoError(t, err)
	ts.mockRegisRepo.AssertNotCalled(t, "GetRegistrationByClassIdAndStudentId")
	ts.mockCourseClient.AssertNotCalled(t, "GetClassFact")
}

// TestChangeClass_ValidationError tests input validation
func TestChangeClass_ValidationError(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	tests := []struct {
		name      string
		classID   int32
		studentID string
		changeReq *dto.ChangeClassReq
		wantErr   string
	}{
		{
			name:      "missing class_id",
			classID:   0,
			studentID: "2012345",
			changeReq: &dto.ChangeClassReq{NewClassID: 200},
			wantErr:   "VALIDATION_FAILED", // Error code from NewValidationError
		},
		{
			name:      "missing student_id",
			classID:   100,
			studentID: "",
			changeReq: &dto.ChangeClassReq{NewClassID: 200},
			wantErr:   "VALIDATION_FAILED",
		},
		{
			name:      "missing payload",
			classID:   100,
			studentID: "2012345",
			changeReq: nil,
			wantErr:   "VALIDATION_FAILED",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ts.service.ChangeClass(ctx, tt.classID, tt.studentID, tt.changeReq)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

// TestChangeClass_RegistrationNotFound tests behavior when registration doesn't exist
func TestChangeClass_RegistrationNotFound(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	// Mock: Registration not found
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		nil,
		nil,
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
	ts.mockRegisRepo.AssertExpectations(t)
}

// TestChangeClass_RegistrationNotApproved tests behavior when registration status is not approved
func TestChangeClass_RegistrationNotApproved(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	// Mock: Registration exists but status is "pending"
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		getMockRegistration(func(r *entity.Registration) {
			r.RegistrationStatus = valueobject.StatusPending
		}),
		nil,
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "approved")
	ts.mockRegisRepo.AssertExpectations(t)
}

// TestChangeClass_SubjectMismatch tests behavior when new class has different subject
func TestChangeClass_SubjectMismatch(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	// Mock: Current registration with subject CS101
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		getMockRegistration(func(r *entity.Registration) {
			r.SubjectID = "CS101"
		}),
		nil,
	)

	// Mock: New class has different subject CS102
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(func(r *course.GetClassFactResponse) {
			r.SubjectID = "CS102" // Different subject!
		}),
		nil,
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "SUBJECT_MISMATCH")
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_AlreadyRegisteredNewClass tests behavior when student is already registered for new class
func TestChangeClass_AlreadyRegisteredNewClass(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	// Mock: Current registration
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		getMockRegistration(),
		nil,
	)

	// Mock: New class facts (same subject)
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(),
		nil,
	)

	// Mock: Already registered for new class
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(200)).Return(
		true, // Already registered!
		nil,
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already registered")
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_NewClassFull tests behavior when new class is full
func TestChangeClass_NewClassFull(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	// Mock: Current registration
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		getMockRegistration(),
		nil,
	)

	// Mock: New class is full (capacity = 50, enrollment = 50)
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(func(r *course.GetClassFactResponse) {
			r.TheoryCapacity = 50 // Total capacity
		}),
		nil,
	)

	// Mock: Not already registered (this check happens before capacity check)
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(200)).Return(
		false,
		nil,
	)

	// Mock: Class is full (50 enrolled = capacity)
	ts.mockRegisRepo.On("GetRegistrationCount", mock.Anything, int32(200)).Return(
		int32(50), // Full!
		nil,
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "CAPACITY_FULL")
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_ScheduleConflict tests behavior when new class has schedule conflict
func TestChangeClass_ScheduleConflict(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	// Mock: Current registration with period 1
	currentReg := getMockRegistration(func(r *entity.Registration) {
		r.ClassID = 100
		r.PeriodID = 1
	})
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		currentReg,
		nil,
	)

	// Mock: New class facts
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(),
		nil,
	)

	// Mock: Not already registered
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(200)).Return(
		false,
		nil,
	)

	// Mock: Enrollment count for capacity check (has capacity)
	ts.mockRegisRepo.On("GetRegistrationCount", mock.Anything, int32(200)).Return(
		int32(10), // 10 enrolled, capacity 50
		nil,
	)

	// Mock: Existing registrations in period (including old class 100 and another class 300)
	ts.mockRegisRepo.On("GetRegistrationsByStudentIdAndPeriodId", mock.Anything, "2012345", int32(1)).Return(
		[]*entity.Registration{
			getMockRegistration(func(r *entity.Registration) { r.ClassID = 100 }), // Old class (will be excluded)
			getMockRegistration(func(r *entity.Registration) { r.ClassID = 300 }), // Another class
		},
		nil,
	)

	// Mock: Schedule provider returns conflicting schedules
	// Class 300: Monday periods 1-3
	// Class 200 (new): Monday periods 2-4 (CONFLICT!)
	ts.mockScheduleProvider.On("GetSchedulesByClassIDs", mock.Anything, mock.MatchedBy(func(ids []int32) bool {
		// Should include new class (200) and existing class (300), but NOT old class (100)
		return len(ids) == 2 && contains(ids, int32(200)) && contains(ids, int32(300))
	})).Return(
		[]*course.Schedule{
			{ClassID: 300, DayOfWeek: 2, PeriodStart: 1, PeriodEnd: 3, ScheduleWeeks: &course.ScheduleWeeks{WeeksMask: 0xFFFFFFFFFFFFFFFF}}, // Monday 1-3, all weeks
			{ClassID: 200, DayOfWeek: 2, PeriodStart: 2, PeriodEnd: 4, ScheduleWeeks: &course.ScheduleWeeks{WeeksMask: 0xFFFFFFFFFFFFFFFF}}, // Monday 2-4, all weeks (CONFLICT!)
		},
		nil,
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "SCHEDULE_CONFLICT")
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_Success tests successful class change (without conflict service to simplify)
func TestChangeClass_Success(t *testing.T) {
	// Use service WITHOUT conflict service to simplify test
	ts := newTestRegistrationServiceWithoutConflict(t)
	ctx := context.Background()

	// Mock: Current registration
	currentReg := getMockRegistration(func(r *entity.Registration) {
		r.RegistrationID = 1
		r.ClassID = 100
		r.PeriodID = 1
		r.SubjectID = "CS101"
		r.Version = 1
	})
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		currentReg,
		nil,
	)

	// Mock: New class facts (same subject, has capacity)
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(func(r *course.GetClassFactResponse) {
			r.ClassID = 200
			r.SubjectID = "CS101" // Same subject
			r.TheoryCapacity = 50
		}),
		nil,
	)

	// Mock: Not already registered
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(200)).Return(
		false,
		nil,
	)

	// Mock: Enrollment count for capacity check
	ts.mockRegisRepo.On("GetRegistrationCount", mock.Anything, int32(200)).Return(
		int32(10), // 10 enrolled, capacity 50
		nil,
	)

	// Note: No need to mock GetRegistrationsByStudentIdAndPeriodId because conflict service is disabled

	// Mock: ExecuteChangeClassTx succeeds
	ts.mockRegisRepo.On("ExecuteChangeClassTx", mock.Anything, mock.MatchedBy(func(input *repository.ChangeClassTxInput) bool {
		return input.RegistrationID == 1 &&
			input.OldClassID == 100 &&
			input.NewClassID == 200 &&
			input.StudentID == "2012345" &&
			input.OldVersion == 1 &&
			input.TheoryCapacity == 50
	})).Return(nil)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	// Assert: Success
	assert.NoError(t, err)
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_Success_WithOtherRegistrations tests successful class change
// when student has other registrations in the period (no schedule conflict)
func TestChangeClass_Success_WithOtherRegistrations(t *testing.T) {
	ts := newTestRegistrationService(t)
	ctx := context.Background()

	// Mock: Current registration
	currentReg := getMockRegistration(func(r *entity.Registration) {
		r.RegistrationID = 1
		r.ClassID = 100
		r.PeriodID = 1
		r.SubjectID = "CS101"
		r.Version = 1
	})
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		currentReg,
		nil,
	)

	// Mock: New class facts
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(func(r *course.GetClassFactResponse) {
			r.ClassID = 200
			r.SubjectID = "CS101"
			r.TheoryCapacity = 50
		}),
		nil,
	)

	// Mock: Not already registered
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(200)).Return(
		false,
		nil,
	)

	// Mock: Enrollment count for capacity check
	ts.mockRegisRepo.On("GetRegistrationCount", mock.Anything, int32(200)).Return(
		int32(10), // 10 enrolled, capacity 50
		nil,
	)

	// Mock: Existing registrations (old class + another class 300)
	ts.mockRegisRepo.On("GetRegistrationsByStudentIdAndPeriodId", mock.Anything, "2012345", int32(1)).Return(
		[]*entity.Registration{
			currentReg,
			getMockRegistration(func(r *entity.Registration) { r.ClassID = 300 }),
		},
		nil,
	)

	// Mock: Schedule provider - no conflicts (different days)
	// Must include ScheduleWeeks for proper bitset conversion
	ts.mockScheduleProvider.On("GetSchedulesByClassIDs", mock.Anything, mock.Anything).Return(
		[]*course.Schedule{
			{ClassID: 300, DayOfWeek: 2, PeriodStart: 1, PeriodEnd: 3, ScheduleWeeks: &course.ScheduleWeeks{WeeksMask: 0xFFFFFFFFFFFFFFFF}}, // Monday, all weeks
			{ClassID: 200, DayOfWeek: 3, PeriodStart: 1, PeriodEnd: 3, ScheduleWeeks: &course.ScheduleWeeks{WeeksMask: 0xFFFFFFFFFFFFFFFF}}, // Tuesday, all weeks (no conflict)
		},
		nil,
	)

	// Mock: Transaction succeeds
	ts.mockRegisRepo.On("ExecuteChangeClassTx", mock.Anything, mock.Anything).Return(nil)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	assert.NoError(t, err)
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
	ts.mockScheduleProvider.AssertExpectations(t)
}

// contains is a helper function to check if a slice contains an element
func contains(slice []int32, item int32) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

// ============================================================================
// ADDITIONAL EDGE CASE TESTS
// Following code-review-checklist: Edge cases, error handling
// ============================================================================

// TestChangeClass_OptimisticLockingConflict tests version mismatch scenario
func TestChangeClass_OptimisticLockingConflict(t *testing.T) {
	ts := newTestRegistrationServiceWithoutConflict(t)
	ctx := context.Background()

	// Mock: Current registration
	currentReg := getMockRegistration(func(r *entity.Registration) {
		r.RegistrationID = 1
		r.ClassID = 100
		r.PeriodID = 1
		r.SubjectID = "CS101"
		r.Version = 1
	})
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		currentReg,
		nil,
	)

	// Mock: New class facts
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(func(r *course.GetClassFactResponse) {
			r.ClassID = 200
			r.SubjectID = "CS101"
			r.TheoryCapacity = 50
		}),
		nil,
	)

	// Mock: Not already registered
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(200)).Return(
		false,
		nil,
	)

	// Mock: Enrollment count for capacity check
	ts.mockRegisRepo.On("GetRegistrationCount", mock.Anything, int32(200)).Return(
		int32(10), // 10 enrolled, capacity 50
		nil,
	)

	// Mock: Transaction fails due to optimistic locking (concurrent modification)
	ts.mockRegisRepo.On("ExecuteChangeClassTx", mock.Anything, mock.Anything).Return(
		domainerrors.ErrOptimisticLock,
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "CONCURRENT_MODIFICATION")
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_CourseServiceTimeout tests graceful handling of gRPC timeout
func TestChangeClass_CourseServiceTimeout(t *testing.T) {
	ts := newTestRegistrationServiceWithoutConflict(t)
	ctx := context.Background()

	// Mock: Current registration
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		getMockRegistration(),
		nil,
	)

	// Mock: Course service timeout
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		nil,
		context.DeadlineExceeded,
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	assert.Error(t, err)
	// Should be internal server error since gRPC call failed
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_NewClassID_Zero tests validation error for zero new class ID
// Note: Current implementation doesn't explicitly validate NewClassID > 0
// It will proceed and fail at gRPC call. This test documents the current behavior.
func TestChangeClass_NewClassID_Zero(t *testing.T) {
	ts := newTestRegistrationServiceWithoutConflict(t)
	ctx := context.Background()

	// Mock: Current registration
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		getMockRegistration(),
		nil,
	)

	// Mock: GetClassFact for class 0 returns error (class doesn't exist)
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 0
	})).Return(
		nil,
		fmt.Errorf("class not found"),
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 0})

	// Should error because class 0 doesn't exist
	assert.Error(t, err)
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_CapacityAlmostFull tests boundary case when capacity is almost full
func TestChangeClass_CapacityAlmostFull(t *testing.T) {
	ts := newTestRegistrationServiceWithoutConflict(t)
	ctx := context.Background()

	// Mock: Current registration
	currentReg := getMockRegistration(func(r *entity.Registration) {
		r.RegistrationID = 1
		r.ClassID = 100
		r.PeriodID = 1
		r.SubjectID = "CS101"
		r.Version = 1
	})
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		currentReg,
		nil,
	)

	// Mock: New class has capacity = 50
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(func(r *course.GetClassFactResponse) {
			r.ClassID = 200
			r.SubjectID = "CS101"
			r.TheoryCapacity = 50 // Total capacity
		}),
		nil,
	)

	// Mock: Not already registered
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(200)).Return(
		false,
		nil,
	)

	// Mock: Class has 49 enrolled (1 slot left)
	ts.mockRegisRepo.On("GetRegistrationCount", mock.Anything, int32(200)).Return(
		int32(49), // 49 enrolled, capacity 50 = 1 slot left
		nil,
	)

	// Mock: Transaction succeeds
	ts.mockRegisRepo.On("ExecuteChangeClassTx", mock.Anything, mock.Anything).Return(nil)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	// Should succeed because there's still 1 slot
	assert.NoError(t, err)
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_CapacityExactlyFull tests that exactly full capacity is rejected
func TestChangeClass_CapacityExactlyFull(t *testing.T) {
	ts := newTestRegistrationServiceWithoutConflict(t)
	ctx := context.Background()

	// Mock: Current registration
	currentReg := getMockRegistration(func(r *entity.Registration) {
		r.RegistrationID = 1
		r.ClassID = 100
		r.PeriodID = 1
		r.SubjectID = "CS101"
		r.Version = 1
	})
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		currentReg,
		nil,
	)

	// Mock: New class has capacity = 50
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(func(r *course.GetClassFactResponse) {
			r.ClassID = 200
			r.SubjectID = "CS101"
			r.TheoryCapacity = 50 // Total capacity
		}),
		nil,
	)

	// Mock: Not already registered
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(200)).Return(
		false,
		nil,
	)

	// Mock: Class has exactly 50 enrolled (full!)
	ts.mockRegisRepo.On("GetRegistrationCount", mock.Anything, int32(200)).Return(
		int32(50), // 50 enrolled, capacity 50 = FULL
		nil,
	)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	// Should fail because class is full
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "CAPACITY_FULL")
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}

// TestChangeClass_GetEnrollmentCountFails_GracefulDegradation tests that
// we continue with transaction-level check if preliminary count fails
func TestChangeClass_GetEnrollmentCountFails_GracefulDegradation(t *testing.T) {
	ts := newTestRegistrationServiceWithoutConflict(t)
	ctx := context.Background()

	// Mock: Current registration
	currentReg := getMockRegistration(func(r *entity.Registration) {
		r.RegistrationID = 1
		r.ClassID = 100
		r.PeriodID = 1
		r.SubjectID = "CS101"
		r.Version = 1
	})
	ts.mockRegisRepo.On("GetRegistrationByClassIdAndStudentId", mock.Anything, int32(100), "2012345").Return(
		currentReg,
		nil,
	)

	// Mock: New class facts
	ts.mockCourseClient.On("GetClassFact", mock.Anything, mock.MatchedBy(func(req *course.GetClassFactRequest) bool {
		return req.ClassID == 200
	})).Return(
		getMockClassFactResponse(func(r *course.GetClassFactResponse) {
			r.ClassID = 200
			r.SubjectID = "CS101"
			r.TheoryCapacity = 50
		}),
		nil,
	)

	// Mock: Not already registered
	ts.mockRegisRepo.On("CheckUserRegisteredClass", mock.Anything, "2012345", int32(200)).Return(
		false,
		nil,
	)

	// Mock: GetRegistrationCount fails (DB error)
	ts.mockRegisRepo.On("GetRegistrationCount", mock.Anything, int32(200)).Return(
		int32(0),
		fmt.Errorf("database connection error"),
	)

	// Mock: But transaction succeeds (atomic check passes)
	ts.mockRegisRepo.On("ExecuteChangeClassTx", mock.Anything, mock.Anything).Return(nil)

	err := ts.service.ChangeClass(ctx, 100, "2012345", &dto.ChangeClassReq{NewClassID: 200})

	// Should succeed because of graceful degradation
	assert.NoError(t, err)
	ts.mockRegisRepo.AssertExpectations(t)
	ts.mockCourseClient.AssertExpectations(t)
}