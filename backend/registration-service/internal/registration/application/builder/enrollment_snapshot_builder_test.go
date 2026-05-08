package builder

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"go.uber.org/zap"
)

func TestEnrollmentSnapshotBuilder_HappyPath(t *testing.T) {
	cacheSvc := new(mockCacheService)
	authCli := new(mockAuthClient)
	courseCli := new(mockCourseClient)
	logger := zap.NewNop()

	builder := NewEnrollmentSnapshotBuilder(cacheSvc, authCli, courseCli, logger)

	req := &dto.RegisterClassReq{
		StudentId:        "SV001",
		ClassId:          101,
		PeriodId:         10,
		RegistrationDate: time.Now(),
	}

	ctx := context.Background()

	// 1. Phase 1a: Existing Registrations
	existingRegs := []*entity.Registration{
		{ClassID: 201, SubjectID: "SJ1", SubjectCredits: 3},
		{ClassID: 202, SubjectID: "SJ2", SubjectCredits: 2},
	}
	cacheSvc.On("GetStudentRegistrations", ctx, req.StudentId, req.PeriodId).Return(existingRegs, nil)

	// 2. Phase 1b: Auth Facts (Cache hit)
	studentFacts := &entity.CacheableStudentEnrollmentFacts{
		StudentID:             "SV001",
		StudentType:           "CQ",
		MaxCredits:            20,
		AcademicYear:          3,
		HasEnglishCertificate: true,
	}
	cacheSvc.On("GetStudentEnrollmentFacts", ctx, req.StudentId).Return(studentFacts, nil)

	// 3. Phase 1b: Course Facts
	classFact := &course.GetClassFactResponse{
		ClassID:          101,
		SubjectID:        "SJ3",
		SubjectCredits:   4,
		SubjectLevel:     2,
		TheoryCapacity:   40,
		PracticeCapacity: 40,
	}
	cacheSvc.On("GetClassFact", ctx, req.ClassId).Return(classFact, nil)

	subjFactSJ3 := &entity.CacheableSubjectPrereqMask{
		SubjectID:    "SJ3",
		BitmaskIndex: 10,
		RequiredMask: []uint64{0x1},
		ParallelMask: []uint64{0x2},
	}
	cacheSvc.On("GetSubjectRuleFact", ctx, "SJ3").Return(subjFactSJ3, nil)

	passedMask := &entity.CacheableStudentPassedMask{
		StudentID:          "SV001",
		PassedSubjectsMask: []uint64{0x5}, // bit 0 and 2
		TotalCreditsEarned: 100,
	}
	cacheSvc.On("GetStudentPassedMask", ctx, req.StudentId).Return(passedMask, nil)

	// O(1) Redis read loop for existing subjects
	cacheSvc.On("GetSubjectRuleFact", ctx, "SJ1").Return(&entity.CacheableSubjectPrereqMask{BitmaskIndex: 1}, nil)
	cacheSvc.On("GetSubjectRuleFact", ctx, "SJ2").Return(&entity.CacheableSubjectPrereqMask{BitmaskIndex: 2}, nil)

	snapshot, err := builder.Build(ctx, req)
	assert.NoError(t, err)
	assert.NotNil(t, snapshot)

	// Assertions based on mapping
	assert.Equal(t, "SV001", snapshot.StudentID)
	assert.Equal(t, "CQ", snapshot.StudentType)
	assert.Equal(t, 20, snapshot.MaxAllowedCredits)
	assert.Equal(t, 3, snapshot.AcademicYear)
	assert.Equal(t, true, snapshot.HasEnglishCertificate)
	assert.Equal(t, 5, snapshot.EnrolledCredit) // 3 + 2
	assert.Equal(t, 100, snapshot.TotalCredits)

	assert.Equal(t, "SJ3", snapshot.CourseID)
	assert.Equal(t, int32(101), snapshot.ClassID)
	assert.Equal(t, 4, snapshot.SubjectCredits)
	assert.Equal(t, []uint64{0x1}, snapshot.RequiresMask)

	// Bit 1 (1<<1 = 2) and Bit 2 (1<<2 = 4) => registering Mask [6]
	assert.Equal(t, []uint64{0x6}, snapshot.RegisteringSubjectsMask)

	cacheSvc.AssertExpectations(t)
	authCli.AssertExpectations(t) // Should have no calls to gRPC
}

