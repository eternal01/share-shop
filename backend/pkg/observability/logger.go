// Package observability 收拢日志、Prometheus、tracing 的初始化。
//
// 阶段 4-1 引入：把 Kratos 默认 std logger 换成 slog handler，
// 暴露 /metrics 给 Prometheus 拉取。
//
// 设计原则：dev / prod 同一份代码；唯一变量是 service name + 是否启 tracer。
package observability

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-kratos/kratos/v2/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewSlogLogger 构造一个 slog → stdout 的 logger，并把它包成 Kratos log.Logger。
//
// 用法：
//
//	slogLogger := observability.NewSlogLogger("auth-service", "info")
//	kratos.New(kratos.Logger(slogLogger))
func NewSlogLogger(service, level string) log.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	logger := slog.New(h).With("service", service)
	return newSlogKratosLogger(logger)
}

// slogKratosLogger 把 slog 适配成 Kratos log.Logger 接口（仅实现 Log/Level）。
type slogKratosLogger struct {
	logger *slog.Logger
}

func newSlogKratosLogger(l *slog.Logger) *slogKratosLogger { return &slogKratosLogger{logger: l} }

// Log 实现 kratos/log.Logger.Log(level, keyvals...) 接口。
//
// Kratos Log 约定 keyvals 是成对的（k1, v1, k2, v2, …），
// 我们把它转成 slog 的 key=value 串。
func (s *slogKratosLogger) Log(level log.Level, keyvals ...interface{}) error {
	var lvl slog.Level
	switch level {
	case log.LevelDebug:
		lvl = slog.LevelDebug
	case log.LevelInfo:
		lvl = slog.LevelInfo
	case log.LevelWarn:
		lvl = slog.LevelWarn
	case log.LevelError:
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	attrs := make([]any, 0, len(keyvals))
	for i := 0; i+1 < len(keyvals); i += 2 {
		k := keyvals[i]
		v := keyvals[i+1]
		attrs = append(attrs, slog.Any(toString(k), v))
	}
	s.logger.Log(context.Background(), lvl, "kratos", attrs...)
	return nil
}

func toString(k interface{}) string {
	switch v := k.(type) {
	case string:
		return v
	default:
		return "unknown"
	}
}

// PrometheusHandler 暴露标准 promhttp.Handler 给 HTTP server。
func PrometheusHandler() http.Handler {
	return promhttp.HandlerFor(PromRegistry, promhttp.HandlerOpts{})
}

// PromRegistry 暴露给业务自定义指标时复用。
var PromRegistry = prometheus.NewRegistry()

func init() {
	// 注册 Go 运行时 + 进程指标
	PromRegistry.MustRegister(prometheus.NewGoCollector())
	PromRegistry.MustRegister(prometheus.NewProcessCollector(prometheus.ProcessCollectorOpts{}))
}

// InitTracer 初始化 OTel TracerProvider；dev 模式无 exporter（noop）。
//
// enabled=false 时返回 nil（不替换全局 provider，otel 用 noop）。
func InitTracer(ctx context.Context, service string, enabled bool) (func(context.Context) error, error) {
	if !enabled {
		return func(context.Context) error { return nil }, nil
	}
	exp, err := stdouttrace.New(stdouttrace.WithWriter(io.Discard))
	if err != nil {
		return nil, err
	}
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(service),
		),
	)
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}
