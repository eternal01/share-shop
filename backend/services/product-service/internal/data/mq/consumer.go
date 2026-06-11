package mq

import "context"

type ProductConsumer struct {
	client interface{}
}

func NewProductConsumer(client interface{}) *ProductConsumer {
	return &ProductConsumer{client: client}
}

func (c *ProductConsumer) Start(ctx context.Context) error {
	return nil
}
