package enrollment

// ============================================================================
// SOFT RULES - Policy-based Decisions (JDM / Decision Service)
// ============================================================================
// Soft rules are configurable policies that CAN be adjusted by administrators.
// They are evaluated ONLY AFTER all hard rules pass.
// Soft rules CANNOT override or bypass hard rule outcomes.
//
// Soft rules are:
// 1. Configurable via Decision Service (JDM)
// 2. May involve network calls
// 3. Return explainable decisions with reasons

// SoftDecision represents the outcome of soft rule evaluation
type SoftDecision string

const (
	// SoftDecisionAllow - enrollment is allowed
	SoftDecisionAllow SoftDecision = "ALLOW"

	// SoftDecisionDeny - enrollment is denied by policy
	SoftDecisionDeny SoftDecision = "DENY"

	// SoftDecisionAllowWithWarning - enrollment allowed but with warnings
	SoftDecisionAllowWithWarning SoftDecision = "ALLOW_WITH_WARNING"
)

// SoftRuleResult contains the outcome of soft rule evaluation
type SoftRuleResult struct {
	Decision SoftDecision `json:"decision"`
	Reasons  []string     `json:"reasons,omitempty"`
	Warnings []string     `json:"warnings,omitempty"`
}

// NewSoftRuleResultAllow creates an ALLOW result
func NewSoftRuleResultAllow() SoftRuleResult {
	return SoftRuleResult{Decision: SoftDecisionAllow}
}

// NewSoftRuleResultDeny creates a DENY result with reasons
func NewSoftRuleResultDeny(reasons ...string) SoftRuleResult {
	return SoftRuleResult{
		Decision: SoftDecisionDeny,
		Reasons:  reasons,
	}
}

// NewSoftRuleResultAllowWithWarning creates an ALLOW_WITH_WARNING result
func NewSoftRuleResultAllowWithWarning(warnings ...string) SoftRuleResult {
	return SoftRuleResult{
		Decision: SoftDecisionAllowWithWarning,
		Warnings: warnings,
	}
}

// IsAllowed returns true if decision allows enrollment (ALLOW or ALLOW_WITH_WARNING)
func (r SoftRuleResult) IsAllowed() bool {
	return r.Decision == SoftDecisionAllow || r.Decision == SoftDecisionAllowWithWarning
}

// IsDenied returns true if decision denies enrollment
func (r SoftRuleResult) IsDenied() bool {
	return r.Decision == SoftDecisionDeny
}

// HasWarnings returns true if there are warnings
func (r SoftRuleResult) HasWarnings() bool {
	return len(r.Warnings) > 0
}

// ============================================================================
// NOTE: JDM Input is now created via EnrollmentSnapshot.ToJDMInput()
// DecisionContext is DEPRECATED - use snap.ToJDMInput() directly
// ============================================================================

// ============================================================================
// ENROLLMENT RESULT - Final Outcome
// ============================================================================

// EnrollmentStatus represents the final enrollment status
type EnrollmentStatus string

const (
	// EnrollmentStatusApproved - enrollment succeeded
	EnrollmentStatusApproved EnrollmentStatus = "APPROVED"

	// EnrollmentStatusRejectedHard - rejected by hard rules
	EnrollmentStatusRejectedHard EnrollmentStatus = "REJECTED_HARD_RULE"

	// EnrollmentStatusRejectedSoft - rejected by soft rules
	EnrollmentStatusRejectedSoft EnrollmentStatus = "REJECTED_SOFT_RULE"

	// EnrollmentStatusApprovedWithWarning - approved but with warnings
	EnrollmentStatusApprovedWithWarning EnrollmentStatus = "APPROVED_WITH_WARNING"
)

// EnrollmentResult contains the complete enrollment decision
type EnrollmentResult struct {
	Status       EnrollmentStatus    `json:"status"`
	HardResult   *HardRuleResult     `json:"hard_result,omitempty"`
	SoftResult   *SoftRuleResult     `json:"soft_result,omitempty"`
	Message      string              `json:"message,omitempty"`
}

// IsApproved returns true if enrollment is approved (with or without warnings)
func (r EnrollmentResult) IsApproved() bool {
	return r.Status == EnrollmentStatusApproved || r.Status == EnrollmentStatusApprovedWithWarning
}

// IsRejected returns true if enrollment is rejected
func (r EnrollmentResult) IsRejected() bool {
	return r.Status == EnrollmentStatusRejectedHard || r.Status == EnrollmentStatusRejectedSoft
}

// NewEnrollmentResultHardFail creates a result for hard rule failure
func NewEnrollmentResultHardFail(hardResult HardRuleResult) EnrollmentResult {
	message := "Enrollment rejected by system rules"
	if v := hardResult.FirstViolation(); v != nil {
		message = v.Message
	}
	return EnrollmentResult{
		Status:     EnrollmentStatusRejectedHard,
		HardResult: &hardResult,
		Message:    message,
	}
}

// NewEnrollmentResultSoftFail creates a result for soft rule failure
func NewEnrollmentResultSoftFail(softResult SoftRuleResult) EnrollmentResult {
	message := "Enrollment rejected by policy"
	if len(softResult.Reasons) > 0 {
		message = softResult.Reasons[0]
	}
	return EnrollmentResult{
		Status:     EnrollmentStatusRejectedSoft,
		SoftResult: &softResult,
		Message:    message,
	}
}

// NewEnrollmentResultApproved creates an approved result
func NewEnrollmentResultApproved() EnrollmentResult {
	return EnrollmentResult{
		Status:  EnrollmentStatusApproved,
		Message: "Enrollment approved",
	}
}

// NewEnrollmentResultApprovedWithWarning creates an approved with warning result
func NewEnrollmentResultApprovedWithWarning(softResult SoftRuleResult) EnrollmentResult {
	return EnrollmentResult{
		Status:     EnrollmentStatusApprovedWithWarning,
		SoftResult: &softResult,
		Message:    "Enrollment approved with warnings",
	}
}
