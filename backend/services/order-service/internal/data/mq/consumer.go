package mq

import "context"

type OrderConsumer struct {
	client interface{}
}

func NewOrderConsumer(client interface{}) *OrderConsumer {
	return &OrderConsumer{client: client}
}

func (c *OrderConsumer) Start(ctx context.Context) error {
	return nil
}
