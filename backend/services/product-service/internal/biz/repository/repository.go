package repository

import (
	"context"

	"share-shop/services/product-service/internal/biz/entity"
)

type ProductRepository interface {
	Create(ctx context.Context, product *entity.Product) error
	Update(ctx context.Context, product *entity.Product) error
	GetByID(ctx context.Context, id int64) (*entity.Product, error)
	List(ctx context.Context, offset, limit int) ([]*entity.Product, error)
	// 阶段 4-4：keyword 模糊 + status 过滤（"all" 不过滤）+ created_at DESC + total。
	ListWithFilter(ctx context.Context, keyword, status string, offset, limit int) ([]*entity.Product, int64, error)
	// 阶段 3 批次 4 引入：库存预占 / 释放
	ReserveStock(ctx context.Context, productID int64, qty int) (int64, error)
	ReleaseStock(ctx context.Context, productID int64, qty int) error
}

type MerchantRepository interface {
	GetByID(ctx context.Context, id int64) (*entity.Merchant, error)
}
