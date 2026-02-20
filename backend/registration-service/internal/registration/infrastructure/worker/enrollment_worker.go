package worker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	domainerrors "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/errors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"go.uber.org/zap"
)

type enrollmentWorker struct {
	enrollChan chan *repository.EnrollmentInput
	regisRepo repository.RegistrationRepository
	logPub port.LogPublisher
	logger *zap.Logger
	batchSize int
}

func NewEnrollmentWorker(
	enrollChan chan *repository.EnrollmentInput,
	regisRepo repository.RegistrationRepository,
	logPub port.LogPublisher,
	logger *zap.Logger,
	batchSize int) *enrollmentWorker {
    return &enrollmentWorker{
        enrollChan: enrollChan,
        regisRepo: regisRepo,
        logPub: logPub,
        logger: logger,
        batchSize: batchSize,
    }
}

func (ew *enrollmentWorker) PublishEnrollment(ctx context.Context, input *repository.EnrollmentInput) error {
    select {
    case ew.enrollChan <- input:
        return nil
	case <-ctx.Done():
		ew.logger.Warn("Failed to enqueue enrollment: context done", zap.String("student_id", input.StudentID))
        return ctx.Err()
    }
}

func (ew *enrollmentWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	batch := make([]*repository.EnrollmentInput, 0, ew.batchSize)

	for {
		select {
		case <-ctx.Done():
			ew.logger.Info("Enrollment worker shutting down, flushing remaining enrollments")
			ew.flush(ctx, batch)
			return

		case req := <-ew.enrollChan:
			batch = append(batch, req)
			if len(batch) >= ew.batchSize {
				ew.flush(ctx, batch)
				batch = make([]*repository.EnrollmentInput, 0, ew.batchSize)
			}
		case <-ticker.C:
			if len(batch) > 0 {
				ew.flush(ctx, batch)
				batch = make([]*repository.EnrollmentInput, 0, ew.batchSize)
			}
		}
	}
}

func (ew *enrollmentWorker) flush(ctx context.Context, batch []*repository.EnrollmentInput) {
	if len(batch) == 0 {
		return
	}

	for _, input := range batch {
		result, err := ew.regisRepo.Enroll(ctx, input)
		if err != nil {
			if errors.Is(err, domainerrors.ErrClassFull) {
				ew.logger.Warn("Class full, skipping enrollment",
					zap.String("student_id", input.StudentID),
					zap.Int32("class_id", input.ClassID),
				)
				continue
			}
			ew.logger.Error("Failed to enroll student",
				zap.Error(err),
				zap.String("student_id", input.StudentID),
				zap.Int32("class_id", input.ClassID),
			)
			continue
		}
		_ = ew.logPub.PublishLog(ctx, &entity.RegistrationLog{
			RegistrationID: result.RegistrationID,
			Action:         fmt.Sprintf("Enroll %s - Class %d", input.StudentID, input.ClassID),
		})
	}
}