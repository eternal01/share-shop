// Package mq 定义消息队列的抽象接口。
//
// 设计原则：先有接口，再有 Kafka 实现。阶段 2 只交付接口与 Kafka 实现。
// 业务侧只依赖 mq.Producer / mq.Consumer，不直接 import kafka 包。
package mq

import "context"

// Message 是 Producer/Consumer 之间传递的最小单元。
//
// Topic 由 Producer.Send 决定，Consumer.Start 不再二次指定。
// Key 用于分区路由（同 Key 必然进同 Partition，保证顺序）。
// Headers 放 trace id / event type 等元信息。
type Message struct {
	Topic   string
	Key     []byte
	Value   []byte
	Headers map[string]string
}

// Handler 是 Consumer 收到消息后的处理函数。
//
// 返回 nil 表示 ack，返回 error 表示 nack（Consumer 内部决定是否重试）。
type Handler func(ctx context.Context, msg Message) error

// Producer 是消息生产端抽象。
type Producer interface {
	// Send 同步发送一条消息；返回 nil 即代表 broker 已 ack。
	Send(ctx context.Context, msg Message) error
	// Close 关闭底层连接，幂等。
	Close() error
}

// Consumer 是消息消费端抽象。
type Consumer interface {
	// Start 启动消费循环，阻塞直到 ctx.Done() 或 Close 被调用。
	Start(ctx context.Context) error
	// Close 停止消费并释放资源，幂等。
	Close() error
}

// ConsumerOptions 描述 Consumer 的订阅配置。
type ConsumerOptions struct {
	// GroupID 消费组；同组多实例会负载均衡，不同组互不影响。
	GroupID string
	// Topics 订阅的 topic 列表。
	Topics []string
	// Handler 消息处理函数。
	Handler Handler
}
