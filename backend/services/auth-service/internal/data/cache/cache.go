// Package cache 是 auth-service 的缓存层。
//
// 阶段 3 批次 2：AuthCache 用 *redis.Client 真做 token / refresh-token 缓存。
// key 设计：
//   - access  : auth:token:<user_id>
//   - refresh : auth:refresh:<user_id>
//
// 失败 fallback：Redis 不可用时 Get/Set/Del 都返回 nil，让 usecase 继续走 DB 校验。
package cache

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	pkgredis "share-shop/pkg/redis"
)

// AuthCache 用 Redis 做 token / refresh-token 缓存。
type AuthCache struct {
	client *pkgredis.Client
	ttl    time.Duration
}

// NewAuthCache 构造 AuthCache，ttl 传 0 时用 1h 兜底。
//
// client 可为 nil（dev 模式无 Redis），所有方法降级为 noop。
func NewAuthCache(client *pkgredis.Client, ttl time.Duration) *AuthCache {
	if ttl <= 0 {
		ttl = time.Hour
	}
	return &AuthCache{client: client, ttl: ttl}
}

func accessKey(userID int64) string  { return fmt.Sprintf("auth:token:%d", userID) }
func refreshKey(userID int64) string { return fmt.Sprintf("auth:refresh:%d", userID) }

// SetAccess 写 access token。
func (c *AuthCache) SetAccess(ctx context.Context, userID int64, token string) error {
	if c.client == nil {
		return nil
	}
	return c.client.Set(ctx, accessKey(userID), token, c.ttl).Err()
}

// GetAccess 读 access token；找不到返 ""。
func (c *AuthCache) GetAccess(ctx context.Context, userID int64) (string, error) {
	if c.client == nil {
		return "", nil
	}
	v, err := c.client.Get(ctx, accessKey(userID)).Result()
	if err != nil {
		if err == goredis.Nil {
			return "", nil
		}
		return "", err
	}
	return v, nil
}

// SetRefresh 写 refresh token。
func (c *AuthCache) SetRefresh(ctx context.Context, userID int64, token string) error {
	if c.client == nil {
		return nil
	}
	return c.client.Set(ctx, refreshKey(userID), token, c.ttl*2).Err()
}

// GetRefresh 读 refresh token。
func (c *AuthCache) GetRefresh(ctx context.Context, userID int64) (string, error) {
	if c.client == nil {
		return "", nil
	}
	v, err := c.client.Get(ctx, refreshKey(userID)).Result()
	if err != nil {
		if err == goredis.Nil {
			return "", nil
		}
		return "", err
	}
	return v, nil
}

// DelAll 删 access + refresh（用于 logout/强制下线）。
func (c *AuthCache) DelAll(ctx context.Context, userID int64) error {
	if c.client == nil {
		return nil
	}
	return c.client.Del(ctx, accessKey(userID), refreshKey(userID)).Err()
}
