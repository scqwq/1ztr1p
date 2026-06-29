package database

import (
	"context"
	"fmt"
	"time"

	redis "github.com/redis/go-redis/v9"
)

type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

type RedisFixedWindowRateLimiter struct {
	client *redis.Client
}

func NewRedisFixedWindowRateLimiter(client *redis.Client) *RedisFixedWindowRateLimiter {
	if client == nil {
		return nil
	}
	return &RedisFixedWindowRateLimiter{client: client}
}

func (l *RedisFixedWindowRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	if l == nil || l.client == nil {
		return true, nil
	}
	if key == "" || limit <= 0 || window <= 0 {
		return true, nil
	}

	fullKey := l.rateLimitKey(key, window)
	pipe := l.client.TxPipeline()
	incr := pipe.Incr(ctx, fullKey)
	pipe.ExpireNX(ctx, fullKey, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return false, fmt.Errorf("rate limit key %s: %w", fullKey, err)
	}

	return incr.Val() <= int64(limit), nil
}

func (l *RedisFixedWindowRateLimiter) rateLimitKey(key string, window time.Duration) string {
	return fmt.Sprintf("ratelimit:%s:%d", key, int(window.Seconds()))
}
