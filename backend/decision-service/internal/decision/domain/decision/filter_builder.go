package decision

// ==============================
// Specifications (Query Builders)
// ==============================
//
// Provides fluent interface for building complex filters.
// Builder pattern for readable, chainable filter construction.
// Following DDD: query builders support the domain's query capabilities.

// DecisionFilterBuilder provides a fluent interface for building complex filters
// Builder pattern for readable, chainable filter construction
type DecisionFilterBuilder struct {
	filter *DecisionFilter
}

// NewDecisionFilterBuilder creates a new filter builder
func NewDecisionFilterBuilder() *DecisionFilterBuilder {
	return &DecisionFilterBuilder{
		filter: &DecisionFilter{
			Limit:      10,
			SortOrder:  "desc",
			SortBy:     "updated_at",
		},
	}
}

// WithNameContains adds a name filter
func (b *DecisionFilterBuilder) WithNameContains(name string) *DecisionFilterBuilder {
	b.filter.NameContains = &name
	return b
}

// WithCreatedBy filters by creator user
func (b *DecisionFilterBuilder) WithCreatedBy(userID string) *DecisionFilterBuilder {
	b.filter.CreatedByUser = &userID
	return b
}

// WithStatus filters by status (active/inactive)
func (b *DecisionFilterBuilder) WithStatus(status string) *DecisionFilterBuilder {
	b.filter.StatusEquals = &status
	return b
}

// WithPagination sets limit and offset
func (b *DecisionFilterBuilder) WithPagination(limit int, offset int) *DecisionFilterBuilder {
	b.filter.Limit = limit
	b.filter.Offset = offset
	return b
}

// WithSorting sets sort field and order
func (b *DecisionFilterBuilder) WithSorting(field string, order string) *DecisionFilterBuilder {
	b.filter.SortBy = field
	b.filter.SortOrder = order
	return b
}

// IncludeDeleted includes soft-deleted decisions
func (b *DecisionFilterBuilder) IncludeDeleted(include bool) *DecisionFilterBuilder {
	b.filter.IncludeDeleted = include
	return b
}

// Build returns the constructed filter
func (b *DecisionFilterBuilder) Build() *DecisionFilter {
	return b.filter
}
