package external

import "context"

type EventClient struct {
	endpoint string
}

func NewEventClient(endpoint string) *EventClient {
	return &EventClient{endpoint: endpoint}
}

func (c *EventClient) PublishOrderEvent(ctx context.Context, orderID int64) error {
	return nil
}
