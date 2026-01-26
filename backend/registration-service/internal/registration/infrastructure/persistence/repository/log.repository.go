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
	writeDB      *sql.DB
	readDB       *sql.DB
	writeQueries *sqlc.Queries
	readQueries  *sqlc.Queries
}

// CreateRegistrationLog implements [repository.LogRepository].
func (l *logRepository) CreateRegistrationLog(ctx context.Context, log *entity.RegistrationLog) (*entity.RegistrationLog, error) {
	params := sqlc.CreateRegistrationLogParams{
		RegistrationID: log.RegistrationID,
		Action:         log.Action,
	}

	result, err := l.writeQueries.CreateRegistrationLog(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("failed to create registration log: %w", err)
	}

	return &entity.RegistrationLog{
		LogID:          result.LogID,
		RegistrationID: result.RegistrationID,
		Action:         result.Action,
	}, nil
}

// CreateRegistrationLogsBatch implements [repository.LogRepository].
func (l *logRepository) CreateRegistrationLogsBatch(ctx context.Context, logs []*entity.RegistrationLog) error {
	if len(logs) == 0 {
		return nil
	}

	// Insert logs one by one in the same goroutine
	// In production, consider using transaction or batch API if available
	for _, log := range logs {
		params := sqlc.CreateRegistrationLogParams{
			RegistrationID: log.RegistrationID,
			Action:         log.Action,
		}

		_, err := l.writeQueries.CreateRegistrationLog(ctx, params)
		if err != nil {
			return fmt.Errorf("failed to create registration log in batch: %w", err)
		}
	}
	return nil
}

// DeleteRegistrationLogsByRegistrationID implements [repository.LogRepository].
func (l *logRepository) DeleteRegistrationLogsByRegistrationID(ctx context.Context, registrationID int32) error {
	err := l.writeQueries.DeleteRegistrationLogsByRegistrationID(ctx, registrationID)
	if err != nil {
		return fmt.Errorf("failed to delete registration logs by registration ID: %w", err)
	}
	return nil
}

func NewLogRepository(writeDB, readDB *sql.DB) repository.LogRepository {
	return &logRepository{
		writeDB:      writeDB,
		readDB:       readDB,
		writeQueries: sqlc.New(writeDB),
		readQueries:  sqlc.New(readDB),
	}
}
