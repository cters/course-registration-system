package service

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/enrollment"
	domainService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	decision "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/decision"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/structpb"
)

// ============================================================================
// JDM SOFT RULE EVALUATOR
// ============================================================================
// Implements SoftRuleEvaluator using Decision Service (JDM)

// Decision keys for different enrollment operations
const (
	DecisionKeyEnroll   = "enroll"   // Key for enrollment soft rules
	DecisionKeyWithdraw = "withdraw" // Key for withdrawal soft rules (future use)
)

// JDMSoftRuleEvaluator evaluates soft rules via Decision Service
type JDMSoftRuleEvaluator struct {
	decisionClient decision.DecisionServiceClient
	logger         *zap.Logger
}

// Verify interface implementation
var _ domainService.SoftRuleEvaluator = (*JDMSoftRuleEvaluator)(nil)

// NewJDMSoftRuleEvaluator creates a new JDM-based soft rule evaluator
func NewJDMSoftRuleEvaluator(
	decisionClient decision.DecisionServiceClient,
	logger *zap.Logger,
) *JDMSoftRuleEvaluator {
	return &JDMSoftRuleEvaluator{
		decisionClient: decisionClient,
		logger:         logger,
	}
}

// EvaluateSoftRules evaluates all soft rules for enrollment via JDM
func (e *JDMSoftRuleEvaluator) EvaluateSoftRules(ctx context.Context, snap *enrollment.EnrollmentSnapshot) (enrollment.SoftRuleResult, error) {
	// Build input struct for JDM using snapshot's ToJDMInput()
	input, err := e.buildJDMInput(snap)
	if err != nil {
		e.logger.Error("Failed to build JDM input",
			zap.Error(err),
			zap.String("student_id", snap.StudentID),
		)
		return enrollment.SoftRuleResult{}, fmt.Errorf("build JDM input: %w", err)
	}

	// Call Decision Service to execute decisions with key "enroll"
	resp, err := e.decisionClient.ExecuteActiveDecisions(ctx, &decision.ExecuteActiveDecisionsRequest{
		Input: input,
		Metadata: map[string]string{
			"student_id": snap.StudentID,
			"subject_id": snap.CourseID,
		},
		Key: DecisionKeyEnroll, // Filter by "enroll" key
	})
	if err != nil {
		e.logger.Error("JDM decision execution failed",
			zap.Error(err),
			zap.String("student_id", snap.StudentID),
			zap.String("decision_key", DecisionKeyEnroll),
		)
		return enrollment.SoftRuleResult{}, fmt.Errorf("execute active decisions: %w", err)
	}

	// Parse JDM response
	return e.parseJDMResponse(resp)
}

// buildJDMInput converts EnrollmentSnapshot to protobuf Struct
func (e *JDMSoftRuleEvaluator) buildJDMInput(snap *enrollment.EnrollmentSnapshot) (*structpb.Struct, error) {
	// Use snapshot's ToJDMInput() method for consistency
	return structpb.NewStruct(snap.ToJDMInput())
}

// parseJDMResponse parses the ExecuteActiveDecisionsResponse into SoftRuleResult
// Combines results from all executed decisions into a single outcome
func (e *JDMSoftRuleEvaluator) parseJDMResponse(resp *decision.ExecuteActiveDecisionsResponse) (enrollment.SoftRuleResult, error) {
	if !resp.Success {
		// JDM execution failed - extract error reasons
		reasons := make([]string, 0, len(resp.Errors))
		for _, err := range resp.Errors {
			reasons = append(reasons, err.Message)
		}
		return enrollment.NewSoftRuleResultDeny(reasons...), nil
	}

	// Collect results from all decisions
	var allReasons []string
	var allWarnings []string
	finalDecision := "ALLOW" // Default: allow if no decisions deny

	// Process each decision result
	for _, decisionResult := range resp.Decisions {
		if decisionResult.Result == nil {
			continue
		}

		fields := decisionResult.Result.GetFields()

		// Extract decision from this result
		decisionStr := "ALLOW"
		if d, ok := fields["decision"]; ok {
			decisionStr = d.GetStringValue()
		}

		// Extract reasons and warnings from this decision
		if r, ok := fields["reasons"]; ok {
			for _, v := range r.GetListValue().GetValues() {
				allReasons = append(allReasons, v.GetStringValue())
			}
		}

		if w, ok := fields["warnings"]; ok {
			for _, v := range w.GetListValue().GetValues() {
				allWarnings = append(allWarnings, v.GetStringValue())
			}
		}

		// If any decision denies, final outcome is DENY
		if decisionStr == "DENY" {
			finalDecision = "DENY"
		} else if decisionStr == "ALLOW_WITH_WARNING" && finalDecision != "DENY" {
			finalDecision = "ALLOW_WITH_WARNING"
		}
	}

	// Parse combined result struct for overall decision
	if resp.Result != nil {
		fields := resp.Result.GetFields()
		if d, ok := fields["decision"]; ok {
			finalDecision = d.GetStringValue()
		}
	}

	// Build result based on combined decision
	switch finalDecision {
	case "ALLOW":
		return enrollment.NewSoftRuleResultAllow(), nil
	case "DENY":
		return enrollment.NewSoftRuleResultDeny(allReasons...), nil
	case "ALLOW_WITH_WARNING":
		return enrollment.NewSoftRuleResultAllowWithWarning(allWarnings...), nil
	default:
		e.logger.Warn("Unknown JDM decision, defaulting to ALLOW",
			zap.String("decision", finalDecision),
		)
		return enrollment.NewSoftRuleResultAllow(), nil
	}
}