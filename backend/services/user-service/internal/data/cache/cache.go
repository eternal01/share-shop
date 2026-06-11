package cache

type UserCache struct {
	client interface{}
}

func NewUserCache(client interface{}) *UserCache {
	return &UserCache{client: client}
}

func (c *UserCache) GetUser(id int64) (string, error) {
	return "", nil
}
