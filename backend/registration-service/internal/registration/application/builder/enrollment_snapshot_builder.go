package builder

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/enrollment"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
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
		studentFacts     *entity.CacheableStudentEnrollmentFacts
		existingClassIDs []int32
	)

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1a: Fetch existing registrations FIRST (local DB, fast)
	// ════════════════════════════════════════════════════════════════════════
	existingRegs, err := b.cacheService.GetStudentRegistrations(ctx, req.StudentId, req.PeriodId)
	if err != nil {
		b.logger.Error("Phase 1a FAILED: FindByStudentIDAndPeriodID failed",
			zap.String("student_id", req.StudentId),
			zap.Int32("period_id", req.PeriodId),
			zap.Error(err),
		)
		return nil, fmt.Errorf("get existing registrations: %w", err)
	}

	existingClassIDs = make([]int32, 0, len(existingRegs))
	for _, reg := range existingRegs {
		existingClassIDs = append(existingClassIDs, reg.ClassID)
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1b: Parallel fetch external services (now we have existingClassIDs)
	// ════════════════════════════════════════════════════════════════════════
	var g errgroup.Group

	// Fetch student facts from Cache or Auth Service (gRPC)
	g.Go(func() error {
		// First try reading directly from Cache
		cachedFacts, err := b.cacheService.GetStudentEnrollmentFacts(ctx, req.StudentId)
		if err == nil && cachedFacts != nil {
			studentFacts = cachedFacts
			return nil
		}

		// Fall back to gRPC call if Cache Miss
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

		// Note: Since gRPC auth.pb.go might be outdated vs 23 fields in Redis Cache,
		// we do best-effort mapping for the fallback. Realistically, cache should hit.
		studentFacts = &entity.CacheableStudentEnrollmentFacts{
			StudentType:           resp.Facts.StudentType,
			MaxCredits:            resp.Facts.MaxCredits,
			AcademicYear:          resp.Facts.AcademicYear,
			HasEnglishCertificate: resp.Facts.HasEnglishCertificate,
		}
		return nil
	})

	// Combines: ClassFact + StudentPassdMask + SubjectPrereqMask + RegisteringSubjectsMask
	g.Go(func() error {
		// 1. Get Class Fact from local cache first
		classFact, err := b.cacheService.GetClassFact(ctx, req.ClassId)
		if err != nil {
			return fmt.Errorf("get class fact directly: %w", err)
		}

		// 2. Get Subject Prerequisite Mask (Tier 1 Cache / DB Materialized View)
		subjectFact, err := b.cacheService.GetSubjectRuleFact(ctx, classFact.SubjectID)
		if err != nil {
			return fmt.Errorf("get subject reqs: %w", err)
		}

		// 3. Get Student Passed Subjects (Tier 2 Cache)
		passedMask, err := b.cacheService.GetStudentPassedMask(ctx, req.StudentId)
		if err != nil {
			return fmt.Errorf("get student passed mask: %w", err)
		}

		// 4. In-Memory Calculation of Registering Subjects Mask based on existingRegs
		var registeringMask []uint64
		if len(existingClassIDs) > 0 {
			uniqueClassIDs := make([]int32, 0, len(existingClassIDs))
			seenClassID := make(map[int32]struct{}, len(existingClassIDs))
			for _, classID := range existingClassIDs {
				if _, seen := seenClassID[classID]; seen {
					continue
				}
				seenClassID[classID] = struct{}{}
				uniqueClassIDs = append(uniqueClassIDs, classID)
			}

			maskResp, maskErr := b.courseClient.GetSubjectsMaskByClassIDs(ctx, &course.GetSubjectsMaskByClassIDsRequest{
				ClassIds: uniqueClassIDs,
			})
			if maskErr == nil && maskResp != nil {
				registeringMask = maskResp.SubjectsMask
				b.logger.Debug("Phase 1b-Course SUCCESS: Built registering mask via batch class IDs",
					zap.Int("class_count", len(uniqueClassIDs)),
					zap.Int("mask_words", len(registeringMask)),
				)
			} else {
				b.logger.Warn("Phase 1b-Course BATCH FAILED: fallback to per-subject cache lookup",
					zap.Int("class_count", len(uniqueClassIDs)),
					zap.Error(maskErr),
				)
			}
		}

		// Fallback path: use cached subject facts (deduplicated by subjectID)
		if len(registeringMask) == 0 && len(existingRegs) > 0 {
			uniqueSubjectIDs := make([]string, 0, len(existingRegs))
			seenSubjectID := make(map[string]struct{}, len(existingRegs))
			for _, reg := range existingRegs {
				subjectID := reg.SubjectID
				if subjectID == "" {
					continue
				}
				if _, seen := seenSubjectID[subjectID]; seen {
					continue
				}
				seenSubjectID[subjectID] = struct{}{}
				uniqueSubjectIDs = append(uniqueSubjectIDs, subjectID)
			}

			subjectFactByID, batchErr := b.cacheService.BatchGetSubjectRuleFacts(ctx, uniqueSubjectIDs)
			if batchErr != nil {
				b.logger.Warn("Phase 1b-Course FALLBACK PARTIAL: batch subject fact fetch has misses",
					zap.Int("subject_count", len(uniqueSubjectIDs)),
					zap.Error(batchErr),
				)
			}

			for _, subjectID := range uniqueSubjectIDs {
				sf := subjectFactByID[subjectID]
				if sf == nil {
					continue
				}

				idx := int(sf.BitmaskIndex)
				// Validate bitmask index is non-negative before using it
				if idx < 0 {
					b.logger.Warn("Invalid negative bitmask index, skipping subject",
						zap.String("subject_id", subjectID),
						zap.Int("bitmask_index", idx),
					)
					continue
				}

				word := idx >> 6
				if word >= len(registeringMask) {
					grown := make([]uint64, word+1)
					copy(grown, registeringMask)
					registeringMask = grown
				}
				registeringMask[word] |= 1 << uint(idx&63)
			}
		}

		// Calculate combined masks based on required arrays from subjectFact
		var combinedRequiredMask []uint64
		if subjectFact != nil {
			combinedRequiredMask = subjectFact.RequiredMask
		}

		var combinedParallelMask []uint64
		if subjectFact != nil {
			combinedParallelMask = subjectFact.ParallelMask
		}

		// Fallback for null cache facts (e.g., student hasn't passed anything vs error)
		var passedSubjectMask []uint64
		var passedIds []string
		var earnedCredits float64 = 0
		if passedMask != nil {
			passedSubjectMask = passedMask.PassedSubjectsMask
			passedIds = passedMask.PassedSubjectIDs
			earnedCredits = passedMask.TotalCreditsEarned
		}

		var subjectBitmaskIndex int32 = 0
		if subjectFact != nil {
			subjectBitmaskIndex = int32(subjectFact.BitmaskIndex)
		}

		// Construct mock response matching the previously expected gRPC boundary
		enrollmentFacts = &course.GetEnrollmentFactsResponse{
			ClassId:                 req.ClassId,
			TheoryCapacity:          classFact.TheoryCapacity,
			PracticeCapacity:        classFact.PracticeCapacity,
			SubjectId:               classFact.SubjectID,
			SubjectCredits:          classFact.SubjectCredits,
			SubjectLevel:            classFact.SubjectLevel,
			PassedSubjectsMask:      passedSubjectMask,
			PassedSubjectIds:        passedIds,
			TotalCreditsEarned:      earnedCredits,
			SubjectBitmaskIndex:     subjectBitmaskIndex,
			RequiredMask:            combinedRequiredMask,
			ParallelMask:            combinedParallelMask,
			RegisteringSubjectsMask: registeringMask,
		}

		return nil
	})

	if err := g.Wait(); err != nil {
		b.logger.Error("Phase 1b FAILED: Parallel fetch failed", zap.Error(err))
		return nil, err
	}
	b.logger.Debug("Phase 1b SUCCESS: All parallel fetches completed")

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 2: Build snapshot
	// ════════════════════════════════════════════════════════════════════════
	b.logger.Debug("Phase 2: Building snapshot from fetched data")

	// Calculate enrolled credits from existing registrations
	enrolledCredits := 0
	for _, reg := range existingRegs {
		// Use SubjectCredits from each registration if available
		enrolledCredits += int(reg.SubjectCredits)
	}

	// Build the immutable snapshot
	snapshot := &enrollment.EnrollmentSnapshot{
		// Student facts
		StudentID:             req.StudentId,
		StudentType:           studentFacts.StudentType,
		AcademicStatus:        studentFacts.AcademicStatus,
		TotalCredits:          int(enrollmentFacts.TotalCreditsEarned),
		EnrolledCredit:        enrolledCredits,
		MaxAllowedCredits:     int(studentFacts.MaxCredits),
		AcademicYear:          int(studentFacts.AcademicYear),
		DepartmentCode:        studentFacts.DepartmentCode,
		DepartmentName:        studentFacts.DepartmentName,
		StudentAcademicLevel:  studentFacts.StudentAcademicLevel,
		HasEnglishCertificate: studentFacts.HasEnglishCertificate,
		HasItCertificate:      studentFacts.HasItCertificate,
		StudentGPA:            studentFacts.StudentGPA,
		WarningCount:          int(studentFacts.WarningCount),
		PriorityGroup:         int(studentFacts.PriorityGroup),
		HasMilitaryEducation:  studentFacts.HasMilitaryEducation,
		HasPhysicalEducation:  studentFacts.HasPhysicalEducation,
		UserIsForeign:         studentFacts.UserIsForeign,
		UserStatus:            studentFacts.UserStatus,
		StudentProgram:        studentFacts.StudentProgram,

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
