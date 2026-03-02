package builder

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/enrollment"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

type EnrollmentSnapshotBuilder struct {
    cacheService service.CacheService
    authClient   auth.AuthServiceClient
    courseClient course.CourseServiceClient
    logger       *zap.Logger
}

func (b *EnrollmentSnapshotBuilder) Build(ctx context.Context, req *dto.RegisterClassReq) (*enrollment.EnrollmentSnapshot, error) {
	b.logger.Debug("=== SNAPSHOT BUILD START ===",
		zap.String("student_id", req.StudentId),
		zap.Int32("class_id", req.ClassId),
		zap.Int32("period_id", req.PeriodId),
	)
	
	if req.RegistrationDate.IsZero() {
		req.RegistrationDate = time.Now()
	}

	var (
		enrollmentFacts  *course.GetEnrollmentFactsResponse
		studentFacts     *auth.GetStudentEnrollmentFactsResponse
		existingClassIDs []int32
	)

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1a: Fetch existing registrations FIRST (local DB, fast)
	// This is needed as input for GetEnrollmentFacts
	// ════════════════════════════════════════════════════════════════════════
	// b.logger.Debug("Phase 1a: Fetching existing registrations from DB")
	existingRegs, err := b.cacheService.GetStudentRegistrations(ctx, req.StudentId, req.PeriodId)
	if err != nil {
		b.logger.Error("Phase 1a FAILED: FindByStudentIDAndPeriodID failed",
			zap.String("student_id", req.StudentId),
			zap.Int32("period_id", req.PeriodId),
			zap.Error(err),
		)
		return nil, fmt.Errorf("get existing registrations: %w", err)
	}
	// b.logger.Debug("Phase 1a SUCCESS: Fetched existing registrations",
	// 	zap.Int("count", len(existingRegs)),
	// 	zap.Any("existing_class_ids", existingClassIDs),
	// )
	
	existingClassIDs = make([]int32, 0, len(existingRegs))
	for _, reg := range existingRegs {
		existingClassIDs = append(existingClassIDs, reg.ClassID)
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1b: Parallel fetch external services (now we have existingClassIDs)
	// ════════════════════════════════════════════════════════════════════════
	// b.logger.Debug("Phase 1b: Starting parallel fetch from Auth & Course services")
	// Use plain errgroup (no WithContext) to avoid context cancellation cascade:
	// if one goroutine fails, the others can still finish their work.
	var g errgroup.Group

	// Fetch student facts from Auth Service (gRPC)
	g.Go(func() error {
		// b.logger.Debug("Phase 1b-Auth: Fetching from Auth Service",
		// 	zap.String("student_id", req.StudentId),
		// )
		resp, fetchErr := b.authClient.GetStudentEnrollmentFacts(ctx, &auth.GetStudentEnrollmentFactsRequest{
			StudentId: req.StudentId,
		})
		if fetchErr != nil {
			b.logger.Error("Phase 1b-Auth FAILED",
				zap.String("student_id", req.StudentId),
				zap.Error(fetchErr),
			)
			return response.NewInternalServerError(fmt.Errorf("failed to get student enrollment facts: %w", fetchErr))
		}
		// b.logger.Debug("Phase 1b-Auth SUCCESS",
		// 	zap.String("student_type", resp.Facts.StudentType),
		// 	zap.Int32("max_credits", resp.Facts.MaxCredits),
		// )
		studentFacts = resp
		return nil
	})

	// Combines: ClassFact + StudentPassedMask + SubjectPrereqMask + RegisteringSubjectsMask
	g.Go(func() error {
		// b.logger.Debug("Phase 1b-Course: Fetching from Course Service",
		// 	zap.String("student_id", req.StudentId),
		// 	zap.Int32("class_id", req.ClassId),
		// 	zap.Int("existing_class_count", len(existingClassIDs)),
		// )
		resp, fetchErr := b.courseClient.GetEnrollmentFacts(ctx, &course.GetEnrollmentFactsRequest{
			StudentId:        req.StudentId,
			ClassId:          req.ClassId,
			ExistingClassIds: existingClassIDs, // Pass existing registrations for RegisteringSubjectsMask
		})
		if fetchErr != nil {
			b.logger.Error("Phase 1b-Course FAILED",
				zap.String("student_id", req.StudentId),
				zap.Int32("class_id", req.ClassId),
				zap.Error(fetchErr),
			)
			return fmt.Errorf("get enrollment facts: %w", fetchErr)
		}
		// b.logger.Debug("Phase 1b-Course SUCCESS",
		// 	zap.String("subject_id", resp.SubjectId),
		// 	zap.Int32("subject_credits", resp.SubjectCredits),
		// 	zap.Uint64("required_mask", resp.RequiredMask),
		// 	zap.Uint64("parallel_mask", resp.ParallelMask),
		// )
		enrollmentFacts = resp
		return nil
	})

	if err := g.Wait(); err != nil {
		b.logger.Error("Phase 1b FAILED: Parallel fetch failed", zap.Error(err))
		return nil, err
	}
	b.logger.Debug("Phase 1b SUCCESS: All parallel fetches completed")

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 2: Build snapshot (CPU only, no I/O)
	// ════════════════════════════════════════════════════════════════════════
	b.logger.Debug("Phase 2: Building snapshot from fetched data")
	
	// Pre-compute prerequisite check results for JDM
	// meetsRequired := enrollmentFacts.RequiredMask == 0 || 
	// 	(enrollmentFacts.PassedSubjectsMask&enrollmentFacts.RequiredMask) == enrollmentFacts.RequiredMask
	
	// meetsParallel := enrollmentFacts.ParallelMask == 0 ||
	// 	((enrollmentFacts.PassedSubjectsMask|enrollmentFacts.RegisteringSubjectsMask)&enrollmentFacts.ParallelMask) == enrollmentFacts.ParallelMask

	// Calculate enrolled credits from existing registrations
	enrolledCredits := 0
	for _, reg := range existingRegs {
		// Use SubjectCredits from each registration if available
		enrolledCredits += int(reg.SubjectCredits)
	}

	// b.logger.Debug("Phase 2: Computed prerequisites",
	// 	zap.Bool("meets_required", meetsRequired),
	// 	zap.Bool("meets_parallel", meetsParallel),
	// 	zap.Int("enrolled_credits", enrolledCredits),
	// )

	// Build the immutable snapshot
	snapshot := &enrollment.EnrollmentSnapshot{
		// Student facts
		StudentID:         req.StudentId,
		StudentType:       studentFacts.Facts.StudentType,
		AcademicStatus:    "GOOD", // Default, can be fetched from auth service if needed
		TotalCredits:      int(enrollmentFacts.TotalCreditsEarned),
		EnrolledCredit:    enrolledCredits,
		MaxAllowedCredits: int(studentFacts.Facts.MaxCredits),
		AcademicYear:      int(studentFacts.Facts.AcademicYear),

		// Course & Class facts
		CourseID:       enrollmentFacts.SubjectId,
		ClassID:        req.ClassId,
		SubjectCredits: int(enrollmentFacts.SubjectCredits),
		CapacityLeft:   int(enrollmentFacts.TheoryCapacity),
		SubjectLevel:   int(enrollmentFacts.SubjectLevel),
		TheoryCapacity: int(enrollmentFacts.TheoryCapacity),

		// Pre-computed bitmasks for O(1) prerequisite checking (internal)
		RequiresMask:            enrollmentFacts.RequiredMask,
		ParallelMask:            enrollmentFacts.ParallelMask,
		StudentPassedMask:       enrollmentFacts.PassedSubjectsMask,
		RegisteringSubjectsMask: enrollmentFacts.RegisteringSubjectsMask,
		ExistingClassIDs:        existingClassIDs,

		// Carry the raw list for write-through caching in the enrollment usecase.
		ExistingRegistrations: existingRegs,
	}

	b.logger.Debug("=== SNAPSHOT BUILD SUCCESS ===",
		zap.String("student_id", snapshot.StudentID),
		zap.String("course_id", snapshot.CourseID),
		zap.Int("subject_level", snapshot.SubjectLevel),
	)

	return snapshot, nil
}

func NewEnrollmentSnapshotBuilder(
	cacheService service.CacheService,
	authClient auth.AuthServiceClient,
	courseClient course.CourseServiceClient,
	logger *zap.Logger,
) *EnrollmentSnapshotBuilder {
	return &EnrollmentSnapshotBuilder{
		cacheService: cacheService,
		authClient:   authClient,
		courseClient: courseClient,
		logger:       logger,
	}
}