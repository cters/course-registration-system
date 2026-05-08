package worker

import (
	"context"
	"database/sql"
	"time"

	"go.uber.org/zap"
)

// StartViewRefreshWorker starts a background goroutine to refresh the materialized view
// periodically. By default, it schedules the refresh at every midnight.
func StartViewRefreshWorker(ctx context.Context, ds *sql.DB, logger *zap.Logger) {
	go func() {
		logger.Info("Starting materialized view refresh worker")

		for {
			now := time.Now()
			next := nextMidnight(now)
			sleepDuration := next.Sub(now)

			logger.Info("Next materialized view refresh scheduled",
				zap.Time("next_refresh_at", next),
				zap.Duration("sleep_duration", sleepDuration),
			)

			select {
			case <-ctx.Done():
				logger.Info("View refresh worker gracefully stopped")
				return
			case <-time.After(sleepDuration):
				logger.Info("Refreshing mv_user_rule_facts starting...")
				
				start := time.Now()
				// Run the function we created in schema
				_, err := ds.ExecContext(ctx, "SELECT refresh_mv_user_rule_facts();")
				if err != nil {
					logger.Error("Failed to refresh mv_user_rule_facts", zap.Error(err))
				} else {
					logger.Info("Successfully refreshed mv_user_rule_facts",
						zap.Duration("duration", time.Since(start)),
					)
				}
			}
		}
	}()
}

// nextMidnight calculates the exact time of the upcoming midnight (00:00:00)
func nextMidnight(t time.Time) time.Time {
	// Add 1 day to current time and reset hours, minutes, seconds, nanoseconds to 0
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
}