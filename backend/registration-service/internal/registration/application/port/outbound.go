package port

import (
	"context"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/enrollment"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
)

type CacheManager interface {
	Get(ctx context.Context, key string, dest interface{}) error
    Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
    Delete(ctx context.Context, key string) error
}

// AsyncExecutor runs fire-and-forget cache operations in bounded goroutines.
type AsyncExecutor interface {
	Do(parentCtx context.Context, op func(context.Context) error)
}

type ScheduleBitsetProvider interface {
	GetBitSetByClassIDs(ctx context.Context, classIDs []int32) (map[int32]*schedule.ScheduleBitset, error)
}

type SoftRuleEvaluator interface {
    EvaluateSoftRules(ctx context.Context, snap *enrollment.EnrollmentSnapshot) (enrollment.SoftRuleResult, error)
}