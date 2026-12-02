package main

import (
	"context"
	"log"

	kratos "github.com/go-kratos/kratos/v2"

	shareMQ "share-shop/services/share-service/internal/data/mq"
)

// serviceRuntime 把 Kratos 应用和后台消费者绑定到同一个生命周期。
type serviceRuntime struct {
	*kratos.App
	consumer *shareMQ.ShareConsumer
}

func newServiceRuntime(app *kratos.App, consumer *shareMQ.ShareConsumer) *serviceRuntime {
	return &serviceRuntime{App: app, consumer: consumer}
}

func (r *serviceRuntime) StartWorkers(ctx context.Context) {
	if r == nil || r.consumer == nil {
		return
	}
	go func() {
		if err := r.consumer.Start(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[share-consumer] stopped with error: %v", err)
		}
	}()
}

func initApp() (*serviceRuntime, error) {
	return initializeApp()
}
