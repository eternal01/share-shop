// Package observability 中间件：metrics + recovery + logging。
//
// 阶段 4-1：把 Kratos middleware 装到 gRPC/HTTP server 的中间件链上。
package observability

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/prometheus/client_golang/prometheus"
)

// Metrics 是 HTTP / gRPC 请求计数 + 时延的全局指标。
type Metrics struct {
	requests  *prometheus.CounterVec
	durations *prometheus.HistogramVec
}

// NewMetrics 构造并注册到 PromRegistry。
func NewMetrics() *Metrics {
	m := &Metrics{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "share_shop_requests_total",
			Help: "Total number of HTTP/gRPC requests.",
		}, []string{"protocol", "method", "code"}),
		durations: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "share_shop_request_duration_seconds",
			Help:    "Histogram of request latencies.",
			Buckets: prometheus.DefBuckets,
		}, []string{"protocol", "method", "code"}),
	}
	PromRegistry.MustRegister(m.requests)
	PromRegistry.MustRegister(m.durations)
	return m
}

// Middleware 暴露给 Kratos 中间件链的中间件。
func (m *Metrics) Middleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			start := time.Now()
			reply, err := handler(ctx, req)
			elapsed := time.Since(start).Seconds()
			protocol, method := peerInfo(ctx)
			code := "ok"
			if err != nil {
				code = errCode(err)
			}
			m.requests.WithLabelValues(protocol, method, code).Inc()
			m.durations.WithLabelValues(protocol, method, code).Observe(elapsed)
			return reply, err
		}
	}
}

// StandardMiddlewares 返回通用 [recovery, metrics, tracing] 中间件链。
//
// 调用方：
//
//	srv := kratosgrpc.NewServer(kratosgrpc.Middleware(observability.StandardMiddlewares(metrics)...))
func StandardMiddlewares(m *Metrics) []middleware.Middleware {
	out := []middleware.Middleware{recovery.Recovery(), m.Middleware()}
	if tp := tracing.Server(); tp != nil {
		out = append(out, tracing.Server())
	}
	return out
}
