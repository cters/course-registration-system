package service

import (
	"context"

	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
)


type (
	IClassService interface {
		GetClassById(ctx context.Context, classID int32) (codeResult int, output *httpDto.GetClassRes, err error)

		CreateClass(ctx context.Context, in *httpDto.CreateClassReq) (codeResult int, output *httpDto.CreateClassRes, err error)

		UpdateClass(ctx context.Context, in *httpDto.UpdateClassReq) (codeResult int, output *httpDto.UpdateClassRes, err error)

		DeleteClass(ctx context.Context, classID int32) (codeResult int, err error)

		GetClassesByCourse(ctx context.Context, courseID int32) (codeResult int, output []*httpDto.GetClassRes, err error)

		GetClassDetails(ctx context.Context, classID int32) (codeResult int, output *httpDto.ClassDetailsRes, err error)
	}
)
