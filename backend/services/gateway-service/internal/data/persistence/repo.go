// Package persistence 是 gateway-service 的仓储实现。
//
// 阶段 3 批次 5：构造函数接 *db.ServicePersistence，走命名 SQL。
package persistence

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"share-shop/pkg/db"
	"share-shop/services/gateway-service/internal/biz/entity"
)

// routePO 描述 gateway_routes 表。
//
// 表里 status='active' 视为 enabled；本 PO 用独立 Status 字段承接 string 列，
// 再在 toEntity 时转 bool。
type routePO struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Path      string `gorm:"column:path;size:255;index"`
	Method    string `gorm:"column:method;size:16;index"`
	Target    string `gorm:"column:target_service;size:128"`
	Status    string `gorm:"column:status;size:16;default:active"`
	CreatedAt int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt int64  `gorm:"column:deleted_at;default:0"`
}

func (routePO) TableName() string { return "gateway_routes" }

func (p *routePO) toEntity() *entity.Route {
	return &entity.Route{
		ID:        p.ID,
		Path:      p.Path,
		Method:    p.Method,
		Target:    p.Target,
		Enabled:   p.Status == "active",
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		DeletedAt: p.DeletedAt,
	}
}

// RouteRepo 实现 biz/repository.RouteRepository。
type RouteRepo struct {
	db      *gorm.DB
	queries map[string]string
}

// NewRouteRepo 构造 RouteRepo。
func NewRouteRepo(p *db.ServicePersistence) *RouteRepo {
	return &RouteRepo{db: p.DB, queries: p.Queries}
}

// GetByPath 按 (path, method) 查 route。
func (r *RouteRepo) GetByPath(ctx context.Context, path, method string) (*entity.Route, error) {
	if path == "" || method == "" {
		return nil, nil
	}
	const q = "SELECT id, path, method, target_service, status, created_at, updated_at, deleted_at FROM gateway_routes WHERE path = ? AND method = ? AND deleted_at = 0 LIMIT 1"
	var po routePO
	if err := r.db.WithContext(ctx).Raw(q, path, method).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	return po.toEntity(), nil
}

// List 拉所有 enabled 路由。
func (r *RouteRepo) List(ctx context.Context, offset, limit int) ([]*entity.Route, error) {
	items, _, err := r.ListWithFilter(ctx, "", offset, limit)
	return items, err
}

// ListWithFilter 阶段 4-4：keyword 模糊 path/target_service + created_at DESC + total。
func (r *RouteRepo) ListWithFilter(ctx context.Context, keyword string, offset, limit int) ([]*entity.Route, int64, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	keyword = strings.TrimSpace(keyword)

	listQ, ok := r.queries["route.list"]
	if !ok {
		return nil, 0, nil
	}
	var pos []routePO
	if err := r.db.WithContext(ctx).Raw(listQ, keyword, keyword, keyword).Scan(&pos).Error; err != nil {
		return nil, 0, err
	}
	out := make([]*entity.Route, 0, len(pos))
	for i := range pos {
		out = append(out, pos[i].toEntity())
	}

	countQ, ok := r.queries["route.count"]
	if !ok {
		return out, int64(len(out)), nil
	}
	var total int64
	if err := r.db.WithContext(ctx).Raw(countQ, keyword, keyword, keyword).Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	return out, total, nil
}
