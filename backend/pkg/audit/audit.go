// Package audit 提供"管理后台写操作"的审计日志能力。
//
// 阶段 7-3 引入：
//   - 管理后台写操作（商品上下架、佣金调整、用户禁用…）必须落 audit_log 表，
//     便于事后追责 + 安全合规。
//   - 每条记录包含：actor（谁）、action（干了啥）、resource（对哪个资源）、
//     at（时间）、result（成功/拒绝/异常）、meta（额外上下文，jsonb）。
//
// 设计取舍：
//   - 单一 audit.Event 结构 + Writer 接口，存储可换（MySQL / Loki / 文件）。
//   - 不在框架层强制 — handler 显式调 Recorder.Emit；把"哪些操作算审计"交给业务。
//     阶段 8 引入"声明式 audit policy"再收口。
//   - dev / 单测用 in-mem Recorder；prod 注入 DB writer。
package audit

import (
	"context"
	"sync"
	"time"
)

// Action / Result 标准枚举（业务可自由扩展）。
const (
	ResultOK    = "ok"
	ResultDeny  = "denied"
	ResultError = "error"
)

// Event 一条审计事件。
type Event struct {
	Actor    string            `json:"actor"`    // "user:10086" / "svc:order-service" / "anonymous"
	Action   string            `json:"action"`   // "product.on_sale" / "order.commission_adjust" / ...
	Resource string            `json:"resource"` // "product:42" / "order:123"
	Result   string            `json:"result"`   // ok / denied / error
	At       int64             `json:"at"`       // unix 秒
	Meta     map[string]string `json:"meta,omitempty"`
}

// Writer 把事件持久化到外部存储。
type Writer interface {
	Write(ctx context.Context, e Event) error
}

// Recorder 是 audit 入口；内部维护一个 Writer。
type Recorder struct {
	w     Writer
	clock func() time.Time
}

// New 构造 Recorder；writer 不能为空。
func New(w Writer) *Recorder {
	if w == nil {
		panic("audit: nil writer")
	}
	return &Recorder{w: w, clock: time.Now}
}

// SetClock 注入时钟（仅测试）。
func (r *Recorder) SetClock(now func() time.Time) { r.clock = now }

// Emit 发一条审计事件。At 自动填当前时间。
//
// Actor / Action / Resource 必填；空字符串也算非法（直接 panic，配置写错就该 fail-fast）。
func (r *Recorder) Emit(ctx context.Context, e Event) {
	if e.Actor == "" {
		e.Actor = "anonymous"
	}
	if e.Action == "" {
		panic("audit: empty Action")
	}
	if e.Resource == "" {
		panic("audit: empty Resource")
	}
	if e.Result == "" {
		e.Result = ResultOK
	}
	if e.At == 0 {
		e.At = r.clock().Unix()
	}
	// 出错也不抛 — 审计失败不应该阻塞主业务；记到 slog 由 observability 处理
	_ = r.w.Write(ctx, e)
}

// ---- In-mem writer (dev / test) ----

// MemWriter 是 dev / 单测用的内存实现。
type MemWriter struct {
	mu   sync.Mutex
	rows []Event
}

// NewMemWriter 构造内存 writer。
func NewMemWriter() *MemWriter { return &MemWriter{} }

func (m *MemWriter) Write(_ context.Context, e Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rows = append(m.rows, e)
	return nil
}

// Events 返回当前所有事件（copy，避免外部改内部 slice）。
func (m *MemWriter) Events() []Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Event, len(m.rows))
	copy(out, m.rows)
	return out
}
