// Package redis 提供 Redis 客户端工厂。
//
// 设计原则：薄包装 go-redis/v9，注入式 Config，阶段 3 业务服务按需 NewClient。
// 阶段 2 暂不接入任何业务调用，只把工厂放好。
package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Client 是 go-redis Client 的别名，方便业务侧统一 import。
type Client = goredis.Client

// Config 描述 Redis 连接配置。
//
// 字段含义与 go-redis Options 一一对应；空字符串/0 走 go-redis 默认值。
type Config struct {
	Addr        string        `json:"addr" yaml:"addr"`
	Password    string        `json:"password" yaml:"password"`
	DB          int           `json:"db" yaml:"db"`
	PoolSize    int           `json:"pool_size" yaml:"pool_size"`
	DialTimeout time.Duration `json:"dial_timeout" yaml:"dial_timeout"`
	ReadTimeout time.Duration `json:"read_timeout" yaml:"read_timeout"`
}

// DefaultConfig 返回以 addr 为主键的默认配置。
func DefaultConfig(addr string) Config {
	return Config{
		Addr:        addr,
		PoolSize:    20,
		DialTimeout: 5 * time.Second,
		ReadTimeout: 3 * time.Second,
	}
}

// NewClient 构造 Redis 客户端，不做 Ping。
//
// 阶段 3 批次 2 调整：cfg.Addr 留空时返 (nil, nil)，方便 dev / 本地起服不依赖 Redis。
// 调用方必须做 nil 检查：业务缓存拿不到 client 时降级为 noop（不要 panic）。
//
// 校验连通性：调用方拿到 client 后自行 client.Ping(ctx)。
// 这是因为 wire 注入阶段不应有副作用（连不上应让进程能正常起来以便健康检查探活）。
func NewClient(cfg Config) (*Client, error) {
	if cfg.Addr == "" {
		return nil, nil
	}
	opts := &goredis.Options{
		Addr:        cfg.Addr,
		Password:    cfg.Password,
		DB:          cfg.DB,
		PoolSize:    cfg.PoolSize,
		DialTimeout: cfg.DialTimeout,
		ReadTimeout: cfg.ReadTimeout,
	}
	return goredis.NewClient(opts), nil
}

// Ping 用于健康检查：context 超时即返回错误。
func Ping(ctx context.Context, c *Client) error {
	return c.Ping(ctx).Err()
}
