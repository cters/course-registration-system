package worker

import (
	"context"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"go.uber.org/zap"
)

type logWorker struct {
	logChan chan *entity.RegistrationLog
	logRepo repository.LogRepository
	logger  *zap.Logger
}

func NewLogWorker(repo repository.LogRepository, logger *zap.Logger, bufferSize int) *logWorker {
	return &logWorker{
		logChan: make(chan *entity.RegistrationLog, bufferSize),
		logRepo: repo,
		logger:  logger,
	}
}

// NewLogWorkerWithChannel reuses an externally managed channel so producers and
// consumer are guaranteed to communicate over the same queue.
func NewLogWorkerWithChannel(logChan chan *entity.RegistrationLog, repo repository.LogRepository, logger *zap.Logger) *logWorker {
	if logChan == nil {
		logChan = make(chan *entity.RegistrationLog, 10000)
	}

	return &logWorker{
		logChan: logChan,
		logRepo: repo,
		logger:  logger,
	}
}

func (w *logWorker) PublishLog(ctx context.Context, log *entity.RegistrationLog) error {
	select {
	case w.logChan <- log:
		return nil
	default:
		w.logger.Debug("Log channel full, dropping log", zap.Int32("reg_id", log.RegistrationID))
		return nil
	}
}

func (lw *logWorker) Start(ctx context.Context) {
	const batchSize = 10000
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	batch := make([]*entity.RegistrationLog, 0, batchSize)

	for {
		select {
		case <-ctx.Done():
			lw.flush(batch)
			return
		case log := <-lw.logChan:
			batch = append(batch, log)
			if len(batch) >= batchSize {
				lw.flush(batch)
				batch = make([]*entity.RegistrationLog, 0, batchSize)
			}
		case <-ticker.C:
			if len(batch) > 0 {
				lw.flush(batch)
				batch = make([]*entity.RegistrationLog, 0, batchSize)
			}
		}
	}
}

func (lw *logWorker) flush(batch []*entity.RegistrationLog) {
	if len(batch) == 0 {
		return
	}

	if err := lw.logRepo.CreateRegistrationLogsBatch(context.Background(), batch); err != nil {
		lw.logger.Error("Failed to flush logs", zap.Error(err))
	}
}
