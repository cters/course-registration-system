package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/domain/entity"
)

type ScheduleRepository interface {
	GetSchedulesByClassIDs(ctx context.Context, classIDs []int32) (*[]entity.Schedule, error)
}
