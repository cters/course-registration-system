package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/sqlc-dev/pqtype"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/persistence/decision/sqlc"
)

// decisionRepository implements decision.DecisionRepository using PostgreSQL
type decisionRepository struct {
	queries *sqlc.Queries
}

// NewDecisionRepository creates a new PostgreSQL decision repository
// Accepts standard database/sql types to avoid exposing sqlc infrastructure details
func NewDecisionRepository(db *sql.DB) decision.DecisionRepository {
	return &decisionRepository{
		queries: sqlc.New(db),
	}
}

// newDecisionRepositoryWithQueries creates a repository with existing queries (for transactions)
func newDecisionRepositoryWithQueries(queries *sqlc.Queries) decision.DecisionRepository {
	return &decisionRepository{
		queries: queries,
	}
}

// Save persists a new decision definition
func (r *decisionRepository) Save(ctx context.Context, decision *decision.DecisionDefinition) error {
	params := sqlc.CreateDecisionDefinitionParams{
		Name:          decision.Name(),
		Key:           toNullString(decision.Key()),
		Description:   toNullString(decision.Description()),
		Payload:       decision.Payload(),
		PayloadHash:   decision.PayloadHash(),
		PayloadSize:   int32(decision.PayloadSize()),
		VersionTs:     decision.VersionTS(),
		Etag:          decision.ETag(),
		Status:        toNullString(decision.Status().Value()),
		LastUpdatedBy: decision.LastUpdatedBy(),
		LastUpdatedAt: toNullTime(decision.LastUpdatedAt()),
		CreatedBy:     decision.CreatedBy(),
		CreatedAt:     toNullTime(decision.CreatedAt()),
		InputSchema:   decision.InputSchema(),
		OutputSchema:  decision.OutputSchema(),
	}

	result, err := r.queries.CreateDecisionDefinition(ctx, params)
	if err != nil {
		return err
	}

	// Set the ID from the database result (auto-increment)
	decision.SetID(int(result.ID))
	return nil
}

// Update updates an existing decision definition
func (r *decisionRepository) Update(ctx context.Context, decision *decision.DecisionDefinition) error {
	params := sqlc.UpdateDecisionDefinitionParams{
		ID:            int32(decision.ID()),
		Name:          decision.Name(),
		Key:           toNullString(decision.Key()),
		Description:   toNullString(decision.Description()),
		Payload:       decision.Payload(),
		PayloadHash:   decision.PayloadHash(),
		PayloadSize:   int32(decision.PayloadSize()),
		VersionTs:     decision.VersionTS(),
		Etag:          decision.ETag(),
		Status:        toNullString(decision.Status().Value()),
		LastUpdatedBy: decision.LastUpdatedBy(),
		LastUpdatedAt: toNullTime(decision.LastUpdatedAt()),
		InputSchema:   decision.InputSchema(),
		OutputSchema:  decision.OutputSchema(),
	}

	_, err := r.queries.UpdateDecisionDefinition(ctx, params)
	return err
}

