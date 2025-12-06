package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/persistence/sqlc"
)

type logRepository struct {
	db      *sql.DB
	queries *sqlc.Queries
}

// CreateRegistrationLog implements [repository.LogRepository].
func (l *logRepository) CreateRegistrationLog(ctx context.Context, log *entity.RegistrationLog) (*entity.RegistrationLog, error) {
	params := sqlc.CreateRegistrationLogParams{
		RegistrationID: log.RegistrationID,
		Action:         log.Action,
	}

	result, err := l.queries.CreateRegistrationLog(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create registration log: %w", err)
	}

	return &entity.RegistrationLog{
		LogID:          result.LogID,
		RegistrationID: result.RegistrationID,
		Action:         result.Action,
	}, nil
}

// DeleteRegistrationLogsByRegistrationID implements [repository.LogRepository].
func (l *logRepository) DeleteRegistrationLogsByRegistrationID(ctx context.Context, registrationID int32) error {
	err := l.queries.DeleteRegistrationLogsByRegistrationID(ctx, registrationID)
	if err != nil {
		return fmt.Errorf("failed to delete registration logs by registration ID: %w", err)
	}
	return nil
}

func NewLogRepository(db *sql.DB) repository.LogRepository {
	return &logRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}
