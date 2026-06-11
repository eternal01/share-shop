// Package cache 收拢 marketing-service 的 Redis 缓存能力。
//
// dev 模式 redis client 为 nil 时退化为 noop，业务不阻塞。
package cache

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// MarketingCache 是 HotCache 的 Redis 实现。
type MarketingCache struct {
	client *goredis.Client
}

// NewMarketingCache 构造 MarketingCache。
//
// dev 模式 (client == nil) 时所有方法 noop。
func NewMarketingCache(client *goredis.Client) *MarketingCache {
	return &MarketingCache{client: client}
}

func (c *MarketingCache) Get(ctx context.Context, key string) (string, error) {
	if c == nil || c.client == nil {
		return "", nil
	}
	return c.client.Get(ctx, key).Result()
}

func (c *MarketingCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if c == nil || c.client == nil {
		return nil
	}
	return c.client.Set(ctx, key, value, ttl).Err()
}

func (c *MarketingCache) Del(ctx context.Context, key string) error {
	if c == nil || c.client == nil {
		return nil
	}
	return c.client.Del(ctx, key).Err()
}
