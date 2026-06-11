package external

import "context"

type SupplierClient struct {
	endpoint string
}

func NewSupplierClient(endpoint string) *SupplierClient {
	return &SupplierClient{endpoint: endpoint}
}

func (c *SupplierClient) SyncCatalog(ctx context.Context) error {
	return nil
}
