package usecase

import (
	"context"
	"time"

	"share-shop/pkg/errs"
	"share-shop/services/product-service/internal/biz/entity"
	"share-shop/services/product-service/internal/biz/repository"
)

type ProductUseCase interface {
	CreateProduct(ctx context.Context, product *entity.Product) error
	UpdateProduct(ctx context.Context, product *entity.Product) error
	GetProduct(ctx context.Context, id int64) (*entity.Product, error)
	ListProducts(ctx context.Context, offset, limit int) ([]*entity.Product, error)
	// 阶段 4-4：keyword 模糊 + status 过滤 + created_at DESC + total。
	ListProductsWithFilter(ctx context.Context, keyword, status string, offset, limit int) ([]*entity.Product, int64, error)
	// 阶段 3 批次 4 引入：库存预占 / 释放（订单服务跨服务调）
	ReserveStock(ctx context.Context, productID int64, qty int) (int64, error)
	ReleaseStock(ctx context.Context, productID int64, qty int) error
}

type productUseCase struct {
	productRepo  repository.ProductRepository
	merchantRepo repository.MerchantRepository
}

func NewProductUseCase(productRepo repository.ProductRepository, merchantRepo repository.MerchantRepository) ProductUseCase {
	return &productUseCase{
		productRepo:  productRepo,
		merchantRepo: merchantRepo,
	}
}

func (uc *productUseCase) CreateProduct(ctx context.Context, product *entity.Product) error {
	if product == nil {
		return errs.BadRequest("product data is required")
	}
	if product.MerchantID == 0 {
		return errs.BadRequest("merchant id is required")
	}
	if product.Status == "" {
		product.Status = "active"
	}
	if product.CreatedAt == 0 {
		product.CreatedAt = time.Now().Unix()
	}
	product.UpdatedAt = time.Now().Unix()

	if uc.merchantRepo != nil {
		if _, err := uc.merchantRepo.GetByID(ctx, product.MerchantID); err != nil {
			return err
		}
	}
	return uc.productRepo.Create(ctx, product)
}

func (uc *productUseCase) UpdateProduct(ctx context.Context, product *entity.Product) error {
	if product == nil || product.ID == 0 {
		return errs.BadRequest("invalid product payload")
	}
	product.UpdatedAt = time.Now().Unix()
	return uc.productRepo.Update(ctx, product)
}

func (uc *productUseCase) GetProduct(ctx context.Context, id int64) (*entity.Product, error) {
	if id == 0 {
		return nil, errs.BadRequest("product id is required")
	}
	return uc.productRepo.GetByID(ctx, id)
}

func (uc *productUseCase) ListProducts(ctx context.Context, offset, limit int) ([]*entity.Product, error) {
	if limit <= 0 {
		limit = 20
	}
	return uc.productRepo.List(ctx, offset, limit)
}

// ListProductsWithFilter 阶段 4-4：keyword + status + created_at DESC + total。
func (uc *productUseCase) ListProductsWithFilter(ctx context.Context, keyword, status string, offset, limit int) ([]*entity.Product, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	return uc.productRepo.ListWithFilter(ctx, keyword, status, offset, limit)
}

// ReserveStock 预占库存；库存不足返 errs.InsufficientStock。
func (uc *productUseCase) ReserveStock(ctx context.Context, productID int64, qty int) (int64, error) {
	if productID == 0 || qty <= 0 {
		return 0, errs.BadRequest("invalid product id or qty")
	}
	newStock, err := uc.productRepo.ReserveStock(ctx, productID, qty)
	if err != nil {
		return 0, errs.InsufficientStock(err.Error())
	}
	return newStock, nil
}

// ReleaseStock 释放库存（取消订单时）。
func (uc *productUseCase) ReleaseStock(ctx context.Context, productID int64, qty int) error {
	if productID == 0 || qty <= 0 {
		return errs.BadRequest("invalid product id or qty")
	}
	return uc.productRepo.ReleaseStock(ctx, productID, qty)
}
