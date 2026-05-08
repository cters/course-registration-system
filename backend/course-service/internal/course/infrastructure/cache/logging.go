package cache

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func LogCacheError(logger *zap.Logger, op string, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, redis.Nil) {
		logger.Debug("cache miss", zap.String("op", op))
	} else if errors.Is(err, context.DeadlineExceeded) {
		logger.Warn("cache timeout", zap.String("op", op))
	} else {
		logger.Warn("cache error", zap.String("op", op), zap.Error(err))
	}
}
