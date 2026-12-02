// Package persistence 是 auth-service 的仓储实现。
//
// 阶段 3 批次 2：
//   - 构造函数统一接 *db.ServicePersistence，仓储内同时持有 *gorm.DB 与命名 SQL。
//   - UserRepo.FindByOpenID / FindByID / Save 走 gorm + 命名 SQL（cfg.Queries）。
//   - AuthRepo 增 FindByUserID 用于 RefreshToken 流程。
//   - 引入 AdminRepo 走命名 SQL 查管理员（Login 用）。
package persistence

import (
	"context"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/auth-service/internal/biz/entity"
)

// userPO 是 auth_users 表的 gorm PO。仓储内 PO ↔ entity 互转，避免泄漏 gorm tag 到 biz 层。
type userPO struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement"`
	OpenID       string `gorm:"column:openid;size:64;uniqueIndex"`
	Mobile       string `gorm:"column:mobile;size:32"`
	Nickname     string `gorm:"column:nickname;size:64"`
	ParentID     int64  `gorm:"column:parent_id;default:0"`
	Level        int    `gorm:"column:level;default:0"`
	ReferralCode string `gorm:"column:referral_code;size:32"`
	Status       string `gorm:"column:status;size:16;default:active"`
	CreatedAt    int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt    int64  `gorm:"column:deleted_at;default:0"`
}

func (userPO) TableName() string { return "auth_users" }

func (p *userPO) toEntity() *entity.User {
	return &entity.User{
		ID:           p.ID,
		OpenID:       p.OpenID,
		Mobile:       p.Mobile,
		Nickname:     p.Nickname,
		ParentID:     p.ParentID,
		Level:        p.Level,
		ReferralCode: p.ReferralCode,
		Status:       p.Status,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
		DeletedAt:    p.DeletedAt,
	}
}

// UserRepo 实现 biz/repository.UserRepository。
type UserRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewUserRepo 构造 UserRepo，p 提供 DB 与命名 SQL。
func NewUserRepo(p *db.ServicePersistence) *UserRepo {
	return &UserRepo{db: p.DB, queries: p.Queries}
}

// FindByOpenID 按 openid 查用户。
func (r *UserRepo) FindByOpenID(ctx context.Context, openid string) (*entity.User, error) {
	if openid == "" {
		return nil, nil
	}
	q, ok := r.queries["user.find_by_openid"]
	if !ok {
		return nil, nil
	}
	var po userPO
	if err := r.db.WithContext(ctx).Raw(q, openid).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}

// FindByID 按 id 查用户。
func (r *UserRepo) FindByID(ctx context.Context, id int64) (*entity.User, error) {
	if id == 0 {
		return nil, nil
	}
	q, ok := r.queries["user.find_by_id"]
	if !ok {
		return nil, nil
	}
	var po userPO
	if err := r.db.WithContext(ctx).Raw(q, id).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}

// Save 写入/更新用户。
func (r *UserRepo) Save(ctx context.Context, u *entity.User) error {
	if u == nil {
		return nil
	}
	now := u.UpdatedAt
	if now == 0 {
		now = u.CreatedAt
	}
	po := &userPO{
		OpenID:       u.OpenID,
		Mobile:       u.Mobile,
		Nickname:     u.Nickname,
		ParentID:     u.ParentID,
		Level:        u.Level,
		ReferralCode: u.ReferralCode,
		Status:       u.Status,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    now,
	}
	if err := r.db.WithContext(ctx).Create(po).Error; err != nil {
		return err
	}
	u.ID = po.ID
	return nil
}

// authTokenPO 描述 auth_tokens 表。
type authTokenPO struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Token     string `gorm:"column:token;size:512;uniqueIndex"`
	UserID    int64  `gorm:"column:user_id;index"`
	ExpiresAt int64  `gorm:"column:expires_at"`
	CreatedAt int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt int64  `gorm:"column:updated_at;autoUpdateTime"`
}

func (authTokenPO) TableName() string { return "auth_tokens" }

func (p *authTokenPO) toEntity() *entity.AuthToken {
	return &entity.AuthToken{
		Token:     p.Token,
		UserID:    p.UserID,
		ExpiresAt: p.ExpiresAt,
	}
}

// AuthRepo 实现 biz/repository.AuthRepository。
type AuthRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewAuthRepo 构造 AuthRepo。
func NewAuthRepo(p *db.ServicePersistence) *AuthRepo {
	return &AuthRepo{db: p.DB, queries: p.Queries}
}

// SaveToken 持久化 token。
func (r *AuthRepo) SaveToken(ctx context.Context, t *entity.AuthToken) error {
	if t == nil || t.Token == "" {
		return nil
	}
	q, ok := r.queries["auth_token.insert"]
	if !ok {
		return nil
	}
	return r.db.WithContext(ctx).Exec(q, t.Token, t.UserID, t.ExpiresAt).Error
}

// ValidateToken 校验 token 是否有效。
func (r *AuthRepo) ValidateToken(ctx context.Context, token string) (bool, error) {
	if token == "" {
		return false, nil
	}
	q, ok := r.queries["auth_token.validate"]
	if !ok {
		return false, nil
	}
	var n int64
	if err := r.db.WithContext(ctx).Raw(q, token).Scan(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

// FindByUserID 查 userID 最新的 token 记录。
func (r *AuthRepo) FindByUserID(ctx context.Context, userID int64) (*entity.AuthToken, error) {
	if userID == 0 {
		return nil, nil
	}
	q, ok := r.queries["auth_token.find_by_user_id"]
	if !ok {
		return nil, nil
	}
	var po authTokenPO
	if err := r.db.WithContext(ctx).Raw(q, userID).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}
