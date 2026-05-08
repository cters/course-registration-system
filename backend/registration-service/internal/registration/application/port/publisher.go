package port

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
)

type LogPublisher interface {
    PublishLog(ctx context.Context, log *entity.RegistrationLog) error
}

// EnrollmentPublisher định nghĩa hợp đồng để đưa request vào hàng đợi xử lý batch
type EnrollmentPublisher interface {
    PublishEnrollment(ctx context.Context, input *repository.EnrollmentInput) error
}