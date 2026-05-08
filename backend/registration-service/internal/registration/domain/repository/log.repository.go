package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
)

type LogRepository interface {
	CreateRegistrationLog(ctx context.Context, log *entity.RegistrationLog) (*entity.RegistrationLog, error)

	CreateRegistrationLogsBatch(ctx context.Context, logs []*entity.RegistrationLog) error

	DeleteRegistrationLogsByRegistrationID(ctx context.Context, registrationID int32) error
}