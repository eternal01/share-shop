package main

import (
	"context"
	"log"

	kratos "github.com/go-kratos/kratos/v2"

	"share-shop/services/order-service/internal/infrastructure/outbox"
)

type serviceRuntime struct {
	*kratos.App
	dispatcher *outbox.Dispatcher
}

func newServiceRuntime(app *kratos.App, dispatcher *outbox.Dispatcher) *serviceRuntime {
	return &serviceRuntime{App: app, dispatcher: dispatcher}
}

func (r *serviceRuntime) StartWorkers(ctx context.Context) {
	if r == nil || r.dispatcher == nil {
		return
	}
	go func() {
		if err := r.dispatcher.Start(ctx); err != nil && ctx.Err() == nil {
			log.Printf("[outbox] dispatcher stopped: %v", err)
		}
	}()
}

func initApp() (*serviceRuntime, error) {
	return initializeApp()
}
