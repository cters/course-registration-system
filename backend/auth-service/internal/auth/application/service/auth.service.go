package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/domain/entity"
	httpDto "gitlab.com/dacn9315724/course-registration-ddd/backend/auth-service/internal/auth/controller/dto"
)

type AuthService interface {
	Login(ctx context.Context, login *httpDto.UserLoginReq) (*httpDto.UserLoginRes, error)
	Logout(ctx context.Context, token string) error
	CreateAccount(ctx context.Context, account *httpDto.CreateAccountReq) (*httpDto.CreateAccountRes, error)
	GetUserById(ctx context.Context, userID int32) (*httpDto.GetUserByIdRes, error)
	Me(ctx context.Context, token string) (*httpDto.MeRes, error)
	GetStudentEnrollmentFacts(ctx context.Context, studentID string) (*entity.StudentEnrollmentFacts, error)
	WarmUpStudentEnrollmentFacts(ctx context.Context) error
}