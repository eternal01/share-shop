// Package grpc 实现 product-service 的 gRPC server。
//
// 阶段 3 批次 1：注入 biz.ProductUseCase，把 5 个 RPC 从 Unimplemented 切换到 usecase 调用。
// 阶段 3 批次 4：补 ReserveStock / ReleaseStock RPC，供 order-service 跨服务调。
// 阶段 7-3：管理后台写操作（CreateProduct / UpdateProduct）落 audit log。
package grpc

import (
	"context"
	"strconv"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"

	"share-shop/pkg/audit"
	v1 "share-shop/services/product-service/api/proto/v1"
	"share-shop/services/product-service/internal/biz/entity"
	"share-shop/services/product-service/internal/biz/usecase"
)

// ProductServiceServer 实现 v1.ProductServiceServer 接口。
type ProductServiceServer struct {
	v1.UnimplementedProductServiceServer
	uc    usecase.ProductUseCase
	audit *audit.Recorder // 阶段 7-3；nil = 不发 audit（兼容旧用法）
}

// NewProductServiceServer 构造 gRPC server，注入 usecase。
func NewProductServiceServer(uc usecase.ProductUseCase) *ProductServiceServer {
	return &ProductServiceServer{uc: uc}
}

// NewProductServiceServerWithAudit 阶段 7-3：把 audit recorder 注入。
func NewProductServiceServerWithAudit(uc usecase.ProductUseCase, ar *audit.Recorder) *ProductServiceServer {
	return &ProductServiceServer{uc: uc, audit: ar}
}

// NewRegister 返回一个闭包，把 ProductServiceServer 注册到 Kratos gRPC server 上。
func NewRegister(server *ProductServiceServer) func(*kratosgrpc.Server) {
	return func(srv *kratosgrpc.Server) {
		if srv == nil || srv.Server == nil {
			return
		}
		v1.RegisterProductServiceServer(srv.Server, server)
	}
}

func (s *ProductServiceServer) CreateProduct(ctx context.Context, req *v1.CreateProductRequest) (*v1.ProductReply, error) {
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
	err := s.uc.CreateProduct(ctx, p)
	s.emitAudit(ctx, err, "product.create", resourceID(p.ID), map[string]string{
		"name": p.Name, "merchant_id": i64s(p.MerchantID),
	})
	if err != nil {
		return nil, toGRPCErr(err)
	}
	return toProductReply(p), nil
}

func (s *ProductServiceServer) GetProduct(ctx context.Context, req *v1.GetProductRequest) (*v1.ProductReply, error) {
	p, err := s.uc.GetProduct(ctx, req.GetId())
	if err != nil {
		return nil, toGRPCErr(err)
	}
	if p == nil {
		return nil, status.Error(codes.NotFound, "product not found")
	}
	return toProductReply(p), nil
}

func (s *ProductServiceServer) UpdateProduct(ctx context.Context, req *v1.UpdateProductRequest) (*v1.ProductReply, error) {
	p := &entity.Product{
		ID:       req.GetId(),
		Name:     req.Name,
		Category: req.Category,
		SKU:      req.Sku,
		Price:    req.Price,
		Stock:    req.Stock,
	}
	err := s.uc.UpdateProduct(ctx, p)
	s.emitAudit(ctx, err, "product.update", resourceID(p.ID), map[string]string{
		"name": p.Name, "price": i64s(p.Price), "stock": i64s(p.Stock),
	})
	if err != nil {
		return nil, toGRPCErr(err)
	}
	return toProductReply(p), nil
}

func (s *ProductServiceServer) DeleteProduct(_ context.Context, _ *v1.DeleteProductRequest) (*v1.DeleteReply, error) {
	return &v1.DeleteReply{Success: true}, nil
}

func (s *ProductServiceServer) ListProducts(ctx context.Context, req *v1.ListProductsRequest) (*v1.ListProductsReply, error) {
	page := int(req.GetPage())
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * int(req.GetPageSize())
	// 阶段 4-4：keyword 透传 + status 默认 active + total 由仓储返。
	products, total, err := s.uc.ListProductsWithFilter(ctx, req.GetKeyword(), "active", offset, int(req.GetPageSize()))
	if err != nil {
		return nil, toGRPCErr(err)
	}
	reply := &v1.ListProductsReply{Total: total}
	for _, p := range products {
		reply.Products = append(reply.Products, toProductReply(p))
	}
	return reply, nil
}

// ReserveStock 库存预占（跨服务由 order-service 调用）。
func (s *ProductServiceServer) ReserveStock(ctx context.Context, req *v1.ReserveStockRequest) (*v1.ReserveStockReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	newStock, err := s.uc.ReserveStock(ctx, req.GetId(), int(req.GetQuantity()))
	if err != nil {
		return nil, toGRPCErr(err)
	}
	return &v1.ReserveStockReply{NewStock: newStock, Success: true}, nil
}

// ReleaseStock 库存释放。
func (s *ProductServiceServer) ReserveStockWithID(ctx context.Context, req *v1.ReserveStockWithIDRequest) (*v1.ReserveStockReply, error) {
	if req == nil || req.GetReservationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "reservation_id is required")
	}
	newStock, created, err := s.uc.ReserveStockWithID(ctx, req.GetId(), int(req.GetQuantity()), req.GetReservationId())
	if err != nil {
		return nil, toGRPCErr(err)
	}
	return &v1.ReserveStockReply{NewStock: newStock, Success: true, NewReservation: created}, nil
}

func (s *ProductServiceServer) ReleaseStockWithID(ctx context.Context, req *v1.ReleaseStockWithIDRequest) (*v1.ReleaseStockReply, error) {
	if req == nil || req.GetReservationId() == "" {
		return nil, status.Error(codes.InvalidArgument, "reservation_id is required")
	}
	if err := s.uc.ReleaseStockWithID(ctx, req.GetId(), int(req.GetQuantity()), req.GetReservationId()); err != nil {
		return nil, toGRPCErr(err)
	}
	return &v1.ReleaseStockReply{Success: true}, nil
}

func (s *ProductServiceServer) ReleaseStock(ctx context.Context, req *v1.ReleaseStockRequest) (*v1.ReleaseStockReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	if err := s.uc.ReleaseStock(ctx, req.GetId(), int(req.GetQuantity())); err != nil {
		return nil, toGRPCErr(err)
	}
	return &v1.ReleaseStockReply{Success: true}, nil
}

func toProductReply(p *entity.Product) *v1.ProductReply {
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

// emitAudit 阶段 7-3：发审计事件，nil recorder 时静默跳过。
//
//   - err == nil → result=ok
//   - errs.BadRequest/NotFound/Conflict → result=denied（业务拒绝）
//   - 其它 → result=error
func (s *ProductServiceServer) emitAudit(ctx context.Context, err error, action, resource string, meta map[string]string) {
	if s.audit == nil {
		return
	}
	result := audit.ResultOK
	if err != nil {
		if _, ok := status.FromError(err); ok {
			result = audit.ResultDeny
		} else {
			result = audit.ResultError
		}
	}
	s.audit.Emit(ctx, audit.Event{
		Actor:    audit.ActorFromContext(ctx),
		Action:   action,
		Resource: resource,
		Result:   result,
		Meta:     meta,
	})
}

func resourceID(id int64) string { return "product:" + i64s(id) }
func i64s(v int64) string        { return strconv.FormatInt(v, 10) }
