package mq

import "context"

type UserConsumer struct {
	client interface{}
}

func NewUserConsumer(client interface{}) *UserConsumer {
	return &UserConsumer{client: client}
}

func (c *UserConsumer) Start(ctx context.Context) error {
	return nil
}
