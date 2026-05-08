package decision

import (
	"errors"
)

// ==============================
// Domain Errors
// ==============================

var (
	ErrEmptyDecisionName   = errors.New("decision name cannot be empty")
	ErrEmptyDecisionKey    = errors.New("decision key cannot be empty")
	ErrDecisionKeyTooLong  = errors.New("decision key exceeds maximum length of 255 characters")
	ErrInvalidDecisionKey  = errors.New("decision key must be a valid camelCase identifier (alphanumeric, starting with lowercase letter)")
	ErrEmptyPayload        = errors.New("decision payload cannot be empty")
	ErrEmptyCreatedBy      = errors.New("created_by cannot be empty")
	ErrEmptyUpdatedBy      = errors.New("updated_by cannot be empty")
	ErrInvalidStatus       = errors.New("status must be 'active' or 'inactive'")
	ErrDecisionNameTooLong = errors.New("decision name exceeds maximum length of 255 characters")
	ErrDescriptionTooLong  = errors.New("description exceeds maximum length of 1000 characters")
	ErrInactiveDecision    = errors.New("cannot modify inactive decision")
	ErrHashMismatch        = errors.New("payload hash does not match computed hash")
	ErrRollbackToSameHash  = errors.New("cannot rollback to the same version")
	ErrEmptyTargetHash     = errors.New("target hash for rollback cannot be empty")
)

// ==============================
// Domain Services
// ==============================

// DecisionValidator is a domain service for validating decision payloads
// Pure business logic - no infrastructure dependencies
type DecisionValidator struct{}

// ValidationError represents a structured validation error
type ValidationError struct {
	Field   string
	Reason  string
	Message string // Alias for Reason for backward compatibility
}

// ValidationResult is the result of validation
type ValidationResult struct {
	IsValid bool
	Errors  []ValidationError
	Hash    string // SHA256 hash if valid
	Size    int    // Payload size if valid
}

// ValidatePayload validates a decision payload
// Ensures the payload is non-empty and meets business requirements
func (v *DecisionValidator) ValidatePayload(payload []byte) ValidationResult {
	if len(payload) == 0 {
		return ValidationResult{
			IsValid: false,
			Errors: []ValidationError{
				{Field: "payload", Reason: "payload cannot be empty"},
			},
		}
	}

	hash := computeSHA256(payload)
	return ValidationResult{
		IsValid: true,
		Hash:    hash,
		Size:    len(payload),
	}
}

// ValidateName validates a decision name
func (v *DecisionValidator) ValidateName(name string) ValidationResult {
	if name == "" {
		return ValidationResult{
			IsValid: false,
			Errors: []ValidationError{
				{Field: "name", Reason: "name cannot be empty"},
			},
		}
	}

	if len(name) > 255 {
		return ValidationResult{
			IsValid: false,
			Errors: []ValidationError{
				{Field: "name", Reason: "name exceeds 255 characters"},
			},
		}
	}

	return ValidationResult{IsValid: true}
}

// ValidateForCreate validates all inputs for decision creation
func (v *DecisionValidator) ValidateForCreate(
	name string,
	description string,
	payload []byte,
) ValidationResult {
	var errors []ValidationError

	// Validate name
	if nameValidation := v.ValidateName(name); !nameValidation.IsValid {
		errors = append(errors, nameValidation.Errors...)
	}

	// Validate description
	if len(description) > 1000 {
		errors = append(errors, ValidationError{
			Field:  "description",
			Reason: "description exceeds 1000 characters",
		})
	}

	// Validate payload
	if payloadValidation := v.ValidatePayload(payload); !payloadValidation.IsValid {
		errors = append(errors, payloadValidation.Errors...)
	}

	if len(errors) > 0 {
		return ValidationResult{IsValid: false, Errors: errors}
	}

	payloadValidation := v.ValidatePayload(payload)
	return ValidationResult{
		IsValid: true,
		Hash:    payloadValidation.Hash,
		Size:    payloadValidation.Size,
	}
}

// ==============================
// Specification Pattern (Optional for complex queries)
// ==============================

// DecisionSpecification defines a specification for querying decisions
// Implements the Specification pattern for complex query logic
type DecisionSpecification interface {
	IsSatisfiedBy(decision *DecisionDefinition) bool
}

// ActiveDecisionSpecification matches only active decisions
type ActiveDecisionSpecification struct{}

func (s *ActiveDecisionSpecification) IsSatisfiedBy(decision *DecisionDefinition) bool {
	return decision.IsActive()
}

// InactiveDecisionSpecification matches only inactive decisions
type InactiveDecisionSpecification struct{}

func (s *InactiveDecisionSpecification) IsSatisfiedBy(decision *DecisionDefinition) bool {
	return !decision.IsActive()
}
