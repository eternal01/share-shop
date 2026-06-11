package persistence

import (
	"context"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/user-service/internal/biz/entity"
)

// distributionPO 描述 user_distributions 表。
type distributionPO struct {
	ID         int64  `gorm:"column:id;primaryKey;autoIncrement"`
	UserID     int64  `gorm:"column:user_id;index"`
	ReferrerID int64  `gorm:"column:referrer_id;index"`
	Level      int    `gorm:"column:level;default:0"`
	Path       string `gorm:"column:path;size:255"`
	CreatedAt  int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt  int64  `gorm:"column:deleted_at;default:0"`
}

func (distributionPO) TableName() string { return "user_distributions" }

func (p *distributionPO) toEntity() *entity.UserDistribution {
	return &entity.UserDistribution{
		ID:         p.ID,
		UserID:     p.UserID,
		ReferrerID: p.ReferrerID,
		Level:      p.Level,
		Path:       p.Path,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
		DeletedAt:  p.DeletedAt,
	}
}

// DistributionRepo 实现 biz/repository.DistributionRepository。
type DistributionRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewDistributionRepo 构造 DistributionRepo。
func NewDistributionRepo(p *db.ServicePersistence) *DistributionRepo {
	return &DistributionRepo{db: p.DB, queries: p.Queries}
}

// GetByUserID 按 user_id 查所有分销节点（按 level 升序）。
func (r *DistributionRepo) GetByUserID(ctx context.Context, userID int64) ([]*entity.UserDistribution, error) {
	if userID == 0 {
		return nil, nil
	}
	q, ok := r.queries["distribution.get_by_user_id"]
	if !ok {
		return nil, nil
	}
	var pos []distributionPO
	if err := r.db.WithContext(ctx).Raw(q, userID).Scan(&pos).Error; err != nil {
		return nil, err
	}
	out := make([]*entity.UserDistribution, 0, len(pos))
	for i := range pos {
		out = append(out, pos[i].toEntity())
	}
	return out, nil
}

// GetAncestors 通过 user_distributions 的 path 反查上 N 级祖先。
//
// 取 user 的 path（"1/4/7"），按 "/" 拆出 referrer_id 列表返回。
// 阶段 3 批次 3 用于分佣计算。
func (r *DistributionRepo) GetAncestors(ctx context.Context, userID int64) ([]*entity.UserDistribution, error) {
	if userID == 0 {
		return nil, nil
	}
	const q = "SELECT path FROM user_distributions WHERE user_id = ? AND deleted_at = 0 LIMIT 1"
	var path string
	if err := r.db.WithContext(ctx).Raw(q, userID).Scan(&path).Error; err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	// 拆 path 为 referrer id 列表（path 形如 "1/4/7"），level 从 1 起算。
	parts := splitPath(path)
	if len(parts) == 0 {
		return nil, nil
	}
	// 批量查 ancestors
	args := []interface{}{parts[0]}
	if len(parts) > 1 {
		args = append(args, parts[1])
	} else {
		args = append(args, 0)
	}
	if len(parts) > 2 {
		args = append(args, parts[2])
	} else {
		args = append(args, 0)
	}
	const qa = "SELECT id, user_id, referrer_id, level, path, created_at, updated_at, deleted_at FROM user_distributions WHERE user_id IN (?, ?, ?) AND deleted_at = 0"
	var pos []distributionPO
	if err := r.db.WithContext(ctx).Raw(qa, args...).Scan(&pos).Error; err != nil {
		return nil, err
	}
	out := make([]*entity.UserDistribution, 0, len(pos))
	for i := range pos {
		out = append(out, pos[i].toEntity())
	}
	return out, nil
}

// Create 写一条分销节点。
func (r *DistributionRepo) Create(ctx context.Context, d *entity.UserDistribution) error {
	if d == nil || d.UserID == 0 {
		return nil
	}
	const q = "INSERT INTO user_distributions (user_id, referrer_id, level, path, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)"
	return r.db.WithContext(ctx).Exec(q, d.UserID, d.ReferrerID, d.Level, d.Path, d.CreatedAt, d.UpdatedAt).Error
}

// splitPath 拆 "1/4/7" 为 [1 4 7]。
func splitPath(p string) []int64 {
	var out []int64
	start := 0
	for i := 0; i < len(p); i++ {
		if p[i] == '/' {
			if start < i {
				if v, ok := parseInt64(p[start:i]); ok && v > 0 {
					out = append(out, v)
				}
			}
			start = i + 1
		}
	}
	if start < len(p) {
		if v, ok := parseInt64(p[start:]); ok && v > 0 {
			out = append(out, v)
		}
	}
	return out
}

func parseInt64(s string) (int64, bool) {
	var n int64
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int64(c-'0')
	}
	return n, true
}
