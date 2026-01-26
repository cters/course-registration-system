package decision

// ==============================
// Query Objects & Filters
// ==============================
//
// Implements the Filter Object pattern for flexible querying.
// Encapsulates query criteria in a single object for reusability.
// Following DDD: query objects are part of the domain model for consistency.

// DecisionFilter defines filtering criteria for decision queries
// Implements the Filter Object pattern for flexible querying
type DecisionFilter struct {
	// Search filters
	NameContains        *string
	KeyEquals           *string // Filter by exact key match (e.g., "enroll")
	CreatedByUser       *string
	UpdatedByUser       *string
	StatusEquals        *string // "active" or "inactive"
	
	// Date range filters
	CreatedAfter        *int64 // Unix timestamp
	CreatedBefore       *int64 // Unix timestamp
	UpdatedAfter        *int64 // Unix timestamp
	UpdatedBefore       *int64 // Unix timestamp

	// Pagination
	Limit               int // Default 10, max 100
	Offset              int // Default 0

	// Sorting
	SortBy              string // "name", "created_at", "updated_at"
	SortOrder           string // "asc" or "desc"

	// Flags
	IncludeDeleted      bool // Include soft-deleted decisions
	IncludeInactive     bool // Include inactive decisions
}
