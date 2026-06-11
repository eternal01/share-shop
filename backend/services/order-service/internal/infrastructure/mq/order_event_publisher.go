// Package mqinfra 收拢 order-service 的事件发布能力。
//
// 阶段 3 批次 4：订单创建 / 支付 / 取消 → pkg/events.Wrap + pkg/mq.Producer.Send。
// dev 环境 brokers 为空时返回 devPublisher（仅打日志，不阻塞业务）。
package mqinfra

import (
	"context"
	"log"

	"github.com/google/uuid"

	"share-shop/pkg/events"
	"share-shop/pkg/mq"
)

// OrderEventPublisher 抽象对外部事件的发布接口（业务侧只依赖这个）。
type OrderEventPublisher interface {
	PublishOrderPaid(ctx context.Context, payload events.OrderPaidPayload) error
	PublishOrderCancelled(ctx context.Context, payload events.OrderCancelledPayload) error
	PublishOrderCompleted(ctx context.Context, payload events.OrderCompletedPayload) error
}

// producerPublisher 用 mq.Producer 真发到 Kafka。
type producerPublisher struct {
	prod   mq.Producer
	source string
}

func NewOrderEventPublisher(prod mq.Producer) OrderEventPublisher {
	return &producerPublisher{prod: prod, source: "order-service"}
}

func (p *producerPublisher) PublishOrderPaid(ctx context.Context, payload events.OrderPaidPayload) error {
	return p.publish(ctx, events.TopicOrderPaid, payload)
}

func (p *producerPublisher) PublishOrderCancelled(ctx context.Context, payload events.OrderCancelledPayload) error {
	return p.publish(ctx, events.TopicOrderCancelled, payload)
}

func (p *producerPublisher) PublishOrderCompleted(ctx context.Context, payload events.OrderCompletedPayload) error {
	return p.publish(ctx, events.TopicOrderCompleted, payload)
}

func (p *producerPublisher) publish(ctx context.Context, topic string, payload any) error {
	if p == nil || p.prod == nil {
		return nil
	}
	msg, err := events.Wrap(topic, uuid.NewString(), p.source, payload)
	if err != nil {
		return err
	}
	return p.prod.Send(ctx, msg)
}

// devPublisher：dev 环境无 Kafka，所有发布退化为打日志。
// 业务侧永远拿到 nil error，不会因 broker 不可用而阻塞。
type devPublisher struct{}

func (devPublisher) PublishOrderPaid(_ context.Context, payload events.OrderPaidPayload) error {
	log.Printf("[dev-order-publisher] order.paid order_id=%d user_id=%d amount=%d", payload.OrderID, payload.UserID, payload.Amount)
	return nil
}
func (devPublisher) PublishOrderCancelled(_ context.Context, payload events.OrderCancelledPayload) error {
	log.Printf("[dev-order-publisher] order.cancelled order_id=%d user_id=%d", payload.OrderID, payload.UserID)
	return nil
}
func (devPublisher) PublishOrderCompleted(_ context.Context, payload events.OrderCompletedPayload) error {
	log.Printf("[dev-order-publisher] order.completed order_id=%d user_id=%d", payload.OrderID, payload.UserID)
	return nil
}

// NewOrderEventPublisherFromBrokers：dev / prod 自适应。
//
// brokers 为空时返回 devPublisher；否则尝试构造 Kafka Producer，失败时也回退 devPublisher。
func NewOrderEventPublisherFromBrokers(brokers []string) OrderEventPublisher {
	if len(brokers) == 0 {
		return devPublisher{}
	}
	prod, err := newKafkaProducer(brokers)
	if err != nil || prod == nil {
		return devPublisher{}
	}
	return NewOrderEventPublisher(prod)
}
