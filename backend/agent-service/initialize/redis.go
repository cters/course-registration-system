package initialize

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func NewRedisClient(ctx context.Context, cfg Config, logger *zap.Logger) (*redis.Client, error) {
	addr := fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort)

	// client := redis.NewClient(&redis.Options{
	// 	Addr:     addr,
	// 	Password: cfg.RedisPassword,
	// 	DB:       cfg.RedisDB,
	// })

	client := redis.NewFailoverClient(&redis.FailoverOptions{
		MasterName:       "mymaster",     // Name of the Redis master
		SentinelAddrs:    []string{addr}, // Sentinel addresses
		Password:         cfg.RedisPassword,
		SentinelPassword: cfg.RedisPassword, // Sentinel password if required
		DB:               cfg.RedisDB,
		PoolSize:         1000,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping %s: %w", addr, err)
	}

	logger.Info("Redis connected", zap.String("addr", addr))
	return client, nil
}
