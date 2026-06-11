package cache

type OrderCache struct {
	client interface{}
}

func NewOrderCache(client interface{}) *OrderCache {
	return &OrderCache{client: client}
}

func (c *OrderCache) GetOrder(id int64) (string, error) {
	return "", nil
}
