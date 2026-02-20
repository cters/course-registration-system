package repository

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
)

type ScheduleProvider interface {
    GetSchedulesByClassIDs(ctx context.Context, classIDs []int32) ([]*course.Schedule, error)
}