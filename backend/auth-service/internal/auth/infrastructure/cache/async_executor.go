package cache

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type AsyncCacheExecutor struct {
	sem chan struct{} // Bounded to MaxCacheOps
	logger      *zap.Logger
	timeout    time.Duration
}

func NewAsyncExecutor(maxOps int, timeout time.Duration, logger *zap.Logger) *AsyncCacheExecutor {
	return &AsyncCacheExecutor{
		sem:    make(chan struct{}, maxOps),
		timeout: timeout,
		logger: logger,
	}
}

func (e *AsyncCacheExecutor) Do(parentCtx context.Context, op func(context.Context) error) {
	// PERF: Check if parent context already cancelled to avoid unnecessary goroutine spawn
	select {
	case <-parentCtx.Done():
		e.logger.Debug("parent context cancelled, skip async cache op")
		return
	default:
	}
	
	select {
	case e.sem <- struct{}{}:
		// Acquired semaphore, safe to spawn goroutine
		go func() {
			defer func() {
				<-e.sem // Release semaphore
				if r := recover(); r != nil {
					e.logger.Error("async cache op panic", zap.Any("panic", r))
				}
			}()
			
			// At high concurrency, excessive timeout increases tail latency
			ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
			defer cancel()
			
			if err := op(ctx); err != nil {
				e.logger.Debug("async cache op failed", zap.Error(err)) // Debug level to reduce log spam
			}
		}()
	default:
		// At high concurrency, cache will be warm from previous requests anyway
		e.logger.Debug("cache op queue full, skipping")
	}
}