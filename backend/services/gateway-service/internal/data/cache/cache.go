package cache

type GatewayCache struct {
	client interface{}
}

func NewGatewayCache(client interface{}) *GatewayCache {
	return &GatewayCache{client: client}
}
