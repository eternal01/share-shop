package main

import (
	"context"
	"log"

	kratos "github.com/go-kratos/kratos/v2"

	marketingMQ "share-shop/services/marketing-service/internal/data/mq"
)

type serviceRuntime struct {
	*kratos.App
	consumer *marketingMQ.MarketingConsumer
}

func newServiceRuntime(app *kratos.App, consumer *marketingMQ.MarketingConsumer) *serviceRuntime {
	return &serviceRuntime{App: app, consumer: consumer}
}

func (r *serviceRuntime) StartWorkers(ctx context.Context) {
	if r == nil || r.consumer == nil {
		return
	}
	go func() {
		if err := r.consumer.Start(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[marketing-consumer] stopped with error: %v", err)
		}
	}()
}

func initApp() (*serviceRuntime, error) {
	return initializeApp()
}
