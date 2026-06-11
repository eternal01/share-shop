package external

import "context"

type AuthClient struct {
	endpoint string
}

func NewAuthClient(endpoint string) *AuthClient {
	return &AuthClient{endpoint: endpoint}
}

func (c *AuthClient) ValidateToken(ctx context.Context, token string) (bool, error) {
	return false, nil
}
