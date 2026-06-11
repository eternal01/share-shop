// Package forwarder 收拢 gateway 的下游转发实现。
package forwarder

import "context"

// NoopForwarder dev 模式占位：永远返 200 + body。
//
// 阶段 6 替换为真 grpc client 池 + 动态 conn cache。
type NoopForwarder struct{}

func NewNoopForwarder() *NoopForwarder { return &NoopForwarder{} }

func (NoopForwarder) Forward(_ context.Context, target string, body []byte) (int, []byte, error) {
	return 200, body, nil
}
