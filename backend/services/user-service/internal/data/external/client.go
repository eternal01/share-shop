package external

import "context"

type SMSClient struct {
	endpoint string
}

func NewSMSClient(endpoint string) *SMSClient {
	return &SMSClient{endpoint: endpoint}
}

func (c *SMSClient) SendVerification(ctx context.Context, mobile, code string) error {
	return nil
}
