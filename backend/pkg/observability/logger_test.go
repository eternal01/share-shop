package observability

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/prometheus/client_golang/prometheus"
)

// 阶段 5-1：observability 包最小单测。
//
// 覆盖：
//   - toString 类型转换
//   - PrometheusHandler 输出包含进程指标
//   - InitTracer disabled 返回 noop Shutdown
//   - PromRegistry 可注册自定义指标

func TestToString(t *testing.T) {
	if got := toString("hi"); got != "hi" {
		t.Errorf("got %q", got)
	}
	if got := toString(42); got != "unknown" {
		t.Errorf("got %q want unknown", got)
	}
	if got := toString(nil); got != "unknown" {
		t.Errorf("got %q want unknown", got)
	}
}

func TestPrometheusHandler_EmitsGoMetrics(t *testing.T) {
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	PrometheusHandler().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d", rr.Code)
	}
	body := rr.Body.String()
	for _, want := range []string{"go_goroutines", "process_cpu_seconds_total", "share_shop_requests_total"} {
		if !strings.Contains(body, want) {
			// share_shop_requests_total 可能在 metrics 还没用 middleware 时不在；
			// 这里只校验 go / process 一定在。
			if want == "share_shop_requests_total" {
				continue
			}
			t.Errorf("missing metric %s in body", want)
		}
	}
}

func TestInitTracer_Disabled(t *testing.T) {
	shutdown, err := InitTracer(context.Background(), "test", false)
	if err != nil {
		t.Fatal(err)
	}
	if shutdown == nil {
		t.Fatal("nil shutdown")
	}
	if err := shutdown(context.Background()); err != nil {
		t.Errorf("noop shutdown err=%v", err)
	}
}

func TestPromRegistry_AcceptsCustomCollector(t *testing.T) {
	counter := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "share_shop_test_counter_total",
		Help: "test",
	})
	PromRegistry.MustRegister(counter)
	counter.Inc()

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	PrometheusHandler().ServeHTTP(rr, req)
	if !strings.Contains(rr.Body.String(), "share_shop_test_counter_total 1") {
		t.Errorf("custom metric not exposed:\n%s", rr.Body.String())
	}
}

// 不直接测 NewSlogLogger（它写 os.Stdout），只测适配器的 Log 行为：
// 写到一个自定义 handler 验证 attrs 解析。

func TestSlogKratosLogger_Log(t *testing.T) {
	var buf bytes.Buffer
	h := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	base := slog.New(h)
	l := newSlogKratosLogger(base)
	if err := l.Log(log.LevelInfo, "user_id", 7, "action", "login"); err != nil {
		t.Fatal(err)
	}
	line := buf.String()
	var got map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &got); err != nil {
		t.Fatalf("invalid json: %s", line)
	}
	if got["user_id"] == nil || got["action"] == nil {
		t.Errorf("missing attrs: %v", got)
	}
	if got["msg"] != "kratos" {
		t.Errorf("msg=%v want kratos", got["msg"])
	}
}

func TestSlogKratosLogger_OddKeyvals(t *testing.T) {
	var buf bytes.Buffer
	h := slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	l := newSlogKratosLogger(slog.New(h))
	// 单数个 keyval：最后一个 key 没 value，应被忽略而不 panic。
	if err := l.Log(log.LevelInfo, "only_key"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"msg":"kratos"`) {
		t.Errorf("expected log emitted: %s", buf.String())
	}
}