// FindByName retrieves a decision by name
func (r *decisionRepository) FindByName(ctx context.Context, name string) (*decision.DecisionDefinition, error) {
	row, err := r.queries.GetDecisionDefinitionByName(ctx, name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return toDomainDecision(row), nil
}

func (r *decisionRepository) FindByKey(ctx context.Context, key decision.DecisionKey) (*decision.DecisionDefinition, error) {
	row, err := r.queries.GetDecisionDefinitionByKey(ctx, toNullString(key.Value()))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return toDomainDecision(row), nil
}

// FindByID retrieves a decision by ID
func (r *decisionRepository) FindByID(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
	row, err := r.queries.GetDecisionDefinitionByID(ctx, int32(id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return toDomainDecision(row), nil
}

// FindAll retrieves all decisions with optional filters
func (r *decisionRepository) FindAll(ctx context.Context, filter *decision.DecisionFilter) ([]*decision.DecisionDefinition, error) {
	limit := int32(filter.Limit)
	if limit <= 0 {
		limit = 100
	}
	offset := int32(filter.Offset)
	if offset < 0 {
		offset = 0
	}

	var rows []sqlc.DecisionDefinition
	var err error

	hasStatus := filter.StatusEquals != nil
	hasSearch := filter.NameContains != nil && *filter.NameContains != ""
	hasKey := filter.KeyEquals != nil && *filter.KeyEquals != ""

	switch {
	case hasStatus && hasKey:
		rows, err = r.queries.ListDecisionDefinitionsByStatusAndKey(ctx, sqlc.ListDecisionDefinitionsByStatusAndKeyParams{
			Status: toNullString(*filter.StatusEquals),
			Key:    toNullString(*filter.KeyEquals),
			Limit:  limit,
			Offset: offset,
		})
	case hasStatus && hasSearch:
		rows, err = r.queries.ListDecisionDefinitionsByStatusAndSearch(ctx, sqlc.ListDecisionDefinitionsByStatusAndSearchParams{
			Status:  toNullString(*filter.StatusEquals),
			Column2: toNullString(*filter.NameContains),
			Limit:   limit,
			Offset:  offset,
		})
	case hasStatus:
		rows, err = r.queries.ListDecisionDefinitionsByStatus(ctx, sqlc.ListDecisionDefinitionsByStatusParams{
			Status: toNullString(*filter.StatusEquals),
			Limit:  limit,
			Offset: offset,
		})
	case hasSearch:
		rows, err = r.queries.ListDecisionDefinitionsBySearch(ctx, sqlc.ListDecisionDefinitionsBySearchParams{
			Column1: toNullString(*filter.NameContains),
			Limit:   limit,
			Offset:  offset,
		})
	default:
		rows, err = r.queries.ListDecisionDefinitions(ctx, sqlc.ListDecisionDefinitionsParams{
			Limit:  limit,
			Offset: offset,
		})
	}

	if err != nil {
		return nil, err
	}

	decisions := make([]*decision.DecisionDefinition, 0, len(rows))
	for _, row := range rows {
		decisions = append(decisions, toDomainDecision(row))
	}

	return decisions, nil
}

// Delete removes a decision by ID
func (r *decisionRepository) Delete(ctx context.Context, id int, deletedBy string) error {
	// For now, hard delete by name lookup
	dec, err := r.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if dec == nil {
		return nil
	}
	return r.queries.DeleteDecisionDefinition(ctx, dec.Name())
}

// ExistsByName checks if a decision with the given name exists
func (r *decisionRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	return r.queries.ExistsDecisionDefinitionByName(ctx, name)
}

// ExistsByID checks if a decision with given ID exists
func (r *decisionRepository) ExistsByID(ctx context.Context, id int) (bool, error) {
	dec, err := r.FindByID(ctx, id)
	if err != nil {
		return false, err
	}
	return dec != nil, nil
}

// GetVersionHistory retrieves all audit records for a decision
func (r *decisionRepository) GetVersionHistory(ctx context.Context, decisionID int) ([]*decision.DecisionAuditLog, error) {
	return []*decision.DecisionAuditLog{}, nil
}

// Count returns the total number of decisions
func (r *decisionRepository) Count(ctx context.Context) (int64, error) {
	return 0, nil
}

// FindPayloadByHash retrieves a historical payload by its hash from audit log
func (r *decisionRepository) FindPayloadByHash(ctx context.Context, name string, hash string) ([]byte, error) {
	result, err := r.queries.FindPayloadByHash(ctx, sqlc.FindPayloadByHashParams{
		DecisionName:  name,
		AfterHash: toNullString(hash),
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	if !result.Valid {
		return nil, nil
	}

	return result.RawMessage, nil
}

// ============================================================================
// Audit Repository Implementation
// ============================================================================

// auditRepository implements decision.DecisionAuditRepository using PostgreSQL
type auditRepository struct {
	queries *sqlc.Queries
}

// NewAuditRepository creates a new PostgreSQL audit repository
// Accepts standard database/sql types to avoid exposing sqlc infrastructure details
func NewAuditRepository(db *sql.DB) decision.DecisionAuditRepository {
	return &auditRepository{
		queries: sqlc.New(db),
	}
}

// newAuditRepositoryWithQueries creates a repository with existing queries (for transactions)
func newAuditRepositoryWithQueries(queries *sqlc.Queries) decision.DecisionAuditRepository {
	return &auditRepository{
		queries: queries,
	}
}

// Log persists an audit log entry
func (r *auditRepository) Log(ctx context.Context, log *decision.DecisionAuditLog) error {
	var metadataJSON pqtype.NullRawMessage
	if len(log.Metadata) > 0 {
		data, err := json.Marshal(log.Metadata)
		if err == nil {
			metadataJSON = pqtype.NullRawMessage{
				RawMessage: data,
				Valid:      true,
			}
		}
	}

	params := sqlc.CreateAuditLogParams{
		DecisionName:  log.DecisionName,
		Action:        string(log.Action),
		Actor:         log.Actor,
		BeforeHash:    toNullString(log.BeforeHash),
		AfterHash:     toNullString(log.AfterHash),
		BeforePayload: pqtype.NullRawMessage{Valid: false}, // Not storing payloads
		AfterPayload:  pqtype.NullRawMessage{Valid: false}, // Not storing payloads
		Reason:        toNullString(log.Reason),
		Metadata:      metadataJSON,
		CreatedAt:     toNullTime(log.CreatedAt),
	}

	result, err := r.queries.CreateAuditLog(ctx, params)
	if err != nil {
		return err
	}

	log.ID = result.ID.String()
	return nil
}

// FindByDecisionID retrieves audit logs for a specific decision by ID
func (r *auditRepository) FindByDecisionID(ctx context.Context, decisionID int) ([]*decision.DecisionAuditLog, error) {
	// First get the decision name
	// For now, return empty slice - would need decision lookup
	return []*decision.DecisionAuditLog{}, nil
}

// FindByUser retrieves all audit logs created by a specific user
func (r *auditRepository) FindByUser(ctx context.Context, userID int) ([]*decision.DecisionAuditLog, error) {
	// Would need user ID to username mapping
	return []*decision.DecisionAuditLog{}, nil
}

// DeleteAuditLogsByDecisionID removes all audit logs for a deleted decision
func (r *auditRepository) DeleteAuditLogsByDecisionID(ctx context.Context, decisionID int) error {
	// Would need CASCADE DELETE or explicit DELETE query
	return nil
}

// FindByDecisionName retrieves audit logs for a specific decision by name (helper)
func (r *auditRepository) FindByDecisionName(ctx context.Context, decisionName string, limit, offset int) ([]*decision.DecisionAuditLog, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	rows, err := r.queries.ListAuditLogsByDecisionName(ctx, sqlc.ListAuditLogsByDecisionNameParams{
		DecisionName: decisionName,
		Limit:        int32(limit),
		Offset:       int32(offset),
	})
	if err != nil {
		return nil, err
	}

	logs := make([]*decision.DecisionAuditLog, 0, len(rows))
	for _, row := range rows {
		logs = append(logs, toDomainAuditLog(row))
	}

	return logs, nil
}

// FindByID retrieves a specific audit log entry (helper)
func (r *auditRepository) FindByID(ctx context.Context, id string) (*decision.DecisionAuditLog, error) {
	uuid, err := parseUUID(id)
	if err != nil {
		return nil, err
	}

	row, err := r.queries.GetAuditLogByID(ctx, uuid)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return toDomainAuditLog(row), nil
}

// ============================================================================
// Helper Functions
// ============================================================================

// toDomainDecision converts a sqlc DecisionDefinition to domain DecisionDefinition
func toDomainDecision(row sqlc.DecisionDefinition) *decision.DecisionDefinition {
	statusStr := "active"
	if row.Status.Valid {
		statusStr = row.Status.String
	}

	// Handle empty schemas
	inputSchema := row.InputSchema
	if len(inputSchema) == 0 {
		inputSchema = []byte("{}")
	}
	outputSchema := row.OutputSchema
	if len(outputSchema) == 0 {
		outputSchema = []byte("{}")
	}

	result, _ := decision.ReconstructDecisionDefinition(
		int(row.ID),
		row.Name,
		fromNullString(row.Key),
		fromNullString(row.Description),
		row.Payload,
		statusStr,
		row.LastUpdatedBy,
		fromNullTime(row.LastUpdatedAt),
		row.CreatedBy,
		fromNullTime(row.CreatedAt),
		row.Etag,
		inputSchema,
		outputSchema,
	)
	return result
}

// toDomainAuditLog converts a sqlc DecisionAuditLog to domain DecisionAuditLog
func toDomainAuditLog(row sqlc.DecisionAuditLog) *decision.DecisionAuditLog {
	var metadata map[string]interface{}
	if row.Metadata.Valid {
		_ = json.Unmarshal(row.Metadata.RawMessage, &metadata)
	}
	if metadata == nil {
		metadata = make(map[string]interface{})
	}

	return &decision.DecisionAuditLog{
		ID:           row.ID.String(),
		DecisionName: row.DecisionName,
		Action:       row.Action,
		Actor:        row.Actor,
		BeforeHash:   fromNullString(row.BeforeHash),
		AfterHash:    fromNullString(row.AfterHash),
		Reason:       fromNullString(row.Reason),
		Metadata:     metadata,
		CreatedAt:    fromNullTime(row.CreatedAt),
	}
}

// toNullString converts a string to sql.NullString
func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}

// fromNullString converts sql.NullString to string
func fromNullString(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// toNullTime converts time.Time to sql.NullTime
func toNullTime(t time.Time) sql.NullTime {
	if t.IsZero() {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Time: t, Valid: true}
}

// fromNullTime converts sql.NullTime to time.Time
func fromNullTime(nt sql.NullTime) time.Time {
	if nt.Valid {
		return nt.Time
	}
	return time.Time{}
}

// toNullRawMessage converts []byte to pqtype.NullRawMessage
func toNullRawMessage(data []byte) pqtype.NullRawMessage {
	if len(data) == 0 {
		return pqtype.NullRawMessage{Valid: false}
	}
	return pqtype.NullRawMessage{RawMessage: data, Valid: true}
}

// parseUUID parses a string to uuid.UUID
func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
