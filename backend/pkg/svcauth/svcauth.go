// Package svcauth 提供服务间调用的"服务账号"机制。
//
// 阶段 7-1 引入：替代裸 mTLS 的一种轻量方案。每个微服务启动时拿到
//   - Principal: 自身服务名 (e.g. "order-service")
//   - Secret: 与其他服务共享的对称密钥 (从 env / Secret 注入)
//
// 通过 HMAC-SHA256 签发短时 token（默认 10min）随 gRPC metadata 发出；
// 接收方用同一 secret 验证 token 合法性 + 是否过期 + principal 是否在白名单。
//
// 为什么不直接上 mTLS？
//   - 阶段 7-1 目标是"先有一条能跑通链路 + 拦截伪造调用"的能力，
//     全套 mTLS 需要 CA / cert-manager / sidecar，运维成本高；
//   - 服务账号 token + 白名单能挡掉"任何人 curl gateway 调下游"这类攻击；
//   - 阶段 8 / 9 真要 mTLS 时只需把 transport.credentials 加上，本包可以共存。
//
// Token 格式：base64url(principal) "." base64url(expires_unix) "." base64url(hmac)
//
//   - principal: 颁发者声明的"我是谁"
//   - expires_unix: int64，到期时间
//   - hmac: HMAC-SHA256(secret, principal + "|" + expires_unix)
//
// 这种"3 段式"和 JWT header.payload.sig 一致；后期切 jwt-go 也方便。
package svcauth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MetadataKey 是 gRPC metadata 里承载 token 的 key。
//
// 用 x-share-shop-svcauth 是行业惯例（带 x- 前缀 + 业务前缀），避免与
// 业务 Authorization 头混淆。
const MetadataKey = "x-share-shop-svcauth"

// 错误。
var (
	ErrTokenMissing   = errors.New("svcauth: token missing")
	ErrTokenMalformed = errors.New("svcauth: token malformed")
	ErrTokenBadSig    = errors.New("svcauth: token signature mismatch")
	ErrTokenExpired   = errors.New("svcauth: token expired")
	ErrPrincipalDeny  = errors.New("svcauth: principal not in allowlist")
)

// DefaultTTL 是 token 签发后的有效时间。短一点更安全。
const DefaultTTL = 10 * time.Minute

// Issuer 给一个服务签发 token 的句柄。
type Issuer struct {
	mu        sync.Mutex
	principal string
	secret    []byte
	// 缓存：同一 principal 在 TTL 内复用同一 token，避免每次 RPC 重新签。
	cached    string
	cachedExp int64
}

// NewIssuer 构造一个 issuer；secret 必须 ≥ 16 字节。
func NewIssuer(principal string, secret []byte) (*Issuer, error) {
	if principal == "" {
		return nil, errors.New("svcauth: principal empty")
	}
	if len(secret) < 16 {
		return nil, errors.New("svcauth: secret too short (min 16 bytes)")
	}
	return &Issuer{principal: principal, secret: append([]byte(nil), secret...)}, nil
}

// Principal 暴露给上游做日志 / audit。
func (i *Issuer) Principal() string { return i.principal }

// Issue 返回当前可用的 token。会自动复用未过期的缓存 token。
func (i *Issuer) Issue() (string, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	now := time.Now().Unix()
	if i.cached != "" && i.cachedExp-now > 30 { // 还剩 30s 以上就复用
		return i.cached, nil
	}

	exp := time.Now().Add(DefaultTTL).Unix()
	tok, err := signToken(i.principal, exp, i.secret)
	if err != nil {
		return "", err
	}
	i.cached = tok
	i.cachedExp = exp
	return tok, nil
}

// Verifier 校验 token。allowlist 为 nil 表示不限制调用方。
type Verifier struct {
	secret    []byte
	allowlist map[string]struct{}
	// clock 用于测试注入；nil 时用 time.Now。
	clock func() time.Time
}

// NewVerifier 构造校验器。
//
// allowlist 传 nil 表示"任何带合法签名的服务都能调"；非 nil 时只放行白名单。
// dev 环境想宽松点传 nil；prod 一定要传白名单（[auth, user, ...]）。
func NewVerifier(secret []byte, allowlist []string) *Verifier {
	v := &Verifier{secret: append([]byte(nil), secret...)}
	if len(allowlist) > 0 {
		v.allowlist = make(map[string]struct{}, len(allowlist))
		for _, p := range allowlist {
			v.allowlist[p] = struct{}{}
		}
	}
	return v
}

// SetClock 注入时钟（仅测试）。
func (v *Verifier) SetClock(now func() time.Time) { v.clock = now }

// Verify 解析并验证 token。返回 principal / 过期时间。
func (v *Verifier) Verify(token string) (principal string, err error) {
	if token == "" {
		return "", ErrTokenMissing
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return "", ErrTokenMalformed
	}
	pRaw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", ErrTokenMalformed
	}
	expRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", ErrTokenMalformed
	}
	sigRaw, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return "", ErrTokenMalformed
	}

	principal = string(pRaw)
	exp, err := strconv.ParseInt(string(expRaw), 10, 64)
	if err != nil {
		return "", ErrTokenMalformed
	}

	// 重新算 HMAC 比对（constant-time）。
	mac := hmac.New(sha256.New, v.secret)
	mac.Write([]byte(principal + "|" + string(expRaw)))
	expected := mac.Sum(nil)
	if !hmac.Equal(expected, sigRaw) {
		return "", ErrTokenBadSig
	}

	now := time.Now
	if v.clock != nil {
		now = v.clock
	}
	if now().Unix() >= exp {
		return "", ErrTokenExpired
	}

	if v.allowlist != nil {
		if _, ok := v.allowlist[principal]; !ok {
			return "", ErrPrincipalDeny
		}
	}
	return principal, nil
}

// signToken 内部签名函数。
func signToken(principal string, exp int64, secret []byte) (string, error) {
	expStr := strconv.FormatInt(exp, 10)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(principal + "|" + expStr))
	sig := mac.Sum(nil)

	pEnc := base64.RawURLEncoding.EncodeToString([]byte(principal))
	eEnc := base64.RawURLEncoding.EncodeToString([]byte(expStr))
	sEnc := base64.RawURLEncoding.EncodeToString(sig)
	return pEnc + "." + eEnc + "." + sEnc, nil
}

// PrincipalFromContext 返回 server 端从 context 解析出的 principal。
//
// 走 server 拦截器后，校验过的 principal 会通过 context 透出；handler 可以
// 读 ctx.Value(PrincipalContextKey{}) 拿到调用方身份，写审计日志时有用。
type principalKey struct{}

// PrincipalContextKey 是 context value 的 key（私有类型防止外部覆盖）。
var PrincipalContextKey = principalKey{}

// WithPrincipal 把 principal 塞到 ctx；server 拦截器内部用。
func WithPrincipal(ctx context.Context, p string) context.Context {
	return context.WithValue(ctx, PrincipalContextKey, p)
}

// PrincipalFromContext 安全读取。
func PrincipalFromContext(ctx context.Context) (string, bool) {
	p, ok := ctx.Value(PrincipalContextKey).(string)
	return p, ok
}

// IsExpiredError / IsAuthError 帮业务做错误归类。
func IsExpiredError(err error) bool { return errors.Is(err, ErrTokenExpired) }
func IsAuthError(err error) bool {
	return errors.Is(err, ErrTokenMissing) ||
		errors.Is(err, ErrTokenMalformed) ||
		errors.Is(err, ErrTokenBadSig) ||
		errors.Is(err, ErrPrincipalDeny)
}
