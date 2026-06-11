// Package idempotency 提供接口幂等性支持。
//
// 阶段 7-2 引入：
//   - 客户端发起写操作（创建订单、提现、支付回调）时在 metadata / header
//     带 `Idempotency-Key: <uuid>`。
//   - 服务端先用 key 查"上次结果缓存"；命中 → 直接返回上次响应。
//   - 不命中 → 把 (key, route) 标记为 in-flight（NX 抢锁），handler 执行完后
//     把结果存进缓存（TTL=24h）。
//
// 设计取舍：
//   - Store 接口抽象（in-mem / Redis 可选），dev 用 in-mem 单测。
//   - 串行化：handler 真正执行是同步的；并发同 key 只有一个走 handler，
//     其它阻塞等结果（带超时）。
//   - 不在框架层强制 — handler 显式调 Wrap 拿值；把"key 是否必填"交给业务。
package idempotency

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// Header 是 HTTP/gRPC 双方约定 key。
//
// gRPC metadata key 全小写；HTTP 头转 metadata 时 Kratos 会 normalize 成小写，
// 所以这里用小写不冲突。
const Header = "idempotency-key"

// DefaultTTL 是缓存响应的过期时间。Stripe 用 24h，我们保持一致。
const DefaultTTL = 24 * time.Hour

// 错误。
var (
	// ErrConflict 表示同 key 已经在处理中（in-flight）且本调用超时/主动取消。
	// 业务侧可让客户端稍后重试。
	ErrConflict = errors.New("idempotency: another request with the same key is in-flight")
	// ErrInconsistentKey 表示同 key 第二次请求的 fingerprint 不一致 —
	// 客户端用错 key。业务侧应直接 422。
	ErrInconsistentKey = errors.New("idempotency: key reused with different request body")
)

// Record 是一条缓存：响应体 + 状态码。
type Record struct {
	Body      []byte          `json:"body"`
	Code      int             `json:"code"`
	Header    json.RawMessage `json:"header,omitempty"` // 透传响应头（可选）
	StoredAt  int64           `json:"stored_at"`        // unix 秒
	FingerHex string          `json:"finger"`           // 请求 fingerprint 的 hex
}

// Store 是缓存的存储抽象。
type Store interface {
	// Get 取 (key) → 命中返回 record + true；未命中返回 nil + false。
	Get(ctx context.Context, key string) (*Record, error)
	// SaveNX 原子写入；如果 key 已存在任何值（含 in-flight 标记）返回 false。
	SaveNX(ctx context.Context, key string, rec *Record, ttl time.Duration) (bool, error)
	// Delete 用于 handler 出错时回滚 in-flight 标记。
	Delete(ctx context.Context, key string) error
	// SetInFlight / GetInFlight 是 in-flight 锁。
	// 复用 SaveNX/Get 也行，但用单独命名让意图清晰。
	SetInFlight(ctx context.Context, key string, ttl time.Duration) (bool, error)
	GetInFlight(ctx context.Context, key string) (bool, error)
}

// Manager 是 idempotency 入口。
type Manager struct {
	store Store
	ttl   time.Duration
	clock func() time.Time
}

