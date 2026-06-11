package repository

import (
	"context"

	"share-shop/services/auth-service/internal/biz/entity"
)

type UserRepository interface {
	FindByOpenID(ctx context.Context, openid string) (*entity.User, error)
	FindByID(ctx context.Context, id int64) (*entity.User, error)
	Save(ctx context.Context, user *entity.User) error
}

// AuthRepository 阶段 3 批次 2 扩展：增 RefreshToken 轮换与按 userID 查 token。
type AuthRepository interface {
	SaveToken(ctx context.Context, token *entity.AuthToken) error
	ValidateToken(ctx context.Context, token string) (bool, error)
	// FindByUserID 用于 RefreshToken 流程：拿到当前最新的 token 记录后做 refresh 比对。
	FindByUserID(ctx context.Context, userID int64) (*entity.AuthToken, error)
}

// AdminRepository 阶段 3 批次 2 引入：管理员账号 bcrypt 登录。
type AdminRepository interface {
	FindByUsername(ctx context.Context, username string) (*entity.Admin, error)
}
