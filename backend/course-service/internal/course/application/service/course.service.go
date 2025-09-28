package service

import (
	"context"

	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/course-service/internal/course/controller/dto"
)

type (
	ICourseAdmin interface {

		CreateCourse(ctx context.Context, in *httpDto.CreateCourseReq) (codeResult int,  err error)

		UpdateCourse(ctx context.Context, in *httpDto.UpdateCourseReq) (codeResult int, output *httpDto.UpdateCourseRes, err error)

		DeleteCourse(ctx context.Context, courseID int32) (codeResult int, err error)
	}

	ICourseInfo interface {
		
		GetCourseById(ctx context.Context, courseID int32) (codeResult int, out *httpDto.GetCourseByIdRes, err error)

		GetFullCourseInfoById(ctx context.Context, courseID int32) (codeResult int, out *httpDto.GetFullCourseInfoByIdRes, err error)

		GetCourseBySubjectIdAndTerm(ctx context.Context, subjectID string, term string) (codeResult int, out *httpDto.Courses, err error)

		SearchSubjectsByCode(ctx context.Context, subjectCode string) (int, []*httpDto.Subject, error)
	}
)