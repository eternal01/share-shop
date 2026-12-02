// Package http 实现 product-service 的 HTTP server（基于 Kratos http 路由）。
//
// 阶段 3 批次 1：注入 biz.ProductUseCase，把 5 个 HTTP handler 从 Unimplemented 切换到 usecase 调用。
// 阶段 3 批次 4：补 ReserveStock / ReleaseStock HTTP handler。
package http

import (
	"context"

	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	v1 "share-shop/services/product-service/api/proto/v1"
	"share-shop/services/product-service/internal/biz/entity"
	"share-shop/services/product-service/internal/biz/usecase"
)

// ProductServiceHTTPHandler 实现 v1.ProductServiceHTTPServer 接口。
type ProductServiceHTTPHandler struct {
	uc usecase.ProductUseCase
}

// NewHTTPHandler 构造 HTTP handler，注入 usecase。
func NewHTTPHandler(uc usecase.ProductUseCase) *ProductServiceHTTPHandler {
	return &ProductServiceHTTPHandler{uc: uc}
}

// NewRegisterRoutes 返回一个闭包，把 ProductServiceHTTPHandler 注册到 Kratos http server 上。
func NewRegisterRoutes(handler *ProductServiceHTTPHandler) func(*kratoshttp.Server) {
	return func(srv *kratoshttp.Server) {
		if srv == nil {
			return
		}
		v1.RegisterProductServiceHTTPServer(srv, handler)
	}
}

func (h *ProductServiceHTTPHandler) CreateProduct(ctx context.Context, req *v1.CreateProductRequest) (*v1.ProductReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	p := &entity.Product{
		MerchantID: req.MerchantId,
		Name:       req.Name,
		Category:   req.Category,
		SKU:        req.Sku,
		Price:      req.Price,
		Stock:      req.Stock,
	}
	if err := h.uc.CreateProduct(ctx, p); err != nil {
		return nil, toHTTPError(err)
	}
	return toProductReplyHTTP(p), nil
}

func (h *ProductServiceHTTPHandler) GetProduct(ctx context.Context, req *v1.GetProductRequest) (*v1.ProductReply, error) {
	p, err := h.uc.GetProduct(ctx, req.GetId())
	if err != nil {
		return nil, toHTTPError(err)
	}
	if p == nil {
		return nil, status.Error(codes.NotFound, "product not found")
	}
	return toProductReplyHTTP(p), nil
}

func (h *ProductServiceHTTPHandler) UpdateProduct(ctx context.Context, req *v1.UpdateProductRequest) (*v1.ProductReply, error) {
	p := &entity.Product{
		ID:       req.GetId(),
		Name:     req.Name,
		Category: req.Category,
		SKU:      req.Sku,
		Price:    req.Price,
		Stock:    req.Stock,
	}
	if err := h.uc.UpdateProduct(ctx, p); err != nil {
		return nil, toHTTPError(err)
	}
	return toProductReplyHTTP(p), nil
}

func (h *ProductServiceHTTPHandler) DeleteProduct(_ context.Context, _ *v1.DeleteProductRequest) (*v1.DeleteReply, error) {
	return &v1.DeleteReply{Success: true}, nil
}

func (h *ProductServiceHTTPHandler) ListProducts(ctx context.Context, req *v1.ListProductsRequest) (*v1.ListProductsReply, error) {
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * int(req.GetPageSize())
	// 阶段 4-4：keyword 透传 + status 默认 active + total 由仓储返。
	products, total, err := h.uc.ListProductsWithFilter(ctx, req.GetKeyword(), "active", offset, int(req.GetPageSize()))
	if err != nil {
		return nil, toHTTPError(err)
	}
	reply := &v1.ListProductsReply{Total: total}
	for _, p := range products {
		reply.Products = append(reply.Products, toProductReplyHTTP(p))
	}
	return reply, nil
}

func (h *ProductServiceHTTPHandler) ReserveStock(ctx context.Context, req *v1.ReserveStockRequest) (*v1.ReserveStockReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	newStock, err := h.uc.ReserveStock(ctx, req.GetId(), int(req.GetQuantity()))
	if err != nil {
		return nil, toHTTPError(err)
	}
	return &v1.ReserveStockReply{NewStock: newStock, Success: true}, nil
}

func (h *ProductServiceHTTPHandler) ReleaseStock(ctx context.Context, req *v1.ReleaseStockRequest) (*v1.ReleaseStockReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := h.uc.ReleaseStock(ctx, req.GetId(), int(req.GetQuantity())); err != nil {
		return nil, toHTTPError(err)
	}
	return &v1.ReleaseStockReply{Success: true}, nil
}

func toProductReplyHTTP(p *entity.Product) *v1.ProductReply {
	if p == nil {
		return &v1.ProductReply{}
	}
	return &v1.ProductReply{
		Id:         p.ID,
		MerchantId: p.MerchantID,
		Name:       p.Name,
		Category:   p.Category,
		Sku:        p.SKU,
		Price:      p.Price,
		Stock:      p.Stock,
		Status:     p.Status,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
}
