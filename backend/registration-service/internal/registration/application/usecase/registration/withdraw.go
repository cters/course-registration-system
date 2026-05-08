package registration

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type WithdrawUsecase struct {
	cacheService  service.CacheService
	asyncExecutor port.AsyncExecutor
	logger        *zap.Logger
	regisRepo     repository.RegistrationRepository
	logChan       chan *entity.RegistrationLog
}

func NewWithdrawUsecase(
	regisRepo repository.RegistrationRepository,
	cacheService service.CacheService,
	asyncExecutor port.AsyncExecutor,
	logger *zap.Logger,
	logChan chan *entity.RegistrationLog,
) *WithdrawUsecase {
	return &WithdrawUsecase{
		regisRepo:     regisRepo,
		cacheService:  cacheService,
		asyncExecutor: asyncExecutor,
		logger:        logger,
		logChan:       logChan,
	}
}

func (w *WithdrawUsecase) Execute(ctx context.Context, classID int32, studentID string) error {
	reg, err := w.regisRepo.FindByStudentIDAndClassID(ctx, classID, studentID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get registration: %w", err))
	}
	if reg == nil {
		return response.NewNotFoundError("registration")
	}
	if reg.RegistrationStatus == valueobject.StatusCanceled {
		return response.NewConflictError("registration already canceled")
	}

	// Get class facts via cache (1-hour TTL, avoids gRPC call on hot path)
	classResp, err := w.cacheService.GetClassFact(ctx, classID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get class fact: %w", err))
	}

	err = w.regisRepo.Withdraw(ctx, &repository.WithdrawInput{
		RegistrationID: reg.RegistrationID,
		StudentID:      reg.StudentID,
		ClassID:        classID,
		SemesterID:     reg.SemesterID,
		SubjectCredits: int32(classResp.SubjectCredits),
	})
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("withdraw failed: %w", err))
	}

	// Release slot in Redis (fire-and-forget, non-blocking)
	if releaseErr := w.cacheService.ReleaseSlot(ctx, classID); releaseErr != nil {
		w.logger.Warn("Failed to release slot in cache", zap.Int32("class_id", classID), zap.Error(releaseErr))
	}

	// Remove from enrolled set synchronously so re-enrollment gatekeeper is correct.
	if removeErr := w.cacheService.RemoveEnrolled(ctx, studentID, reg.PeriodID, classID); removeErr != nil {
		w.logger.Warn("Failed to remove from enrolled set", zap.Int32("class_id", classID), zap.Error(removeErr))
	}

	// Write-through: filter out withdrawn class from registration cache.
	w.asyncExecutor.Do(ctx, func(asyncCtx context.Context) error {
		// Read current list (cache hit or DB fallback), filter out withdrawn class, write back.
		regs, fetchErr := w.cacheService.GetStudentRegistrations(asyncCtx, studentID, reg.PeriodID)
		if fetchErr == nil {
			filtered := make([]*entity.Registration, 0, len(regs))
			for _, r := range regs {
				if r.ClassID != classID {
					filtered = append(filtered, r)
				}
			}
			_ = w.cacheService.WriteStudentRegistrations(asyncCtx, studentID, reg.PeriodID, filtered)
		} else {
			_ = w.cacheService.InvalidateStudentRegistrations(asyncCtx, studentID, reg.PeriodID)
		}
		return w.cacheService.InvalidateClassFact(asyncCtx, classID)
	})

	select {
	case w.logChan <- &entity.RegistrationLog{
		RegistrationID: reg.RegistrationID,
		Action:         fmt.Sprintf("Withdraw %s - Class %d", studentID, classID),
	}:
	default:
		w.logger.Debug("Log channel full, dropping withdraw log", zap.Int32("registration_id", reg.RegistrationID))
	}
	return nil
}
