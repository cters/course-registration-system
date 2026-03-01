package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type PrerequisiteRepository interface {
	// GetPrerequisitesByType retrieves all prerequisites of a specific type for a subject
	GetPrerequisitesByType(ctx context.Context, subjectID string, prerequisiteType string) ([]*entity.PrerequisiteSubject, error)

	// GetSubjectPrerequisiteMasks returns the bitmask indices for all prerequisites of a subject
	// Used for O(1) prerequisite checking
	GetSubjectPrerequisiteMasks(ctx context.Context, subjectID string) (*SubjectPrerequisiteMasks, error)
}

// SubjectPrerequisiteMasks contains precomputed bitmasks for prerequisite checking
type SubjectPrerequisiteMasks struct {
	SubjectID       string
	BitmaskIndex    int16    // This subject's bit position
	RequiredMask    []uint64 // Dynamic bitmask of required (tiên quyết) subjects
	ParallelMask    []uint64 // Dynamic bitmask of corequisite (song hành) subjects
	RecommendedMask []uint64 // Dynamic bitmask of recommended subjects
}
