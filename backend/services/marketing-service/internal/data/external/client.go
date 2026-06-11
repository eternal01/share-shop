package external

import "context"

type AnalyticsClient struct {
	endpoint string
}

func NewAnalyticsClient(endpoint string) *AnalyticsClient {
	return &AnalyticsClient{endpoint: endpoint}
}

func (c *AnalyticsClient) TrackEvent(ctx context.Context, event string, data map[string]interface{}) error {
	return nil
}
