package entity

// OutboxEvent 是等待发布到消息队列的持久化事件。
type OutboxEvent struct {
	ID          int64
	AggregateID int64
	EventID     string
	Topic       string
	Key         []byte
	Payload     []byte
	Headers     map[string]string
	Attempts    int
	ClaimToken  string
	CreatedAt   int64
}
