package controllerdto

// ============================================================================
// HTTP Request DTOs
// These are pure HTTP-layer DTOs with only validation tags
// ============================================================================

// CreateDecisionRequest contains data for creating a new decision
type CreateDecisionRequest struct {
	Name        string `json:"name" binding:"required,min=1,max=255"`
	Key         string `json:"key,omitempty" binding:"omitempty,min=1,max=255"` // Optional: camelCase identifier, auto-generated from name if empty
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

// TestDecisionRequest contains data for testing a draft decision payload
// Allows testing decision logic without persisting the decision
type TestDecisionRequest struct {
	Payload string                 `json:"payload" binding:"required"` // Base64 encoded payload
	Input   map[string]interface{} `json:"input" binding:"required"`   // Test input data
	Trace   bool                   `json:"trace"`                      // Whether to include execution trace
}

// PublishDecisionRequest contains data for saving and publishing a decision atomically
// This combines save (payload update) + publish (status change to active) in one operation
type PublishDecisionRequest struct {
	Name        *string `json:"name,omitempty" binding:"omitempty,min=1,max=255"`
	Description *string `json:"description,omitempty" binding:"omitempty,max=1000"`
	Payload     []byte  `json:"payload" binding:"required"` // Decision payload
	PublishedBy string  `json:"published_by,omitempty"`     // Optional: user performing publish (defaults to context user)
}

// DeactivateDecisionRequest contains data for deactivating (soft-disabling) a decision
// This sets the status to inactive without deleting the decision
type DeactivateDecisionRequest struct {
	DeactivatedBy string `json:"deactivated_by,omitempty"` // Optional: user performing deactivation (defaults to context user)
}

// CloneDecisionRequest contains data for cloning an existing decision
// Creates a new decision with copied definition and a new identity
type CloneDecisionRequest struct {
	Name        string `json:"name,omitempty" binding:"omitempty,min=1,max=255"` // Optional: custom name for the clone (defaults to "Original Name (Copy)")
	Key         string `json:"key,omitempty" binding:"omitempty,min=1,max=255"`  // Optional: custom key for the clone (defaults to auto-generated from name)
	Description string `json:"description,omitempty" binding:"omitempty,max=1000"` // Optional: custom description (defaults to original)
	ClonedBy    string `json:"cloned_by,omitempty"` // Optional: user performing the clone (defaults to context user)
}

// RenameDecisionRequest contains data for renaming a decision's name
// Allows renaming an existing decision
type RenameDecisionRequest struct {
	Name      string `json:"name" binding:"required,min=1,max=255"`
	EditedBy  string `json:"edited_by,omitempty"` // Optional: user performing the rename (defaults to context user)
}

// PatchGraphRequest contains data for updating only the graph payload of a decision.
// Used by the agent-service to persist AI-modified graphs without touching other fields.
type PatchGraphRequest struct {
	Payload   []byte `json:"payload" binding:"required"`
	UpdatedBy string `json:"updated_by,omitempty"`
}

