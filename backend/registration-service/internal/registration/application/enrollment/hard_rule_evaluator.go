package enrollment

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/enrollment"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	"go.uber.org/zap"
)

type HardRuleEvaluator interface {
	Evaluate(ctx context.Context, snapshot *enrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) enrollment.HardRuleResult
}

type hardRuleEvaluator struct {
	logger *zap.Logger
	bitsetProvider port.ScheduleBitsetProvider
	conflictDomainService *schedule.ConflictService
}

func NewHardRuleEvaluator(
	logger *zap.Logger,
	provider port.ScheduleBitsetProvider,
	conflictSvc *schedule.ConflictService,
) HardRuleEvaluator {
	return &hardRuleEvaluator{
		logger:            logger,
		bitsetProvider:    provider,
		conflictDomainService: conflictSvc,
	}
}

func (e *hardRuleEvaluator) Evaluate(ctx context.Context, snapshot *enrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) enrollment.HardRuleResult {
	prereqRule := enrollment.NewPrerequisiteRule()
	prereqResult := prereqRule.Evaluate(snapshot)
	if !prereqResult.Passed {
		return prereqResult
	}

	scheduleResult := e.checkScheduleConflictInternal(ctx, snapshot, req)
	if !scheduleResult.Passed {
		return scheduleResult
	}

	return enrollment.NewHardRuleResultPass()
}

func (e *hardRuleEvaluator) checkScheduleConflictInternal(ctx context.Context, snapshot *enrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) enrollment.HardRuleResult {
	if len(snapshot.ExistingClassIDs) == 0 {
		return enrollment.NewHardRuleResultPass()
	}

	// 1. CHUẨN BỊ DANH SÁCH ID CẦN LẤY
	allClassIDs := make([]int32, 0, len(snapshot.ExistingClassIDs)+1)
	allClassIDs = append(allClassIDs, snapshot.ExistingClassIDs...)
	allClassIDs = append(allClassIDs, req.ClassId)

	// 2. LẤY DỮ LIỆU TỪ INFRASTRUCTURE (Qua Interface)
	bitsetsMap, err := e.bitsetProvider.GetBitSetByClassIDs(ctx, allClassIDs)
	if err != nil {
		// FAIL-CLOSED: schedule data is unavailable (gRPC/cache failure).
		// We reject the enrollment because the DB has no schedule constraints —
		e.logger.Error("Schedule conflict check BLOCKED — bitset provider unavailable",
			zap.Error(err),
		)
		return enrollment.NewHardRuleResultFail(enrollment.HardRuleViolation{
			Rule:    enrollment.HardRuleScheduleConflict,
			Message: "Schedule conflict check temporarily unavailable, please retry",
		})
	}

	// 3. MAP DỮ LIỆU ĐỂ ĐƯA VÀO DOMAIN SERVICE
	var existingBitsets []*schedule.ScheduleBitset
	for _, id := range snapshot.ExistingClassIDs {
		if bitset, ok := bitsetsMap[id]; ok {
			existingBitsets = append(existingBitsets, bitset)
		}
	}

	candidateBitsets := make([]*schedule.ScheduleBitset, 0, 1)
	if bitset, ok := bitsetsMap[req.ClassId]; ok && bitset != nil {
		candidateBitsets = append(candidateBitsets, bitset)
	}

	policy := schedule.NewScheduleConflictPolicy().WithExistingSchedules(existingBitsets).WithCandidateSchedules(candidateBitsets)
	if !policy.HasConflict() {
		return enrollment.NewHardRuleResultPass()
	}

	detail := policy.GetConflictDetail()
	if detail == nil {
		// Fallback an toàn (trường hợp HasConflict = true nhưng GetConflictDetail = nil do logic)
		return enrollment.NewHardRuleResultFail(enrollment.HardRuleViolation{
			Rule:    enrollment.HardRuleScheduleConflict,
			Message: "Schedule conflict detected",
		})
	}
	// hasConflict, detail := e.conflictDomainService.CheckConflict(candidateBitsets, existingBitsets, nil)
	// if !hasConflict {
	// 	return enrollment.NewHardRuleResultPass()
	// }

	message := fmt.Sprintf("Class %d conflicts with existing class %d", detail.CandidateClassID, detail.ConflictClassID)	

	details := map[string]any{
		"has_conflict":       true,
		"candidate_class_id": detail.CandidateClassID,
		"existing_class_id":  detail.ConflictClassID,
	}

	return enrollment.NewHardRuleResultFail(enrollment.HardRuleViolation{
		Rule:    enrollment.HardRuleScheduleConflict,
		Message: message,
		Details: details,
	})
}