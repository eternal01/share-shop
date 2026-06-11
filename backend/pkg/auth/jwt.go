package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"share-shop/pkg/errs"
)

// Manager 是 JWT 签发 / 解析的入口。
//
// secret 必须由调用方注入（推荐 32 字节以上随机串），
// 不要硬编码、不要落到 git 仓库；阶段 4 接入配置中心后从环境变量读。
type Manager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

// Params 是 NewManager 注入参数打包，wire 用单一返回值。
type Params struct {
	Secret []byte
	Issuer string
	TTL    time.Duration
}

// NewManager 构造 Manager。
//
// issuer 写入 Claims.Iss，Verify 时校验一致性；
// ttl 是 Sign 后 token 的有效时长，Verify 时校验 exp 字段。
func NewManager(secret []byte, issuer string, ttl time.Duration) *Manager {
	if ttl <= 0 {
		ttl = time.Hour
	}
	return &Manager{
		secret: secret,
		issuer: issuer,
		ttl:    ttl,
	}
}

// NewManagerFromParams 是 wire 友好的工厂：接单一 Params。
func NewManagerFromParams(p Params) *Manager {
	return NewManager(p.Secret, p.Issuer, p.TTL)
}

// Sign 为指定用户签发 token，返回 token 字符串、过期时间、错误。
//
// role 是 share-shop 的角色字符串（"user" / "admin" / "merchant"），由 auth-service 决定。
func (m *Manager) Sign(userID int64, role string) (string, time.Time, error) {
	now := time.Now()
	exp := now.Add(m.ttl)
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   fmt.Sprintf("%d", userID),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
			ID:        uuid.NewString(),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: sign token: %w", err)
	}
	return signed, exp, nil
}

// Verify 校验 token 签名、过期、issuer，返回 Claims。
//
// 校验失败统一包装成 pkg/errs 的业务错误，调用方可以用 errs.Is / errors.Is 区分：
//   - jwt.ErrTokenExpired → errs.TokenExpired
//   - jwt.ErrTokenSignatureInvalid / ErrTokenMalformed → errs.Unauthorized
//   - issuer 不匹配 → errs.Unauthorized
func (m *Manager) Verify(token string) (*Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("auth: unexpected signing method: %v", t.Header["alg"])
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithLeeway(30*time.Second))
	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, errs.TokenExpired("token expired")
		default:
			return nil, errs.Unauthorized("invalid token: " + err.Error())
		}
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errs.Unauthorized("invalid claims")
	}
	return claims, nil
}
