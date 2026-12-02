package main

import (
	"context"
	"os/signal"
	"syscall"

	"share-shop/pkg/bootstrap"
	"share-shop/pkg/health"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	app, err := initApp()
	if err != nil {
		panic(err)
	}
	defer app.Stop()

	registerHealthProbes()

	// 订阅 order.paid / order.cancelled，进程退出时使用同一个 ctx 停止。
	app.StartWorkers(ctx)

	if err := app.Run(); err != nil {
		panic(err)
	}
}

func registerHealthProbes() {
	// dev 模式 hook 全部 nil；share-service 阶段 4-2 不接 Redis 探针（无 Redis 依赖）。
	bootstrap.RegisterHealthPinger(health.KafkaPinger{Brokers: svcKafkaBrokers()})
}

var (
	svcKafkaBrokersHook func() []string
)

func svcKafkaBrokers() []string {
	if svcKafkaBrokersHook != nil {
		return svcKafkaBrokersHook()
	}
	return nil
}
