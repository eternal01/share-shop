package cache

type ProductCache struct {
	client interface{}
}

func NewProductCache(client interface{}) *ProductCache {
	return &ProductCache{client: client}
}

func (c *ProductCache) GetProduct(id int64) (string, error) {
	return "", nil
}