func TestEnrollmentSnapshotBuilder_AuthFallbackToGRPC(t *testing.T) {
	cacheSvc := new(mockCacheService)
	authCli := new(mockAuthClient)
	courseCli := new(mockCourseClient)
	logger := zap.NewNop()

	builder := NewEnrollmentSnapshotBuilder(cacheSvc, authCli, courseCli, logger)

	req := &dto.RegisterClassReq{
		StudentId: "SV002",
		ClassId:   102,
		PeriodId:  10,
	}
	ctx := context.Background()

	cacheSvc.On("GetStudentRegistrations", ctx, req.StudentId, req.PeriodId).Return([]*entity.Registration{}, nil)

	// 1. Auth Cache Miss -> Return nil, error nil or something missing
	cacheSvc.On("GetStudentEnrollmentFacts", ctx, req.StudentId).Return((*entity.CacheableStudentEnrollmentFacts)(nil), errors.New("redis key not found"))

	// 2. Auth gRPC Fallback
	grpcResp := &auth.GetStudentEnrollmentFactsResponse{
		Facts: &auth.StudentEnrollmentFacts{
			StudentType:  "VLVH",
			MaxCredits:   15,
			AcademicYear: 4,
		},
	}
	authCli.On("GetStudentEnrollmentFacts", ctx, mock.Anything).Return(grpcResp, nil)

	// Keep rest of course facts simple
	cacheSvc.On("GetClassFact", ctx, req.ClassId).Return(&course.GetClassFactResponse{ClassID: 102}, nil)
	cacheSvc.On("GetSubjectRuleFact", ctx, mock.Anything).Return((*entity.CacheableSubjectPrereqMask)(nil), nil)
	cacheSvc.On("GetStudentPassedMask", ctx, req.StudentId).Return((*entity.CacheableStudentPassedMask)(nil), nil)

	snapshot, err := builder.Build(ctx, req)
	assert.NoError(t, err)
	assert.Equal(t, "VLVH", snapshot.StudentType)
	assert.Equal(t, 15, snapshot.MaxAllowedCredits)

	authCli.AssertExpectations(t)
}

func TestEnrollmentSnapshotBuilder_ClassFactError(t *testing.T) {
	cacheSvc := new(mockCacheService)
	authCli := new(mockAuthClient)
	courseCli := new(mockCourseClient)
	logger := zap.NewNop()

	builder := NewEnrollmentSnapshotBuilder(cacheSvc, authCli, courseCli, logger)

	req := &dto.RegisterClassReq{
		StudentId: "SV003",
		ClassId:   999, // err class
		PeriodId:  10,
	}
	ctx := context.Background()

	cacheSvc.On("GetStudentRegistrations", ctx, req.StudentId, req.PeriodId).Return([]*entity.Registration{}, nil)
	cacheSvc.On("GetStudentEnrollmentFacts", ctx, req.StudentId).Return(&entity.CacheableStudentEnrollmentFacts{}, nil)

	// Class Fact hits redis error
	cacheSvc.On("GetClassFact", ctx, req.ClassId).Return((*course.GetClassFactResponse)(nil), errors.New("redis timeout"))

	// Other goroutines might still trigger
	cacheSvc.On("GetStudentPassedMask", ctx, req.StudentId).Return((*entity.CacheableStudentPassedMask)(nil), nil).Maybe()

	snapshot, err := builder.Build(ctx, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "get class fact directly")
	assert.Nil(t, snapshot)
}
