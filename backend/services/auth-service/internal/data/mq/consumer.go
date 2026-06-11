package mq

import "context"

type AuthConsumer struct {
	client interface{}
}

func NewAuthConsumer(client interface{}) *AuthConsumer {
	return &AuthConsumer{client: client}
}

func (c *AuthConsumer) Start(ctx context.Context) error {
	return nil
}
