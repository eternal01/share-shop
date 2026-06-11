// Package ratelimitinfra 收拢 gateway 的 Redis 限流器实现。
package ratelimitinfra

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// RedisRateLimiter 简单的固定窗口计数器限流器（INCR + EXPIRE）。
//
// dev 模式 client=nil 时 Allow 永远返 true（不阻塞业务）。
type RedisRateLimiter struct {
	client *goredis.Client
}

// NewRedisRateLimiter 构造 RedisRateLimiter。
func NewRedisRateLimiter(client *goredis.Client) *RedisRateLimiter {
	return &RedisRateLimiter{client: client}
}

func (r *RedisRateLimiter) Allow(ctx context.Context, key string, window time.Duration, max int) (bool, error) {
	if r == nil || r.client == nil {
		return true, nil
	}
	cnt, err := r.client.Incr(ctx, key).Result()
	if err != nil {
		return true, nil // dev: 限流器失败时不阻塞
	}
	if cnt == 1 {
		_ = r.client.Expire(ctx, key, window).Err()
	}
	return cnt <= int64(max), nil
}
