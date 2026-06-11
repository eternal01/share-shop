package mq

import "context"

type GatewayConsumer struct {
	client interface{}
}

func NewGatewayConsumer(client interface{}) *GatewayConsumer {
	return &GatewayConsumer{client: client}
}

func (c *GatewayConsumer) Start(ctx context.Context) error {
	return nil
}
