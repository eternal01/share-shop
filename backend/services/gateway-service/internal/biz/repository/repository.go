package repository

import (
	"context"

	"share-shop/services/gateway-service/internal/biz/entity"
)

type RouteRepository interface {
	GetByPath(ctx context.Context, path, method string) (*entity.Route, error)
	List(ctx context.Context, offset, limit int) ([]*entity.Route, error)
	// 阶段 4-4：keyword 模糊 path/target_service + created_at DESC + total。
	ListWithFilter(ctx context.Context, keyword string, offset, limit int) ([]*entity.Route, int64, error)
}
