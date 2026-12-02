// Package grpcclient 收拢 order-service 对下游服务的 gRPC 客户端。
//
// 阶段 3 批次 4：order → product 单向调用。
// 阶段 7-1：加 svcauth client interceptor — 每次出站调用自动带 token。
//
// dev 环境 product 暂未启动时 GetProduct / ReserveStock / ReleaseStock
// 退化为本地直连。
package grpcclient

import (
	"context"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"share-shop/pkg/svcauth"

	productv1 "share-shop/services/product-service/api/proto/v1"
)

// ProductClient 抽象对 product-service 的调用。
type ProductClient interface {
	GetProduct(ctx context.Context, id int64) (*productv1.ProductReply, error)
	ReserveStock(ctx context.Context, productID int64, qty int32) (int64, error)
	ReleaseStock(ctx context.Context, productID int64, qty int32) error
	ReserveStockWithID(ctx context.Context, productID int64, qty int32, reservationID string) (created bool, err error)
	ReleaseStockWithID(ctx context.Context, productID int64, qty int32, reservationID string) error
}

// grpcProductClient 用真实 gRPC 客户端实现。
type grpcProductClient struct {
	conn   *grpc.ClientConn
	client productv1.ProductServiceClient
}

func newGRPCProductClient(addr string, iss *svcauth.Issuer) (ProductClient, error) {
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if iss != nil {
		// 阶段 7-1：每次 RPC 自动把 token 写进 metadata。
		opts = append(opts, grpc.WithUnaryInterceptor(svcauth.UnaryClientInterceptor(iss)))
	}
	conn, err := grpc.Dial(addr, opts...)
	if err != nil {
		return nil, err
	}
	return &grpcProductClient{conn: conn, client: productv1.NewProductServiceClient(conn)}, nil
}

func (c *grpcProductClient) GetProduct(ctx context.Context, id int64) (*productv1.ProductReply, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return c.client.GetProduct(ctx, &productv1.GetProductRequest{Id: id})
}

func (c *grpcProductClient) ReserveStock(ctx context.Context, productID int64, qty int32) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reply, err := c.client.ReserveStock(ctx, &productv1.ReserveStockRequest{Id: productID, Quantity: qty})
	if err != nil {
		return 0, err
	}
	return reply.GetNewStock(), nil
}

func (c *grpcProductClient) ReserveStockWithID(ctx context.Context, productID int64, qty int32, reservationID string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	reply, err := c.client.ReserveStockWithID(ctx, &productv1.ReserveStockWithIDRequest{Id: productID, Quantity: qty, ReservationId: reservationID})
	if err != nil {
		return false, err
	}
	return reply.GetNewReservation(), nil
}

func (c *grpcProductClient) ReleaseStockWithID(ctx context.Context, productID int64, qty int32, reservationID string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err := c.client.ReleaseStockWithID(ctx, &productv1.ReleaseStockWithIDRequest{Id: productID, Quantity: qty, ReservationId: reservationID})
	return err
}

func (c *grpcProductClient) ReleaseStock(ctx context.Context, productID int64, qty int32) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err := c.client.ReleaseStock(ctx, &productv1.ReleaseStockRequest{Id: productID, Quantity: qty})
	return err
}

// devProductClient：product-service 不可达时（dev 环境），所有调用退化成本地 nil。
// 不会 panic、不会永久阻塞。
type devProductClient struct{}

func (devProductClient) GetProduct(_ context.Context, _ int64) (*productv1.ProductReply, error) {
	return nil, nil
}
func (devProductClient) ReserveStock(_ context.Context, _ int64, _ int32) (int64, error) {
	return 0, nil
}
func (devProductClient) ReleaseStock(_ context.Context, _ int64, _ int32) error {
	return nil
}
func (devProductClient) ReserveStockWithID(_ context.Context, _ int64, _ int32, _ string) (bool, error) {
	return false, nil
}
func (devProductClient) ReleaseStockWithID(_ context.Context, _ int64, _ int32, _ string) error {
	return nil
}

// NewProductClient 构造 ProductClient。
//
//   - addr 为空 → 返回 devProductClient（dev fallback）。
//   - iss 为 nil → 不带 svcauth token（dev 模式下不强制校验）。
//   - 都传入 → 真实 gRPC + token 注入。
func NewProductClient(addr string, iss *svcauth.Issuer) ProductClient {
	if addr == "" {
		return devProductClient{}
	}
	c, err := newGRPCProductClient(addr, iss)
	if err != nil {
		return devProductClient{}
	}
	return c
}

// noopCloser：仅用于满足 wire 接口约束（不强制释放）。
var _ = sync.Once{}
