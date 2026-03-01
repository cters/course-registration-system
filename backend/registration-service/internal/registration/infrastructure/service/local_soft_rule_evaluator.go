package service

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/enrollment"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/ruleengine"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/serialization"
	"go.uber.org/zap"
)

var ErrRulesUnavailable = fmt.Errorf("không thể xử lý: chưa tải được quy tắc đăng ký từ bất kỳ nguồn nào")

type LocalSoftRuleEvaluator struct {
	evaluator *ruleengine.RuleEvaluator
	ruleCache port.RuleCache
	logger    *zap.Logger
}

// Verify interface implementation at compile time.
var _ port.SoftRuleEvaluator = (*LocalSoftRuleEvaluator)(nil)

func NewLocalSoftRuleEvaluator(
	evaluator *ruleengine.RuleEvaluator,
	ruleCache port.RuleCache,
	logger *zap.Logger,
) *LocalSoftRuleEvaluator {
	return &LocalSoftRuleEvaluator{
		evaluator: evaluator,
		ruleCache: ruleCache,
		logger:    logger.Named("local-soft-rules"),
	}
}

func (e *LocalSoftRuleEvaluator) EvaluateSoftRules(ctx context.Context, snap *enrollment.EnrollmentSnapshot) (enrollment.SoftRuleResult, error) {
	// Check if rules have been loaded (from gRPC or JSON file)
	if !e.ruleCache.IsLoaded() {
		e.logger.Error("Soft rule evaluation failed: rules not loaded from any source",
			zap.String("student_id", snap.StudentID),
		)
		return enrollment.SoftRuleResult{}, ErrRulesUnavailable
	}

	input := snap.ToJDMInput()

	// Execute the "enroll" decision locally
	result, err := e.evaluator.EvaluateByKey(ctx, DecisionKeyEnroll, input)
	if err != nil {
		e.logger.Error("Local soft rule evaluation failed",
			zap.String("student_id", snap.StudentID),
			zap.String("decision_key", DecisionKeyEnroll),
			zap.Error(err),
		)
		return enrollment.SoftRuleResult{}, fmt.Errorf("evaluate soft rules: %w", err)
	}

	// No rule found for "enroll" key — allow by default (no policy = no restriction)
	if result == nil {
		e.logger.Debug("No soft rule found for key, allowing enrollment",
			zap.String("decision_key", DecisionKeyEnroll),
			zap.String("student_id", snap.StudentID),
		)
		return enrollment.NewSoftRuleResultAllow(), nil
	}

	if !result.Success {
		e.logger.Warn("Soft rule evaluation returned failure",
			zap.String("student_id", snap.StudentID),
			zap.String("error", result.Error),
		)
		return enrollment.NewSoftRuleResultDeny(result.Error), nil
	}

	// Parse the Zen Engine output into SoftRuleResult
	return e.parseResult(result)
}

func (e *LocalSoftRuleEvaluator) parseResult(result *ruleengine.DecisionResult) (enrollment.SoftRuleResult, error) {
	decisionStr := result.GetString("decision")
	if decisionStr == "" {
		decisionStr = "ALLOW" // Default if output doesn't specify
	}

	reasons := result.GetStringSlice("reasons")
	warnings := result.GetStringSlice("warnings")

	switch decisionStr {
	case "ALLOW":
		return enrollment.NewSoftRuleResultAllow(), nil
	case "DENY":
		return enrollment.NewSoftRuleResultDeny(reasons...), nil
	case "ALLOW_WITH_WARNING":
		return enrollment.NewSoftRuleResultAllowWithWarning(warnings...), nil
	default:
		e.logger.Warn("Unknown decision value from Zen Engine, defaulting to ALLOW",
			zap.String("decision", decisionStr),
			zap.Any("raw_output", result.Output),
		)
		return enrollment.NewSoftRuleResultAllow(), nil
	}
}

// marshalInput converts input to JSON (for debugging/logging).
func marshalInput(input map[string]interface{}) string {
	b, err := serialization.JSON.Marshal(input)
	if err != nil {
		return fmt.Sprintf("<marshal error: %v>", err)
	}
	return string(b)
}
