package service

import (
	"context"

	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
)

type (
	IClassService interface {
		GetClassById(ctx context.Context, classID int32) (output *httpDto.GetClassRes, err error)

		CreateClass(ctx context.Context, in *httpDto.CreateClassReq) (output *httpDto.CreateClassRes, err error)

		UpdateClass(ctx context.Context, in *httpDto.UpdateClassReq) (output *httpDto.UpdateClassRes, err error)

		DeleteClass(ctx context.Context, classID int32) (err error)

		GetClassesByCourseID(ctx context.Context, courseID int32) (output []*httpDto.GetClassRes, err error)

		GetClassDetails(ctx context.Context, classID int32) (output *httpDto.ClassDetailsRes, err error)

		ValidateClassAvailabilityAndGetVersion(ctx context.Context, newClassID int32, registeredClassIDs []int32, hasSchedules bool) (isAvailable bool, version int32, err error)

		UpdateClassAddOneEnrollment(ctx context.Context, classID int32) (err error)

		UpdateClassRemoveOneEnrollment(ctx context.Context, classID int32) (err error)

		GetClassFact(ctx context.Context, classID int32) (output *httpDto.ClassFactRes, err error)
	}
)
