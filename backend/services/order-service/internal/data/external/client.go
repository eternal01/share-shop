package external

import "context"

type PaymentClient struct {
	endpoint string
}

func NewPaymentClient(endpoint string) *PaymentClient {
	return &PaymentClient{endpoint: endpoint}
}

func (c *PaymentClient) Charge(ctx context.Context, orderID int64, amount int64) error {
	return nil
}