// New 构造 manager。store 不能为空；ttl<=0 时用 DefaultTTL。
func New(store Store, ttl time.Duration) *Manager {
	if store == nil {
		panic("idempotency: nil store")
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return &Manager{store: store, ttl: ttl, clock: time.Now}
}

// SetClock 注入时钟（仅测试）。
func (m *Manager) SetClock(now func() time.Time) { m.clock = now }

// Fingerprint 用请求体（bytes）算 sha256，业务可附 route 名以防不同 endpoint 撞 key。
func Fingerprint(route string, body []byte) string {
	h := sha256.New()
	h.Write([]byte(route))
	h.Write([]byte{0})
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// Do 阶段 7-2 核心 API。
//
// 参数：
//   - key  : Idempotency-Key 头；空表示不参与幂等，handler 仍执行但不缓存。
//   - route: 业务路由名（如 "POST /api/v1/orders"）；用于 fingerprint 隔离。
//   - body : 请求体 bytes（用于 fingerprint 校验）。
//   - exec : 实际业务，返回 (responseBytes, code, error)。
//
// 返回：responseBytes, code, err。
//   - 命中缓存 → 直接返回缓存的 body/code，exec 不会跑。
//   - 首次执行 → exec 跑完后把结果缓存起来。
//   - exec 出错 → 删 in-flight 标记，让下次重试有机会成功。
func (m *Manager) Do(
	ctx context.Context,
	key, route string,
	body []byte,
	exec func(ctx context.Context) (resp []byte, code int, err error),
) ([]byte, int, error) {
	if key == "" {
		return exec(ctx)
	}

	// 1) 命中已存结果 → 直接返回
	if rec, err := m.store.Get(ctx, key); err == nil && rec != nil {
		if rec.FingerHex != Fingerprint(route, body) {
			return nil, 0, ErrInconsistentKey
		}
		return rec.Body, rec.Code, nil
	}

	// 2) 抢 in-flight 锁
	got, err := m.store.SetInFlight(ctx, key, 60*time.Second) // 60s 处理超时
	if err != nil {
		return nil, 0, err
	}
	if !got {
		// 别的请求正在处理这个 key；我们等。
		// 简单轮询（生产可换 subscribe），最多 30s。
		if err := m.waitInFlight(ctx, key); err != nil {
			return nil, 0, err
		}
		// 别人成功后缓存应该已存在
		if rec, err := m.store.Get(ctx, key); err == nil && rec != nil {
			if rec.FingerHex != Fingerprint(route, body) {
				return nil, 0, ErrInconsistentKey
			}
			return rec.Body, rec.Code, nil
		}
		return nil, 0, ErrConflict
	}

	// 3) 真正执行
	resp, code, execErr := exec(ctx)
	if execErr != nil {
		// 失败回滚 in-flight，方便客户端重试
		_ = m.store.Delete(ctx, key)
		return resp, code, execErr
	}

	// 4) 写缓存（SaveNX 防御性兜底，正常不会失败），然后清 in-flight 标记
	// 让其它 waiter 看到 in-flight 释放，回过头查 Get 拿到我们的结果。
	_, _ = m.store.SaveNX(ctx, key, &Record{
		Body:      resp,
		Code:      code,
		StoredAt:  m.clock().Unix(),
		FingerHex: Fingerprint(route, body),
	}, m.ttl)
	_ = m.store.Delete(ctx, key)
	return resp, code, nil
}

// waitInFlight 轮询等待 in-flight 释放。
func (m *Manager) waitInFlight(ctx context.Context, key string) error {
	deadline := time.Now().Add(30 * time.Second)
	for {
		if time.Now().After(deadline) {
			return ErrConflict
		}
		busy, err := m.store.GetInFlight(ctx, key)
		if err != nil {
			return err
		}
		if !busy {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// ---- In-memory store (dev / test) ----

// MemStore 是 dev / 单元测试用的内存实现。
//
// 注意：非并发安全已通过 sync.Mutex 保护。
type MemStore struct {
	mu       sync.Mutex
	recs     map[string]*Record
	inFlight map[string]time.Time // in-flight 标记的过期时间
}

// NewMemStore 构造内存 store。
func NewMemStore() *MemStore {
	return &MemStore{
		recs:     make(map[string]*Record),
		inFlight: make(map[string]time.Time),
	}
}

func (s *MemStore) Get(_ context.Context, key string) (*Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.recs[key], nil
}

func (s *MemStore) SaveNX(_ context.Context, key string, rec *Record, ttl time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.recs[key]; exists {
		return false, nil
	}
	s.recs[key] = rec
	_ = ttl
	return true, nil
}

func (s *MemStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.inFlight, key)
	return nil
}

func (s *MemStore) SetInFlight(_ context.Context, key string, ttl time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.inFlight[key]; exists {
		return false, nil
	}
	s.inFlight[key] = time.Now().Add(ttl)
	return true, nil
}

func (s *MemStore) GetInFlight(_ context.Context, key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.inFlight[key]
	if !ok {
		return false, nil
	}
	if time.Now().After(t) {
		delete(s.inFlight, key)
		return false, nil
	}
	return true, nil
}
