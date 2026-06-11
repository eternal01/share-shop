package main

import (
	"context"
	"os/signal"
	"syscall"

	"share-shop/pkg/bootstrap"
	"share-shop/pkg/health"
	pkgredis "share-shop/pkg/redis"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	_ = ctx

	app, err := initApp()
	if err != nil {
		panic(err)
	}
	defer app.Stop()

	// 阶段 4-2：注册 /readyz 探针（Redis + Kafka）。
	registerHealthProbes()

	if err := app.Run(); err != nil {
		panic(err)
	}
}

// registerHealthProbes 阶段 4-2 引入：把 Redis / Kafka 探针挂到 /readyz。
func registerHealthProbes() {
	// auth 用的 Redis client / Kafka brokers 在 wire 链已经拿到；
	// 这里走 cfg 路径：service config 已在 initApp() 期间被 wire 解析。
	// dev 模式 Redis.Addr 为空时跳过。
	if c := authRedisClient(); c != nil {
		bootstrap.RegisterHealthPinger(health.RedisPinger{Client: c})
	}
	bootstrap.RegisterHealthPinger(health.KafkaPinger{Brokers: authKafkaBrokers()})
}

// 以下两个 helper 由 wire_gen 注入（main 文件不直接持有 cfg，避免重复读取）。
// 阶段 4-2 简化：占位为 nil，dev 模式自然走 noop；prod 由 wire 生成 setXxx() 注入。
var (
	authRedisClientHook  func() *pkgredis.Client
	authKafkaBrokersHook func() []string
)

func authRedisClient() *pkgredis.Client {
	if authRedisClientHook != nil {
		return authRedisClientHook()
	}
	return nil
}
func authKafkaBrokers() []string {
	if authKafkaBrokersHook != nil {
		return authKafkaBrokersHook()
	}
	return nil
}
