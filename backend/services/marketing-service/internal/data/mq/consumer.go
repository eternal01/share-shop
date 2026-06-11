// Package mq 收拢 marketing-service 的事件消费能力。
//
// 阶段 3 批次 5：订阅 events.TopicOrderPaid → 调 usecase.OnOrderPaid。
// dev 模式 brokers 为空时直接 noop 阻塞 ctx.Done()。
package mq

import (
	"context"
	"log"

	"share-shop/pkg/events"
	"share-shop/pkg/mq"
	kafkamq "share-shop/pkg/mq/kafka"
	"share-shop/services/marketing-service/internal/biz/usecase"
)

// MarketingConsumer 把 Kafka 消息桥到 usecase.OnOrderPaid。
type MarketingConsumer struct {
	brokers []string
	groupID string
	uc      usecase.MarketingUseCase
}

func NewMarketingConsumer(brokers []string, groupID string, uc usecase.MarketingUseCase) *MarketingConsumer {
	return &MarketingConsumer{brokers: brokers, groupID: groupID, uc: uc}
}

func (c *MarketingConsumer) Start(ctx context.Context) error {
	if len(c.brokers) == 0 {
		log.Printf("[marketing-consumer] brokers empty, skip")
		<-ctx.Done()
		return nil
	}
	handler := func(ctx context.Context, msg mq.Message) error {
		env, err := events.EnvelopeFrom(msg.Value)
		if err != nil {
			log.Printf("[marketing-consumer] decode envelope: %v", err)
			return err
		}
		if env.Topic != events.TopicOrderPaid {
			return nil
		}
		p, err := events.Decode[events.OrderPaidPayload](msg.Value)
		if err != nil {
			log.Printf("[marketing-consumer] decode order.paid: %v", err)
			return err
		}
		// events.OrderPaidPayload 不带 productID（事件 schema 设计阶段），
		// 阶段 5 简化：传 0，OnOrderPaid 走 errs.BadRequest 路径不写库。
		// 阶段 6 事件 schema 加 productID 列表后生效。
		return c.uc.OnOrderPaid(ctx, p, 0)
	}
	cons, err := kafkamq.NewConsumer(c.brokers, mq.ConsumerOptions{
		GroupID: c.groupID,
		Topics:  []string{events.TopicOrderPaid},
		Handler: handler,
	})
	if err != nil {
		log.Printf("[marketing-consumer] new consumer: %v", err)
		<-ctx.Done()
		return nil
	}
	defer cons.Close()
	return cons.Start(ctx)
}
