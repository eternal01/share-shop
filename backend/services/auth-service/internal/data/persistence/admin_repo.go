package persistence

import (
	"context"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/auth-service/internal/biz/entity"
)

// adminPO 描述 auth_admins 表。
type adminPO struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Username     string `gorm:"column:username;size:64;uniqueIndex"`
	PasswordHash string `gorm:"column:password_hash;size:128"`
	Role         string `gorm:"column:role;size:32;default:admin"`
	Status       string `gorm:"column:status;size:16;default:active"`
	CreatedAt    int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt    int64  `gorm:"column:deleted_at;default:0"`
}

func (adminPO) TableName() string { return "auth_admins" }

func (p *adminPO) toEntity() *entity.Admin {
	return &entity.Admin{
		ID:           p.ID,
		Username:     p.Username,
		PasswordHash: p.PasswordHash,
		Role:         p.Role,
		Status:       p.Status,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
		DeletedAt:    p.DeletedAt,
	}
}

// AdminRepo 实现 biz/repository.AdminRepository。
type AdminRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewAdminRepo 构造 AdminRepo。
func NewAdminRepo(p *db.ServicePersistence) *AdminRepo {
	return &AdminRepo{db: p.DB, queries: p.Queries}
}

// FindByUsername 按用户名查管理员。
func (r *AdminRepo) FindByUsername(ctx context.Context, username string) (*entity.Admin, error) {
	if username == "" {
		return nil, nil
	}
	q, ok := r.queries["admin.find_by_username"]
	if !ok {
		return nil, nil
	}
	var po adminPO
	if err := r.db.WithContext(ctx).Raw(q, username).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}
