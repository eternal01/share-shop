package main

import (
	"context"
	"os/signal"
	"syscall"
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
	app.StartWorkers(ctx)

	if err := app.Run(); err != nil {
		panic(err)
	}
}
