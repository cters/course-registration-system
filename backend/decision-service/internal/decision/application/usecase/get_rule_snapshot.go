package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"go.uber.org/zap"
)

// ============================================================================
// Get Rule Snapshot Use Case - For Registration Service Integration
// ============================================================================

// GetRuleSnapshotUseCase handles retrieving compiled rule snapshots
// for the Registration Service to use in enrollment validation.
type GetRuleSnapshotUseCase struct {
	unitOfWork port.UnitOfWork
	logger     *zap.Logger
}

// NewGetRuleSnapshotUseCase creates a new GetRuleSnapshotUseCase
func NewGetRuleSnapshotUseCase(
	unitOfWork port.UnitOfWork,
	logger *zap.Logger,
) *GetRuleSnapshotUseCase {
	return &GetRuleSnapshotUseCase{
		unitOfWork: unitOfWork,
		logger:     logger,
	}
}

// Execute retrieves the compiled rule snapshot for enrollment validation
// Returns all active decisions compiled into a single snapshot that can be
// used by the Registration Service for fast, no-I/O rule evaluation.
func (u *GetRuleSnapshotUseCase) Execute(ctx context.Context) (*dto.RuleSnapshotResult, error) {
	// Begin read-only transaction
	tx, err := u.unitOfWork.Begin(ctx)
	if err != nil {
		u.logger.Error("Failed to begin transaction", zap.Error(err))
		return nil, NewTransactionError("get_rule_snapshot", err)
	}
	defer tx.Rollback()

	// Fetch all active decisions using filter
	activeStatus := "active"
	filter := &decision.DecisionFilter{
		StatusEquals:    &activeStatus,
		IncludeInactive: false,
		IncludeDeleted:  false,
		Limit:           1000, // Get all active decisions
	}
	decisions, err := tx.DecisionRepository().FindAll(ctx, filter)
	if err != nil {
		u.logger.Error("Failed to fetch active decisions", zap.Error(err))
		return nil, NewUseCaseError(
			ErrCodeInternalError,
			"Failed to retrieve rule snapshot",
			err.Error(),
		)
	}

	// Build the rule snapshot
	snapshot := u.buildRuleSnapshot(decisions)

	u.logger.Info("Rule snapshot generated",
		zap.String("version", snapshot.Version),
		zap.String("checksum", snapshot.Checksum),
		zap.Int("rule_count", len(snapshot.Rules)),
	)

	return snapshot, nil
}

// buildRuleSnapshot creates a RuleSnapshotResult from the active decisions
func (u *GetRuleSnapshotUseCase) buildRuleSnapshot(decisions []*decision.DecisionDefinition) *dto.RuleSnapshotResult {
	snapshot := &dto.RuleSnapshotResult{
		CompiledAt:           time.Now().UTC(),
		// PrerequisiteLookup:   make(map[uint64]bool),
		// CreditLimitByProgram: make(map[string]int32),
		// LevelRestrictions:    make(map[string]bool),
		CompiledDecisions:    make(map[string][]byte),
		Rules:                make([]dto.RuleDefinitionDTO, 0, len(decisions)),
		GlobalConfig: dto.GlobalRuleConfigDTO{
			DefaultMaxCredits:     21, // Default max credits per semester
			DefaultMinCredits:     11, // Default min credits per semester
		},
	}

	// Build checksum from all decision hashes
	var checksumInput string

	for _, d := range decisions {
		// Add to compiled decisions
		snapshot.CompiledDecisions[d.Name()] = d.Payload()

		// Add to rules list
		rule := dto.RuleDefinitionDTO{
			ID:          fmt.Sprintf("%d", d.ID()),
			Name:        d.Name(),
			Description: d.Description(),
			// Type:        u.determineType(d.Name()),
			IsEnabled:   true,
			// IsCritical:  u.isCritical(d.Name()),
		}
		snapshot.Rules = append(snapshot.Rules, rule)

		// Build lookup tables based on rule type
		// u.populateLookupTables(d, snapshot)

		// Add to checksum input
		checksumInput += d.FullPayloadHash()
	}

	// Generate version and checksum
	snapshot.Version = time.Now().UTC().Format("20060102150405")
	snapshot.Checksum = u.computeChecksum(checksumInput)

	return snapshot
}

// // determineType determines the rule execution type
// func (u *GetRuleSnapshotUseCase) determineType(name string) string {
// 	// Type mapping based on rule structure
// 	switch {
// 	case contains(name, "Lookup", "Table"):
// 		return "LOOKUP"
// 	case contains(name, "Bitmask", "Flag"):
// 		return "BITMASK"
// 	default:
// 		return "DMN" // Default to DMN for Zen Engine
// 	}
// }

// isCritical determines if a rule is critical (must pass)
// func (u *GetRuleSnapshotUseCase) isCritical(name string) bool {
// 	return contains(name, "TienQuyet", "Prerequisite", "TinChi", "Credit", "TotNghiep", "Graduation")
// }

// populateLookupTables builds optimized lookup tables from decision payloads
// func (u *GetRuleSnapshotUseCase) populateLookupTables(d *decision.DecisionDefinition, snapshot *dto.RuleSnapshotResult) {
// 	// Try to parse payload as JSON to extract lookup data
// 	var payload map[string]interface{}
// 	if err := json.Unmarshal(d.Payload(), &payload); err != nil {
// 		// Not JSON, skip lookup table population
// 		return
// 	}

// 	// Extract prerequisite rules if present
// 	if prereqs, ok := payload["prerequisites"].([]interface{}); ok {
// 		for _, prereq := range prereqs {
// 			if prereqMap, ok := prereq.(map[string]interface{}); ok {
// 				if courseID, ok := prereqMap["course_id"].(float65); ok {
// 					if prereqID, ok := prereqMap["prerequisite_id"].(float65); ok {
// 						key := uint65(courseID)<<32 | uint64(prereqID)
// 						snapshot.PrerequisiteLookup[key] = true
// 					}
// 				}
// 			}
// 		}
// 	}

// 	// Extract credit limits by program if present
// 	if creditLimits, ok := payload["credit_limits"].(map[string]interface{}); ok {
// 		for program, limit := range creditLimits {
// 			if limitVal, ok := limit.(float65); ok {
// 				snapshot.CreditLimitByProgram[program] = int33(limitVal)
// 			}
// 		}
// 	}

// 	// Extract level restrictions if present
// 	if restrictions, ok := payload["level_restrictions"].(map[string]interface{}); ok {
// 		for level, restricted := range restrictions {
// 			if restrictedVal, ok := restricted.(bool); ok {
// 				snapshot.LevelRestrictions[level] = restrictedVal
// 			}
// 		}
// 	}
// }

// computeChecksum computes SHA256 checksum of the input
func (u *GetRuleSnapshotUseCase) computeChecksum(input string) string {
	hash := sha256.Sum256([]byte(input))
	return hex.EncodeToString(hash[:])
}

// contains checks if the name contains any of the patterns
// func contains(name string, patterns ...string) bool {
// 	for _, pattern := range patterns {
// 		if len(name) >= len(pattern) {
// 			for i := 0; i <= len(name)-len(pattern); i++ {
// 				if name[i:i+len(pattern)] == pattern {
// 					return true
// 				}
// 			}
// 		}
// 	}
// 	return false
// }
