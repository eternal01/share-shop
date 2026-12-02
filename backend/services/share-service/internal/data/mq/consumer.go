// Package mq 收拢 share-service 的事件消费能力。
//
// 阶段 3 批次 5：订阅 events.TopicOrderPaid → 算分佣；订阅 TopicOrderCancelled → 反向回滚。
//
// dev 模式 brokers 为空时 ShareConsumer 退化为 noop，业务不阻塞。
package mq

import (
	"context"
	"log"

	"share-shop/pkg/events"
	"share-shop/pkg/mq"
	kafkamq "share-shop/pkg/mq/kafka"
	"share-shop/services/share-service/internal/biz/usecase"
)

// ShareConsumer 把 Kafka 消息桥到 biz/usecase.ShareUseCase。
type ShareConsumer struct {
	brokers []string
	groupID string
	uc      usecase.ShareUseCase
}

// NewShareConsumer 构造 ShareConsumer（不在构造期建连接，Start 时再连）。
func NewShareConsumer(brokers []string, groupID string, uc usecase.ShareUseCase) *ShareConsumer {
	return &ShareConsumer{brokers: brokers, groupID: groupID, uc: uc}
}

// Start 启动消费循环。brokers 为空时直接返回（dev 模式）。
func (c *ShareConsumer) Start(ctx context.Context) error {
	if len(c.brokers) == 0 {
		log.Printf("[share-consumer] brokers empty, skip")
		<-ctx.Done()
		return nil
	}
	handler := func(ctx context.Context, msg mq.Message) error {
		env, err := events.EnvelopeFrom(msg.Value)
		if err != nil {
			log.Printf("[share-consumer] decode envelope: %v", err)
			return err
		}
		switch env.Topic {
		case events.TopicOrderPaid:
			p, err := events.Decode[events.OrderPaidPayload](msg.Value)
			if err != nil {
				log.Printf("[share-consumer] decode order.paid: %v", err)
				return err
			}
			return c.uc.ProcessOrderPaid(ctx, env.EventID, p.OrderID, p.UserID, p.Amount)
		case events.TopicOrderCancelled:
			p, err := events.Decode[events.OrderCancelledPayload](msg.Value)
			if err != nil {
				log.Printf("[share-consumer] decode order.cancelled: %v", err)
				return err
			}
			return c.uc.ProcessOrderCancelled(ctx, env.EventID, p.OrderID)
		default:
			log.Printf("[share-consumer] ignore topic=%s", env.Topic)
			return nil
		}
	}
	cons, err := kafkamq.NewConsumer(c.brokers, mq.ConsumerOptions{
		GroupID: c.groupID,
		Topics:  []string{events.TopicOrderPaid, events.TopicOrderCancelled},
		Handler: handler,
	})
	if err != nil {
		log.Printf("[share-consumer] new consumer: %v", err)
		<-ctx.Done()
		return nil
	}
	defer cons.Close()
	return cons.Start(ctx)
}
