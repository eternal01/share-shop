//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	"share-shop/pkg/bootstrap"
	"share-shop/pkg/db"
	pkgredis "share-shop/pkg/redis"
	"share-shop/services/marketing-service/internal/biz/repository"
	"share-shop/services/marketing-service/internal/biz/usecase"
	"share-shop/services/marketing-service/internal/data/cache"
	marketingMQ "share-shop/services/marketing-service/internal/data/mq"
	"share-shop/services/marketing-service/internal/data/persistence"
	grpcsvc "share-shop/services/marketing-service/internal/server/grpc"
	httpx "share-shop/services/marketing-service/internal/server/http"
)

func initializeApp() (*serviceRuntime, error) {
	wire.Build(
		wire.Value("configs/config.yaml"),
		bootstrap.LoadServiceConfig,
		newDBConfig,
		db.NewServicePersistence,
		// 仓储 → usecase
		persistence.NewRecommendationRepo,
		wire.Bind(new(repository.RecommendationRepository), new(*persistence.RecommendationRepo)),
		// 阶段 3 批次 5：Redis 缓存（dev 模式 addr 空时 client=nil）
		newRedisClient,
		cache.NewMarketingCache,
		wire.Bind(new(usecase.HotCache), new(*cache.MarketingCache)),
		usecase.NewMarketingUseCase,
		newMarketingConsumer,
		// handler
		grpcsvc.NewMarketingServiceServer,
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

// newRedisClient 把 cfg.Redis 桥到 redis client（dev 模式 addr 空时返 nil）。
func newMarketingConsumer(cfg bootstrap.ServiceConfig, uc usecase.MarketingUseCase) *marketingMQ.MarketingConsumer {
	return marketingMQ.NewMarketingConsumer(cfg.Kafka.Brokers, cfg.Kafka.ConsumerGroup, uc)
}

func newRedisClient(cfg bootstrap.ServiceConfig) *pkgredis.Client {
	if cfg.Redis.Addr == "" {
		return nil
	}
	c, _ := pkgredis.NewClient(pkgredis.Config{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	return c
}
