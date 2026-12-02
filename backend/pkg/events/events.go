// Package events 定义跨服务事件的 schema 与编解码工具。
//
// 设计原则：纯 struct + JSON 序列化；事件 payload 字段用 snake_case；
// 业务侧只 import 本包，不直接 import proto 生成的 message，
// 避免在事件链路上耦合到具体 IDL。
package events

import (
	"encoding/json"
	"fmt"
	"time"

	"share-shop/pkg/mq"
)

// 业务事件 topic 常量。
//
// producer 发送时用这些常量，避免拼写错；consumer 订阅时也用常量。
const (
	TopicOrderPaid        = "order.paid"
	TopicOrderCompleted   = "order.completed"
	TopicOrderCancelled   = "order.cancelled"
	TopicCommissionEarned = "commission.earned"
)

// EventEnvelope 是消息在 broker 上的最终形态。
//
// EventID 用于幂等去重（consumer 侧用 Redis SETNX 记录）；
// OccurredAt 是事件发生时间（业务时间，不是 broker 入库时间）；
// Source 是发送方服务名；Payload 是真正的事件内容，json.RawMessage 让 schema 自由扩展。
type EventEnvelope struct {
	EventID    string          `json:"event_id"`
	OccurredAt time.Time       `json:"occurred_at"`
	Source     string          `json:"source"`
	Topic      string          `json:"topic"`
	Payload    json.RawMessage `json:"payload"`
}

// OrderPaidPayload: order-service 发出，share-service / marketing-service 订阅。
type OrderPaidPayload struct {
	OrderID    int64     `json:"order_id"`
	UserID     int64     `json:"user_id"`
	Amount     int64     `json:"amount"` // 单位：分
	ProductIDs []int64   `json:"product_ids,omitempty"`
	PaidAt     time.Time `json:"paid_at"`
}

// OrderCompletedPayload: order-service 发出，触发佣金结算。
type OrderCompletedPayload struct {
	OrderID     int64     `json:"order_id"`
	UserID      int64     `json:"user_id"`
	CompletedAt time.Time `json:"completed_at"`
}

// OrderCancelledPayload: order-service 发出，触发佣金回滚。
type OrderCancelledPayload struct {
	OrderID     int64     `json:"order_id"`
	UserID      int64     `json:"user_id"`
	CancelledAt time.Time `json:"cancelled_at"`
	Reason      string    `json:"reason"`
}

// CommissionEarnedPayload: share-service 发出，给 user-service 入账。
type CommissionEarnedPayload struct {
	UserID  int64 `json:"user_id"`
	OrderID int64 `json:"order_id"`
	Amount  int64 `json:"amount"` // 单位：分
	Level   int   `json:"level"`  // 1/2/3 三级分销
}

// Wrap 把 payload 编码为 EventEnvelope 并塞进 mq.Message。
//
// topic 是发送到 broker 的目标 topic；eventID 由调用方生成（推荐 uuid）；
// source 通常是服务名（"order-service" / "share-service" 等）。
func Wrap(topic, eventID, source string, payload any) (mq.Message, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return mq.Message{}, fmt.Errorf("events: marshal payload: %w", err)
	}
	env := EventEnvelope{
		EventID:    eventID,
		OccurredAt: time.Now().UTC(),
		Source:     source,
		Topic:      topic,
		Payload:    body,
	}
	envelope, err := json.Marshal(env)
	if err != nil {
		return mq.Message{}, fmt.Errorf("events: marshal envelope: %w", err)
	}
	return mq.Message{
		Topic:   topic,
		Key:     []byte(eventID),
		Value:   envelope,
		Headers: map[string]string{"event_id": eventID, "source": source},
	}, nil
}

// Decode 把 EventEnvelope 的 Payload 字段反序列化为指定类型。
//
// 用法：
//
//	env, _ := Decode[OrderPaidPayload](msg.Value)
//	fmt.Println(env.OrderID)
func Decode[T any](value []byte) (T, error) {
	var env EventEnvelope
	if err := json.Unmarshal(value, &env); err != nil {
		var zero T
		return zero, fmt.Errorf("events: unmarshal envelope: %w", err)
	}
	var payload T
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		var zero T
		return zero, fmt.Errorf("events: unmarshal payload: %w", err)
	}
	return payload, nil
}

// EnvelopeFrom 单独解析外层 envelope（消费者需要 EventID 做幂等）。
func EnvelopeFrom(value []byte) (EventEnvelope, error) {
	var env EventEnvelope
	if err := json.Unmarshal(value, &env); err != nil {
		return EventEnvelope{}, fmt.Errorf("events: unmarshal envelope: %w", err)
	}
	return env, nil
}
