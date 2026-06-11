package entity

// AuthToken 阶段 3 批次 2 扩展：加 RefreshToken / Role。
//
// DB 仍只存 access（命名 SQL auth_token.insert 字段不变），
// refresh 只走 Redis（auth:refresh:<user_id>），轮换更轻量。
type AuthToken struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	UserID       int64  `json:"user_id"`
	Role         string `json:"role"`
	ExpiresAt    int64  `json:"expires_at"`
}
