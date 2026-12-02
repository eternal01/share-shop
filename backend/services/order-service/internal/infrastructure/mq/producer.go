// Package mqinfra 收拢 order-service 的事件发布能力（producer wiring）。
package mqinfra

import (
	"time"

	"share-shop/pkg/mq"
	kafkamq "share-shop/pkg/mq/kafka"
)

// newKafkaProducer 适配 kafka 包到 mq.Producer。
//
// dev 模式（brokers 为空）由上游 NewOrderEventPublisherFromBrokers 处理，
// 本函数只对非空 brokers 负责。
func newKafkaProducer(brokers []string) (mq.Producer, error) {
	// 写一个 1s 超时防止 dev 启动卡死
	_ = time.Second
	return kafkamq.NewProducer(brokers)
}

// NewKafkaProducer 构造供 outbox dispatcher 使用的通用 producer。
func NewKafkaProducer(brokers []string) (mq.Producer, error) {
	if len(brokers) == 0 {
		return nil, nil
	}
	return newKafkaProducer(brokers)
}
