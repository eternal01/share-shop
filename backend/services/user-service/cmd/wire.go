//go:build wireinject
// +build wireinject

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/google/wire"

	"share-shop/pkg/bootstrap"
	"share-shop/pkg/cryptox"
	"share-shop/pkg/db"
	"share-shop/services/user-service/internal/biz/repository"
	"share-shop/services/user-service/internal/biz/usecase"
	"share-shop/services/user-service/internal/data/persistence"
	grpcsvc "share-shop/services/user-service/internal/server/grpc"
	httpx "share-shop/services/user-service/internal/server/http"
)

func initializeApp() (*kratos.App, error) {
	wire.Build(
		wire.Value("configs/config.yaml"),
		bootstrap.LoadServiceConfig,
		newDBConfig,
		db.NewServicePersistence,
		// 阶段 7-4：构造 cryptox Box；配置错误 fail-fast。
		bootstrap.NewCryptoxBox,
		newUserRepo,
		persistence.NewDistributionRepo,
		persistence.NewWalletRepo,
		persistence.NewWalletTransactionRepo,
		wire.Bind(new(repository.UserRepository), new(*persistence.UserRepo)),
		wire.Bind(new(repository.DistributionRepository), new(*persistence.DistributionRepo)),
		wire.Bind(new(repository.WalletRepository), new(*persistence.WalletRepo)),
		wire.Bind(new(repository.WalletTransactionRepository), new(*persistence.WalletTransactionRepo)),
		usecase.NewUserUseCase,
		// handler
		grpcsvc.NewUserServiceServer,
		grpcsvc.NewRegister,
		httpx.NewHTTPHandler,
		httpx.NewRegisterRoutes,
		bootstrap.NewServiceAccountVerifier,
		bootstrap.NewApp,
	)
	return nil, nil
}

// newDBConfig 把 bootstrap.ServiceConfig.Persistence 拆成 db.ServiceConfig。
func newDBConfig(cfg bootstrap.ServiceConfig) db.ServiceConfig {
	return cfg.Persistence
}

// newUserRepo 阶段 7-4：把 cryptox.Box 注入到 UserRepo；box 构造失败 panic。
func newUserRepo(p *db.ServicePersistence, box *cryptox.Box) *persistence.UserRepo {
	return persistence.NewUserRepoWithCryptox(p, box)
}
