//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	"share-shop/pkg/bootstrap"
	"share-shop/pkg/db"
	"share-shop/pkg/svcauth"
	"share-shop/services/share-service/internal/biz/repository"
	"share-shop/services/share-service/internal/biz/usecase"
	shareMQ "share-shop/services/share-service/internal/data/mq"
	"share-shop/services/share-service/internal/data/persistence"
	grpcclient "share-shop/services/share-service/internal/infrastructure/grpcclient"
	grpcsvc "share-shop/services/share-service/internal/server/grpc"
	httpx "share-shop/services/share-service/internal/server/http"
)

func initializeApp() (*serviceRuntime, error) {
	wire.Build(
		wire.Value("configs/config.yaml"),
		bootstrap.LoadServiceConfig,
		newDBConfig,
		db.NewServicePersistence,
		// 仓储 → usecase
		persistence.NewShareRepo,
		persistence.NewCommissionRepo,
		wire.Bind(new(repository.ShareRepository), new(*persistence.ShareRepo)),
		wire.Bind(new(repository.CommissionRepository), new(*persistence.CommissionRepo)),
		// 阶段 3 批次 5：user gRPC 客户端（dev 桩） + 绑到 usecase 接口
		newSvcAuthIssuer,
		newUserClient,
		wire.Bind(new(usecase.DistributionClient), new(*grpcclient.UserClient)),
		wire.Bind(new(usecase.WalletClient), new(*grpcclient.UserClient)),
		usecase.NewShareUseCase,
		newShareConsumer,
		// handler
		grpcsvc.NewShareServiceServer,
		grpcsvc.NewRegister,
		httpx.NewHTTPHandler,
		httpx.NewRegisterRoutes,
		bootstrap.NewServiceAccountVerifier,
		bootstrap.NewApp,
		newServiceRuntime,
	)
	return nil, nil
}

// newDBConfig 把 bootstrap.ServiceConfig.Persistence 拆成 db.ServiceConfig。
func newDBConfig(cfg bootstrap.ServiceConfig) db.ServiceConfig {
	return cfg.Persistence
}

func newShareConsumer(cfg bootstrap.ServiceConfig, uc usecase.ShareUseCase) *shareMQ.ShareConsumer {
	return shareMQ.NewShareConsumer(cfg.Kafka.Brokers, cfg.Kafka.ConsumerGroup, uc)
}

func newUserClient(cfg bootstrap.ServiceConfig, issuer *svcauth.Issuer) *grpcclient.UserClient {
	return grpcclient.NewUserClient(cfg.Clients.User, issuer)
}

func newSvcAuthIssuer(cfg bootstrap.ServiceConfig) *svcauth.Issuer {
	sa := cfg.ServiceAccount
	if sa.Secret == "" || sa.Principal == "" {
		return nil
	}
	issuer, _ := svcauth.NewIssuer(sa.Principal, []byte(sa.Secret))
	return issuer
}
