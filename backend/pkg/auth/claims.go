// Package auth 提供 JWT 签发与解析的薄封装。
//
// 设计原则：HS256 算法 + 注入式 secret + 业务自定义 Claims。
// 阶段 2 只交付 Manager + Claims，不强制接入任何业务；
// 阶段 3 auth-service 接入时把 biz/usecase/auth 里的 generateToken 切到 Manager.Sign。
package auth

import (
	"github.com/golang-jwt/jwt/v5"
)

// Claims 是业务侧的 JWT payload。
//
// 嵌入 jwt.RegisteredClaims 后会带上标准字段：iss / sub / aud / exp / iat / nbf / jti。
// UserID 与 Role 是 share-shop 业务字段：auth-service 签发时填，
// gateway-service 验证后写入 ctx，下游服务用 kratos transport.FromContext 取出做 RBAC。
type Claims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}
