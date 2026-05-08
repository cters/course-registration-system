package service

import (
	"context"

	appdto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/application/service/dto"
	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
)

type (
	ICourseAdmin interface {
		CreateCourse(ctx context.Context, in *httpDto.CreateCourseReq) (output *httpDto.CreateCourseRes, err error)

		UpdateCourse(ctx context.Context, in *httpDto.UpdateCourseReq) (output *httpDto.UpdateCourseRes, err error)

		DeleteCourse(ctx context.Context, courseID int32) (err error)
		WarmUpSubjectRuleFacts(ctx context.Context) error
	}

	ICourseInfo interface {
		GetCourseById(ctx context.Context, courseID int32) (out *appdto.Course, err error)

		GetFullCourseInfoById(ctx context.Context, courseID int32) (out *appdto.FullCourseInfo, err error)

		GetCourseBySubjectIdAndSemesterId(ctx context.Context, subjectID string, semesterID int32) (out *appdto.SearchCoursesBySubjectCodeAppDTOs, err error)

		SearchSubjectsByCode(ctx context.Context, subjectCode string) ([]*appdto.Subject, error)
	}
)
