package service

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
)

type RegistrationPeriodService interface {
	// Lấy hết danh sách đợt đăng ký với hỗ trợ lọc và phân trang
	GetRegistrationPeriodsWithFilter(ctx context.Context, filter *dto.GetRegistrationPeriodsFilterReq) (*dto.PaginatedRegistrationPeriodsRes, error)

	// Lấy hết danh sách đợt đăng ký, optionally filtered by active status (deprecated, use GetRegistrationPeriodsWithFilter)
	GetRegistrationPeriods(ctx context.Context, isActive *bool) ([]*dto.RegistrationPeriodsRes, error)

	// Tạo đợt đăng ký
	CreateRegistrationPeriod(ctx context.Context, req *dto.CreateRegistrationPeriodReq) (*dto.RegistrationPeriodsRes, error)

    // Mở đợt đăng ký
    OpenRegistrationPeriod(ctx context.Context, periodID int32) error

	// Đóng đợt đăng ký
	CloseRegistrationPeriod(ctx context.Context, periodID int32) error

	// Lấy đợt đăng ký theo ID
	GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error)
}