// Package kafka 是 pkg/mq 的 Kafka 实现，基于 segmentio/kafka-go（纯 Go，零 cgo）。
//
// 业务侧使用方式：
//
//	prod, _ := kafka.NewProducer([]string{"kafka:9092"})
//	defer prod.Close()
//	prod.Send(ctx, mq.Message{Topic: "order.paid", Key: []byte("123"), Value: body})
//
//	cons, _ := kafka.NewConsumer([]string{"kafka:9092"}, mq.ConsumerOptions{
//	    GroupID: "auth-service",
//	    Topics:  []string{"order.paid"},
//	    Handler: handleOrderPaid,
//	})
//	defer cons.Close()
//	cons.Start(ctx)
package kafka

import (
	"context"
	"fmt"
	"time"

	kgo "github.com/segmentio/kafka-go"

	"share-shop/pkg/mq"
)

// Producer 是 mq.Producer 的 Kafka 实现。
type Producer struct {
	writer *kgo.Writer
}

// NewProducer 构造 Kafka Producer，brokers 是 seed 列表。
//
// Writer 内部带连接池，业务侧可以多 goroutine 并发 Send。
func NewProducer(brokers []string) (mq.Producer, error) {
	if len(brokers) == 0 {
		return nil, fmt.Errorf("kafka: brokers is required")
	}
	return &Producer{
		writer: &kgo.Writer{
			Addr:         kgo.TCP(brokers...),
			Balancer:     &kgo.Hash{}, // 同 Key 走同 Partition
			BatchTimeout: 50 * time.Millisecond,
			RequiredAcks: kgo.RequireAll,
			Async:        false,
		},
	}, nil
}

// Send 同步发送，返回值与 kafka-go 的 WriteMessages 保持一致。
func (p *Producer) Send(ctx context.Context, msg mq.Message) error {
	if msg.Topic == "" {
		return fmt.Errorf("kafka: message topic is required")
	}
	headers := make([]kgo.Header, 0, len(msg.Headers))
	for k, v := range msg.Headers {
		headers = append(headers, kgo.Header{Key: k, Value: []byte(v)})
	}
	return p.writer.WriteMessages(ctx, kgo.Message{
		Topic:   msg.Topic,
		Key:     msg.Key,
		Value:   msg.Value,
		Headers: headers,
	})
}

// Close 关闭底层 writer，幂等。
func (p *Producer) Close() error {
	return p.writer.Close()
}

// Ping 探测 brokers 连通性（用于 /readyz 探活）。
//
// 阶段 4-2 引入：取第一个 broker 建 1s 短连接；任何一步失败都返 error。
// 该函数不应影响生产路径性能，调用方控制 ctx 超时。
func Ping(ctx context.Context, brokers []string) error {
	if len(brokers) == 0 {
		return nil
	}
	dialer := &kgo.Dialer{Timeout: 1 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", brokers[0])
	if err != nil {
		return err
	}
	defer conn.Close()
	// Send a Metadata request to ensure server responds.
	if _, err := conn.ApiVersions(); err != nil {
		return err
	}
	return nil
}

// Consumer 是 mq.Consumer 的 Kafka 实现。
type Consumer struct {
	reader *kgo.Reader
	cancel context.CancelFunc
	done   chan struct{}
}

// NewConsumer 构造 Kafka Consumer。
//
// GroupID 必填：kafka-go 会把 GroupID 作为 partition assign 的依据。
// Reader 用 CommitInterval 自动提交；如果 Handler 需要手动 ack，
// 阶段 5 加 WithCommitter 配置。
func NewConsumer(brokers []string, opts mq.ConsumerOptions) (mq.Consumer, error) {
	if len(brokers) == 0 {
		return nil, fmt.Errorf("kafka: brokers is required")
	}
	if opts.GroupID == "" {
		return nil, fmt.Errorf("kafka: consumer group_id is required")
	}
	if len(opts.Topics) == 0 {
		return nil, fmt.Errorf("kafka: topics is required")
	}
	if opts.Handler == nil {
		return nil, fmt.Errorf("kafka: handler is required")
	}
	r := kgo.NewReader(kgo.ReaderConfig{
		Brokers:        brokers,
		GroupID:        opts.GroupID,
		GroupTopics:    opts.Topics,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
		StartOffset:    kgo.LastOffset,
	})
	c := &Consumer{
		reader: r,
		done:   make(chan struct{}),
	}
	go c.run(opts.Handler)
	return c, nil
}

// Start 启动消费循环，阻塞直到 ctx.Done() 或 Close 被调用。
//
// 注意：NewConsumer 已经在内部拉起 goroutine 跑消费循环，
// 此处 Start 仅是阻塞等待 ctx 取消，以满足 mq.Consumer 接口的同步语义。
func (c *Consumer) Start(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

// run 在 goroutine 里跑消费循环；Close 时 cancel 触发退出。
func (c *Consumer) run(handler mq.Handler) {
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	go func() {
		defer close(c.done)
		for {
			m, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				// 拉取错误：等一下重试，避免死循环打日志。
				time.Sleep(500 * time.Millisecond)
				continue
			}
			headers := make(map[string]string, len(m.Headers))
			for _, h := range m.Headers {
				headers[h.Key] = string(h.Value)
			}
			msg := mq.Message{
				Topic:   m.Topic,
				Key:     m.Key,
				Value:   m.Value,
				Headers: headers,
			}
			if err := handler(ctx, msg); err != nil {
				// 业务处理失败：不提交 offset，等下次重试。
				// 阶段 5 引入死信队列时再细分错误码。
				continue
			}
			if err := c.reader.CommitMessages(ctx, m); err != nil && ctx.Err() == nil {
				time.Sleep(200 * time.Millisecond)
			}
		}
	}()
}

// Close 取消消费循环并关闭 reader。
func (c *Consumer) Close() error {
	if c.cancel != nil {
		c.cancel()
	}
	if c.reader != nil {
		_ = c.reader.Close()
	}
	<-c.done
	return nil
}
