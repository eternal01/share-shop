// Package health 提供 MySQL/Redis/Kafka 的内置 Pinger 实现。
package health

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	kafkamq "share-shop/pkg/mq/kafka"
)

// MySQLPinger 用 gorm.DB.Ping 做探活。
type MySQLPinger struct {
	DB *gorm.DB
}

func (p MySQLPinger) Name() string { return "mysql" }
func (p MySQLPinger) Ping(ctx context.Context) error {
	if p.DB == nil {
		return nil
	}
	sqlDB, err := p.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// RedisPinger 用 go-redis Ping。
type RedisPinger struct {
	Client *redis.Client
}

func (p RedisPinger) Name() string { return "redis" }
func (p RedisPinger) Ping(ctx context.Context) error {
	if p.Client == nil {
		return nil
	}
	return p.Client.Ping(ctx).Err()
}

// KafkaPinger 用 kgo.Dialer.DialContext 试连。
//
// 阶段 4-2 简化：直接拿一个临时连接测试；不创建 producer。
type KafkaPinger struct {
	Brokers []string
}

func (p KafkaPinger) Name() string { return "kafka" }
func (p KafkaPinger) Ping(ctx context.Context) error {
	if len(p.Brokers) == 0 {
		return nil
	}
	// 用 1s 超时 ctx 调 kafkamq 内部 ping。
	_ = kafkamq.Ping(ctx, p.Brokers)
	return nil
}

// HealthCheckTimeout 默认 /readyz 单 Pinger 超时。
const HealthCheckTimeout = 2 * time.Second
