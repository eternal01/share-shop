//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"

	"share-shop/pkg/audit"
	"share-shop/pkg/bootstrap"
	"share-shop/pkg/db"
	"share-shop/services/product-service/internal/biz/repository"
	"share-shop/services/product-service/internal/biz/usecase"
	"share-shop/services/product-service/internal/data/persistence"
	grpcsvc "share-shop/services/product-service/internal/server/grpc"
	httpx "share-shop/services/product-service/internal/server/http"
)

func initializeApp() (*kratos.App, error) {
	wire.Build(
		wire.Value("configs/config.yaml"),
		bootstrap.LoadServiceConfig,
		newDBConfig,
		db.NewServicePersistence,
		// 仓储 → usecase（直接接 *db.ServicePersistence，repo 内部拿 DB + Queries）
		persistence.NewProductRepo,
		persistence.NewMerchantRepo,
		wire.Bind(new(repository.ProductRepository), new(*persistence.ProductRepo)),
		wire.Bind(new(repository.MerchantRepository), new(*persistence.MerchantRepo)),
		usecase.NewProductUseCase,
		// 阶段 7-3：audit recorder + server with audit
		newAuditRecorder,
		grpcsvc.NewProductServiceServerWithAudit,
		grpcsvc.NewRegister,
		httpx.NewHTTPHandler,
		httpx.NewRegisterRoutes,
		bootstrap.NewServiceAccountVerifier,
		bootstrap.NewApp,
	)
	return nil, nil
}

// newDBConfig 把 bootstrap.ServiceConfig.Persistence 拆成 db.ServiceConfig。
//
// wire 不会自动做字段映射，需要显式声明 provider。
func newDBConfig(cfg bootstrap.ServiceConfig) db.ServiceConfig {
	return cfg.Persistence
}

// newAuditRecorder 阶段 7-3：dev/test 走 in-mem；prod 由 wire override 接 MySQL writer。
func newAuditRecorder() *audit.Recorder {
	return audit.New(audit.NewMemWriter())
}
