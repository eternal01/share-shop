// Package health 提供 /healthz / /readyz handler 与可注册 Ping 探针。
//
// 阶段 4-2：每个服务注册自身依赖的 Ping（DB / Redis / Kafka），
// NewHandler 返回 http.HandlerFunc 给 NewHTTPServer 挂到 /healthz / /readyz。
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// Pinger 是单个依赖的 ping 接口。
//
// 返回 nil 表示依赖健康；返回 error 时记录在 /readyz 响应里。
type Pinger interface {
	Name() string
	Ping(ctx context.Context) error
}

// PingerFunc 适配器：把 func(ctx) error 当 Pinger 用。
type PingerFunc struct {
	N  string
	Fn func(context.Context) error
}

func (p PingerFunc) Name() string                   { return p.N }
func (p PingerFunc) Ping(ctx context.Context) error { return p.Fn(ctx) }

// Handler 是 /healthz / /readyz 的 http.HandlerFunc 集合。
type Handler struct {
	mu      sync.RWMutex
	pingers []Pinger
	timeout time.Duration
}

// NewHandler 构造 Handler；timeout 控制每个 Pinger 的最长时间。
func NewHandler(timeout time.Duration) *Handler {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &Handler{timeout: timeout}
}

// Register 注册一个 Pinger。
func (h *Handler) Register(p Pinger) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.pingers = append(h.pingers, p)
}

// Healthz：进程是否在跑（liveness）。无依赖检查，永远 200。
//
// K8s liveness probe 用。
func (h *Handler) Healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// Readyz：依赖是否就绪（readiness）。检查所有 Pinger，失败返 503。
//
// K8s readiness probe 用。
func (h *Handler) Readyz(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	pingers := append([]Pinger(nil), h.pingers...)
	h.mu.RUnlock()

	type result struct {
		Name   string `json:"name"`
		Status string `json:"status"`
		Error  string `json:"error,omitempty"`
	}
	results := make([]result, 0, len(pingers))
	allOK := true
	for _, p := range pingers {
		ctx, cancel := context.WithTimeout(r.Context(), h.timeout)
		err := p.Ping(ctx)
		cancel()
		row := result{Name: p.Name(), Status: "ok"}
		if err != nil {
			row.Status = "down"
			row.Error = err.Error()
			allOK = false
		}
		results = append(results, row)
	}
	status := http.StatusOK
	if !allOK {
		status = http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"status": map[bool]string{true: "ok", false: "degraded"}[allOK],
		"checks": results,
	})
}
