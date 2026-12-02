//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"errors"

	"github.com/google/wire"

	"share-shop/pkg/bootstrap"
	"share-shop/pkg/db"
	"share-shop/pkg/idempotency"
	"share-shop/pkg/mq"
	"share-shop/pkg/svcauth"
	"share-shop/services/order-service/internal/biz/repository"
	"share-shop/services/order-service/internal/biz/usecase"
	"share-shop/services/order-service/internal/data/persistence"
	grpcclient "share-shop/services/order-service/internal/infrastructure/grpcclient"
	mqinfra "share-shop/services/order-service/internal/infrastructure/mq"
	"share-shop/services/order-service/internal/infrastructure/outbox"
	grpcsvc "share-shop/services/order-service/internal/server/grpc"
	httpx "share-shop/services/order-service/internal/server/http"
)

func initializeApp() (*serviceRuntime, error) {
	wire.Build(
		wire.Value("configs/config.yaml"),
		bootstrap.LoadServiceConfig,
		newDBConfig,
		db.NewServicePersistence,
		// 仓储 → usecase
		persistence.NewOrderRepo,
		persistence.NewOrderItemRepo,
		persistence.NewOutboxRepo,
		wire.Bind(new(repository.OrderRepository), new(*persistence.OrderRepo)),
		wire.Bind(new(repository.OrderItemRepository), new(*persistence.OrderItemRepo)),
		wire.Bind(new(outbox.Store), new(*persistence.OutboxRepo)),
		// 阶段 3 批次 4：跨服务 product 客户端 + Kafka 事件发布
		newProductClient,
		newOrderEventPublisher,
		newOutboxProducer,
		outbox.NewDispatcher,
		// 阶段 4-7：支付回调验签 secret（dev 留空 → 不验签）
		newPaymentCallbackConfig,
		usecase.NewOrderUseCase,
		// handler
		newOrderIdemManager,
		grpcsvc.NewOrderServiceServerWithIdem,
		grpcsvc.NewRegister,
		httpx.NewHTTPHandler,
		httpx.NewRegisterRoutes,
		// 阶段 7-1：服务账号 issuer (出站 token 注入) + verifier (入站校验)
		newSvcAuthIssuer,
		bootstrap.NewServiceAccountVerifier,
		bootstrap.NewApp,
		newServiceRuntime,
	)
	return nil, nil
}

// newOrderIdemManager 阶段 7-2：构造幂等性 manager。
//
// 现阶段 dev 模式用 in-mem store（重启清空）；prod 应换成 Redis 实现。
// 这个 provider 永远是 non-nil — wire 注入，handler 拿到 manager；
// dev 模式关掉 Idempotency-Key header 时 Manager.Do 直接透传，不影响业务。
func newOrderIdemManager() *idempotency.Manager {
	return idempotency.New(idempotency.NewMemStore(), 0)
}

// newDBConfig 把 bootstrap.ServiceConfig.Persistence 拆成 db.ServiceConfig。
func newDBConfig(cfg bootstrap.ServiceConfig) db.ServiceConfig {
	return cfg.Persistence
}

// newProductClient 把 cfg.Clients.Product 桥到 product gRPC 客户端。
// iss 为 nil 时不带 svcauth token（dev）。
func newProductClient(cfg bootstrap.ServiceConfig, iss *svcauth.Issuer) usecase.ProductStockClient {
	return productStockAdapter{cli: grpcclient.NewProductClient(cfg.Clients.Product, iss)}
}

// newSvcAuthIssuer 阶段 7-1：构造本服务出站用的 svcauth issuer。
//
// dev 模式 secret/principal 任一为空时返回 nil（client 不带 token），
// 与入站 verifier 行为对齐 — 整个仓库可以"dev 全空、prod 全填"二选一。
func newSvcAuthIssuer(cfg bootstrap.ServiceConfig) *svcauth.Issuer {
	sa := cfg.ServiceAccount
	if sa.Secret == "" || sa.Principal == "" {
		return nil
	}
	iss, _ := svcauth.NewIssuer(sa.Principal, []byte(sa.Secret))
	return iss
}

// newOrderEventPublisher 从 cfg.Kafka.Brokers 构造事件发布器。
func newOrderEventPublisher(cfg bootstrap.ServiceConfig) usecase.OrderEventPublisher {
	return mqinfra.NewOrderEventPublisherFromBrokers(cfg.Kafka.Brokers)
}

func newOutboxProducer(cfg bootstrap.ServiceConfig) (mq.Producer, error) {
	return mqinfra.NewKafkaProducer(cfg.Kafka.Brokers)
}

// newPaymentCallbackConfig 阶段 4-7：从 cfg.Payment 抽 usecase.PaymentCallbackConfig。
func newPaymentCallbackConfig(cfg bootstrap.ServiceConfig) usecase.PaymentCallbackConfig {
	return usecase.PaymentCallbackConfig{Secret: cfg.Payment.CallbackSecret}
}

// productStockAdapter 把 gRPC client 提供的商品查询、库存预占和释放能力
// 收敛成订单用例需要的接口。
type productStockAdapter struct {
	cli grpcclient.ProductClient
}

func (a productStockAdapter) GetProductPrice(ctx context.Context, productID int64) (int64, error) {
	reply, err := a.cli.GetProduct(ctx, productID)
	if err != nil {
		return 0, err
	}
	if reply == nil {
		return 0, errors.New("product not found")
	}
	return reply.GetPrice(), nil
}

func (a productStockAdapter) ReserveStock(ctx context.Context, productID int64, qty int) error {
	_, err := a.cli.ReserveStock(ctx, productID, int32(qty))
	return err
}
func (a productStockAdapter) ReleaseStock(ctx context.Context, productID int64, qty int) error {
	return a.cli.ReleaseStock(ctx, productID, int32(qty))
}
func (a productStockAdapter) ReserveStockWithID(ctx context.Context, productID int64, qty int, reservationID string) (bool, error) {
	return a.cli.ReserveStockWithID(ctx, productID, int32(qty), reservationID)
}
func (a productStockAdapter) ReleaseStockWithID(ctx context.Context, productID int64, qty int, reservationID string) error {
	return a.cli.ReleaseStockWithID(ctx, productID, int32(qty), reservationID)
}
