package cache

type ShareCache struct {
	client interface{}
}

func NewShareCache(client interface{}) *ShareCache {
	return &ShareCache{client: client}
}
