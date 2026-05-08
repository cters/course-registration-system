package postgres

import (
	"context"
	"database/sql"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/persistence/decision/sqlc"
)

// ============================================================================
// Unit of Work Implementation
// ============================================================================

// unitOfWork implements port.UnitOfWork for PostgreSQL
type unitOfWork struct {
	writeDB *sql.DB
	readDB  *sql.DB
}

// NewUnitOfWork creates a new PostgreSQL unit of work with separate read and write connections
func NewUnitOfWork(writeDB, readDB *sql.DB) port.UnitOfWork {
	return &unitOfWork{
		writeDB: writeDB,
		readDB:  readDB,
	}
}

// Begin starts a new transaction using the write database connection
func (u *unitOfWork) Begin(ctx context.Context) (port.Transaction, error) {
	tx, err := u.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	return newTransaction(tx), nil
}

// ReadDB returns the read database connection for read-only queries
func (u *unitOfWork) ReadDB() *sql.DB {
	return u.readDB
}

// WriteDB returns the write database connection
func (u *unitOfWork) WriteDB() *sql.DB {
	return u.writeDB
}

// ============================================================================
// Transaction Implementation
// ============================================================================

// transaction implements port.Transaction for PostgreSQL
type transaction struct {
	tx              *sql.Tx
	queries         *sqlc.Queries
	decisionRepo    decision.DecisionRepository
	auditRepo       decision.DecisionAuditRepository
	committed       bool
	rolledBack      bool
}

// newTransaction creates a new transaction wrapper
func newTransaction(tx *sql.Tx) *transaction {
	queries := sqlc.New(tx)
	return &transaction{
		tx:        tx,
		queries:   queries,
		decisionRepo:  &decisionRepositoryWithQueries{queries: queries},
		auditRepo: &auditRepositoryWithQueries{queries: queries},
	}
}

// Commit commits the transaction
func (t *transaction) Commit() error {
	if t.committed || t.rolledBack {
		return nil
	}
	t.committed = true
	return t.tx.Commit()
}

// Rollback rolls back the transaction
func (t *transaction) Rollback() error {
	if t.committed || t.rolledBack {
		return nil
	}
	t.rolledBack = true
	return t.tx.Rollback()
}

// DecisionRepository returns the decision repository within this transaction
func (t *transaction) DecisionRepository() decision.DecisionRepository {
	return t.decisionRepo
}

// AuditRepository returns the audit repository within this transaction
func (t *transaction) AuditRepository() decision.DecisionAuditRepository {
	return t.auditRepo
}

// ============================================================================
// Transaction-specific Repository Implementations
// ============================================================================

// decisionRepositoryWithQueries provides a decision repository using transaction queries
type decisionRepositoryWithQueries struct {
	queries *sqlc.Queries
}

func (r *decisionRepositoryWithQueries) Save(ctx context.Context, decision *decision.DecisionDefinition) error {
	return newDecisionRepositoryWithQueries(r.queries).Save(ctx, decision)
}

func (r *decisionRepositoryWithQueries) Update(ctx context.Context, decision *decision.DecisionDefinition) error {
	return newDecisionRepositoryWithQueries(r.queries).Update(ctx, decision)
}

func (r *decisionRepositoryWithQueries) FindByName(ctx context.Context, name string) (*decision.DecisionDefinition, error) {
	return newDecisionRepositoryWithQueries(r.queries).FindByName(ctx, name)
}

func (r *decisionRepositoryWithQueries) FindByID(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
	return newDecisionRepositoryWithQueries(r.queries).FindByID(ctx, id)
}

func (r *decisionRepositoryWithQueries) FindByKey(ctx context.Context, key decision.DecisionKey) (*decision.DecisionDefinition, error) {
	return newDecisionRepositoryWithQueries(r.queries).FindByKey(ctx, key)
}

func (r *decisionRepositoryWithQueries) FindAll(ctx context.Context, filter *decision.DecisionFilter) ([]*decision.DecisionDefinition, error) {
	return newDecisionRepositoryWithQueries(r.queries).FindAll(ctx, filter)
}

func (r *decisionRepositoryWithQueries) Delete(ctx context.Context, id int, deletedBy string) error {
	return newDecisionRepositoryWithQueries(r.queries).Delete(ctx, id, deletedBy)
}

func (r *decisionRepositoryWithQueries) ExistsByName(ctx context.Context, name string) (bool, error) {
	return newDecisionRepositoryWithQueries(r.queries).ExistsByName(ctx, name)
}

func (r *decisionRepositoryWithQueries) ExistsByID(ctx context.Context, id int) (bool, error) {
	return newDecisionRepositoryWithQueries(r.queries).ExistsByID(ctx, id)
}

func (r *decisionRepositoryWithQueries) GetVersionHistory(ctx context.Context, decisionID int) ([]*decision.DecisionAuditLog, error) {
	return newDecisionRepositoryWithQueries(r.queries).GetVersionHistory(ctx, decisionID)
}

func (r *decisionRepositoryWithQueries) Count(ctx context.Context) (int64, error) {
	return newDecisionRepositoryWithQueries(r.queries).Count(ctx)
}

// auditRepositoryWithQueries provides an audit repository using transaction queries
type auditRepositoryWithQueries struct {
	queries *sqlc.Queries
}

func (r *auditRepositoryWithQueries) Log(ctx context.Context, log *decision.DecisionAuditLog) error {
	return newAuditRepository(r.queries).Log(ctx, log)
}

func (r *auditRepositoryWithQueries) FindByDecisionID(ctx context.Context, decisionID int) ([]*decision.DecisionAuditLog, error) {
	return newAuditRepository(r.queries).FindByDecisionID(ctx, decisionID)
}

func (r *auditRepositoryWithQueries) FindByUser(ctx context.Context, userID int) ([]*decision.DecisionAuditLog, error) {
	return newAuditRepository(r.queries).FindByUser(ctx, userID)
}

func (r *auditRepositoryWithQueries) DeleteAuditLogsByDecisionID(ctx context.Context, decisionID int) error {
	return newAuditRepository(r.queries).DeleteAuditLogsByDecisionID(ctx, decisionID)
}

// Helper functions to create repositories from queries
func newDecisionRepository(queries *sqlc.Queries) decision.DecisionRepository {
	return &decisionRepository{queries: queries}
}

func newAuditRepository(queries *sqlc.Queries) decision.DecisionAuditRepository {
	return &auditRepository{queries: queries}
}
