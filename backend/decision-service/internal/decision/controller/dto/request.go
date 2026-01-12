package controllerdto

// ============================================================================
// HTTP Request DTOs
// These are pure HTTP-layer DTOs with only validation tags
// ============================================================================

// CreateDecisionRequest contains data for creating a new decision
type CreateDecisionRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=255"`
	Description string `json:"description" binding:"max=1000"`
	Payload     []byte `json:"payload" binding:"required"`
	CreatedBy   string `json:"created_by" binding:"required"`
}

// UpdateDecisionRequest contains data for updating an existing decision
type UpdateDecisionRequest struct {
	Description *string `json:"description,omitempty" binding:"omitempty,max=1000"`
	Payload     []byte  `json:"payload,omitempty"`
	UpdatedBy   string  `json:"updated_by" binding:"required"`
}

// ValidateDecisionRequest contains data for validating a decision payload
type ValidateDecisionRequest struct {
	Payload []byte `json:"payload" binding:"required"`
}

// RollbackDecisionRequest contains data for rolling back a decision
type RollbackDecisionRequest struct {
	TargetHash   string `json:"target_hash" binding:"required"`
	Reason       string `json:"reason" binding:"max=500"`
	RolledBackBy string `json:"rolled_back_by" binding:"required"`
}

// ExecuteDecisionRequest contains data for executing a decision
type ExecuteDecisionRequest struct {
	Input map[string]interface{} `json:"input" binding:"required"`
}
