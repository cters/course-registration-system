package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
)

type SemesterService interface {
	// Tạo học kỳ
	CreateSemester(ctx context.Context, req *dto.CreateSemesterReq) (*dto.CreateSemesterRes, error)

	// Liệt kê các học kỳ
	ListSemesters(ctx context.Context) (*dto.SemestersRes, error)

	// Lấy thông tin học kỳ theo ID
	GetSemesterByID(ctx context.Context, semesterID int32) (*dto.SemesterRes, error)
}

