package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/enrollment"
)

// ============================================================================
// SOFT RULE EVALUATOR INTERFACE
// ============================================================================
// SoftRuleEvaluator evaluates soft rules via Decision Service (JDM)
// This is the boundary between domain logic and infrastructure

// SoftRuleEvaluator evaluates policy-based rules via JDM
type SoftRuleEvaluator interface {
	// EvaluateSoftRules evaluates all soft rules for enrollment
	// Takes the full EnrollmentSnapshot and uses ToJDMInput() internally
	// Returns SoftRuleResult with decision and reasons
	EvaluateSoftRules(ctx context.Context, snap *enrollment.EnrollmentSnapshot) (enrollment.SoftRuleResult, error)
}
