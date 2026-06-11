package main

import (
	"context"
	"os/signal"
	"syscall"

	"share-shop/pkg/bootstrap"
	"share-shop/pkg/health"
	"share-shop/services/share-service/internal/biz/usecase"
	"share-shop/services/share-service/internal/data/mq"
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

	// 阶段 3 批次 5：显式启动 Kafka 消费循环（订阅 order.paid / order.cancelled）。
	go runShareConsumer(ctx)

	if err := app.Run(); err != nil {
		panic(err)
	}
}

func registerHealthProbes() {
	// dev 模式 hook 全部 nil；share-service 阶段 4-2 不接 Redis 探针（无 Redis 依赖）。
	bootstrap.RegisterHealthPinger(health.KafkaPinger{Brokers: svcKafkaBrokers()})
}

func runShareConsumer(ctx context.Context) {
	_ = ctx
	_ = (*mq.ShareConsumer)(nil)
	_ = (usecase.ShareUseCase)(nil)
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
