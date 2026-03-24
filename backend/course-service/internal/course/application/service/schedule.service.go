package service

import (
	"context"

	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
)

type IScheduleService interface {
	// Định nghĩa các phương thức liên quan đến lịch học ở đây
	GetSchedulesByClassIDs(ctx context.Context, classIDs []int32) (output *httpDto.GetSchedulesRes, err error)

	GetSchedulesByStudentIdAndPeriodId(ctx context.Context, studentID string, periodID int32) (output *httpDto.GetSchedulesRes, err error)
}
