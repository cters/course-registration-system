package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
)

type RegistrationService interface {
	CheckUserRegisteredCourse(ctx context.Context, courseId int32, studentId int32) (int, error)
	Enroll(ctx context.Context, studentId int32, regisReq *dto.RegisterCourseReq) (int, error)
	Withdraw(ctx context.Context, courseId int32, studentId int32) (int, error)

	ChangeCourse(ctx context.Context, courseID int32, studentId int32, changeReq *dto.ChangeCourseReq) (int, error)
	CheckCanChangeCourse(ctx context.Context, courseID int32, studentId int32, changeReq *dto.ChangeCourseReq) (int, error)

	GetRegistrationsByStudentId(ctx context.Context, studentID int32) ([]*dto.RegistrationRes, error)
}
