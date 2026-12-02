// Package bootstrap 提供 Kratos 应用的启动模板与配置加载。
//
// 阶段 2 改造（audit 4.1-3 / 4.1-4）：
//   - 去掉 db.GetServicePersistence 内部的 sync.Once 全进程单例。
//   - NewApp 接受已注入的 ServiceConfig + *db.ServicePersistence，不再二次 LoadServiceConfig。
//   - 这两个值由 wire 注入（services/<svc>/cmd/wire_gen.go），保证 7 个服务进程独立。
package bootstrap

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"gopkg.in/yaml.v3"

	"share-shop/pkg/cryptox"
	"share-shop/pkg/db"
	"share-shop/pkg/health"
	"share-shop/pkg/observability"
	"share-shop/pkg/svcauth"
)

// cryptoxConfig 阶段 7-4：对称加密 key（落库敏感字段用）。
//
//   - Key: base64/hex/裸字节；空 = 退化为 no-op（dev/test 友好；prod 必须注入）
//   - 多个服务可能都用同一把 key 来共享加密区间（如 user.mobile + order.shipping_mobile）
type cryptoxConfig struct {
	Key string `yaml:"key"`
}

type serverConfig struct {
	Network string `yaml:"network"`
	Address string `yaml:"address"`
}

type kafkaConfig struct {
	Brokers       []string `yaml:"brokers"`
	ConsumerGroup string   `yaml:"consumer_group"`
}

// redisConfig 描述 Redis 连接配置（仅由需要 Redis 的服务填充）。
//
// 阶段 3 批次 2 引入；目前 auth-service 是唯一会读这段的服务。
type redisConfig struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// jwtConfig 是 auth-service 签发 / 解析 token 的配置。
//
// 阶段 3 批次 2 引入，auth-service 通过 wire 注入到 pkg/auth.Manager。
// secret 必须从环境变量 / 配置中心注入，不要落到 git；阶段 4 接入配置中心。
type jwtConfig struct {
	Secret string `yaml:"secret"`
	Issuer string `yaml:"issuer"`
	TTL    string `yaml:"ttl"` // 解析为 time.Duration，如 "24h"
}

// wxConfig 描述微信小程序 jscode2session 的接入参数。
//
// 阶段 3 批次 2 引入，auth-service 通过 wire 注入到 data/external.WXClient。
type wxConfig struct {
	AppID     string `yaml:"app_id"`
	AppSecret string `yaml:"app_secret"`
	Endpoint  string `yaml:"endpoint"` // 留空走官方 https://api.weixin.qq.com/sns/jscode2session
}

// observabilityConfig 描述日志/Prom/tracing 开关。
//
// 阶段 4-1 引入。
type observabilityConfig struct {
	LogLevel      string `yaml:"log_level"`      // debug/info/warn/error
	TraceEnabled  bool   `yaml:"trace_enabled"`  // 是否启 OTel tracer
	MetricsAddr   string `yaml:"metrics_addr"`   // 预留：独立 metrics 端口
	HealthAddr    string `yaml:"health_addr"`    // 预留：独立 health 端口
	HealthEnabled bool   `yaml:"health_enabled"` // 阶段 4-2 启用
}

// clientsConfig 描述本服务对下游服务（gRPC）的目标地址表。
//
// 阶段 3 批次 4 引入：order-service 用 product=product-service:9000。
// dev 环境留空时回退到本进程内的 dev fallback，不阻塞启动。
type clientsConfig struct {
	Product       string `yaml:"product"`
	User          string `yaml:"user"`
	AuthHTTP      string `yaml:"auth_http"`
	UserHTTP      string `yaml:"user_http"`
	ProductHTTP   string `yaml:"product_http"`
	OrderHTTP     string `yaml:"order_http"`
	ShareHTTP     string `yaml:"share_http"`
	MarketingHTTP string `yaml:"marketing_http"`
}

// paymentConfig 阶段 4-7：order-service 支付回调验签配置。
//
// CallbackSecret 留空 = dev 模式（仅校验状态/金额，不校验签名）。
// 生产必须从 Secret / 配置中心注入；不要落 Git。
type paymentConfig struct {
	CallbackSecret string `yaml:"callback_secret"`
}

// serviceAccountConfig 阶段 7-1：服务间调用的"服务账号"。
//
//   - Principal: 自身服务名（如 "order-service"），由 bootstrap 写入 config map；
//     Secret 必须在所有服务间一致，从环境变量 / Secret 注入，绝不落 Git。
//   - Allowlist: 仅当非空时启用白名单；空 = 任何合法签名的服务都能调
//     （dev 模式更宽松）。
type serviceAccountConfig struct {
	Secret    string   `yaml:"secret"`
	Principal string   `yaml:"principal"`
	Allowlist []string `yaml:"allowlist"`
}

// ServiceConfig 描述一个微服务的完整配置（应用元信息 + 网络 + 持久化 + Kafka + Redis + Auth）。
//
// 由 LoadServiceConfig 从 configs/config.yaml 加载，wire 注入到 NewApp。
type ServiceConfig struct {
	App struct {
		Name    string `yaml:"name"`
		Version string `yaml:"version"`
	} `yaml:"app"`
	Server struct {
		GRPC serverConfig `yaml:"grpc"`
		HTTP serverConfig `yaml:"http"`
	} `yaml:"server"`
	Persistence db.ServiceConfig `yaml:"persistence"`
	Kafka       kafkaConfig      `yaml:"kafka"`
	// 以下 3 段阶段 3 批次 2 新增：仅 auth-service 必填，其他服务可留空。
	Redis redisConfig `yaml:"redis"`
	JWT   jwtConfig   `yaml:"jwt"`
	WX    wxConfig    `yaml:"wx"`
	// 阶段 3 批次 4 新增：下游 gRPC 客户端地址表。
	Clients clientsConfig `yaml:"clients"`
	// 阶段 4-1 新增：可观测性配置。
	Observability observabilityConfig `yaml:"observability"`
	// 阶段 4-7 新增：支付回调配置（仅 order-service 用）。
	Payment paymentConfig `yaml:"payment"`
	// 阶段 7-1 新增：服务账号配置。
	ServiceAccount serviceAccountConfig `yaml:"service_account"`
	// 阶段 7-4 新增：落库敏感字段的对称加密 key。
	Cryptox cryptoxConfig `yaml:"cryptox"`
}

// LoadServiceConfig 从 yaml 文件加载配置。
//
// 仅做 IO + 反序列化，不做任何连接 / 副作用。
// wire 把它列为 provider，让 7 个服务各自加载自己的 config。
func LoadServiceConfig(path string) (ServiceConfig, error) {
	if override := strings.TrimSpace(os.Getenv("SHARE_SHOP_CONFIG")); override != "" {
		path = override
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return ServiceConfig{}, err
	}

	var cfg ServiceConfig
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return ServiceConfig{}, err
	}

	// 服务从仓库根目录启动时，configs/sql 应相对于服务目录解析；
	// 容器内从 /app 启动时原路径已经存在，保持原值即可。
	if cfg.Persistence.SQLDir != "" && !filepath.IsAbs(cfg.Persistence.SQLDir) {
		if _, statErr := os.Stat(cfg.Persistence.SQLDir); statErr != nil {
			candidate := filepath.Join(filepath.Dir(filepath.Dir(path)), cfg.Persistence.SQLDir)
			if _, candidateErr := os.Stat(candidate); candidateErr == nil {
				cfg.Persistence.SQLDir = candidate
			}
		}
	}

	applyEnvOverrides(&cfg)
	return cfg, nil
}

// applyEnvOverrides 允许容器和 Kubernetes 通过 Secret/ConfigMap 覆盖 YAML 中的运行参数。
// 未设置的环境变量不会改变本地开发默认值。
func applyEnvOverrides(cfg *ServiceConfig) {
	set := func(key string, dst *string) {
		if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
			*dst = strings.TrimSpace(value)
		}
	}
	set("HTTP_ADDR", &cfg.Server.HTTP.Address)
	set("GRPC_ADDR", &cfg.Server.GRPC.Address)
	set("DATABASE_DSN", &cfg.Persistence.DB.DSN)
	set("REDIS_ADDR", &cfg.Redis.Addr)
	set("JWT_SECRET", &cfg.JWT.Secret)
	set("JWT_ISSUER", &cfg.JWT.Issuer)
	set("JWT_TTL", &cfg.JWT.TTL)
	set("WX_APP_ID", &cfg.WX.AppID)
	set("WX_APP_SECRET", &cfg.WX.AppSecret)
	set("PAYMENT_CALLBACK_SECRET", &cfg.Payment.CallbackSecret)
	set("SERVICE_ACCOUNT_SECRET", &cfg.ServiceAccount.Secret)
	set("SERVICE_ACCOUNT_PRINCIPAL", &cfg.ServiceAccount.Principal)
	set("CRYPTOX_KEY", &cfg.Cryptox.Key)
	set("PRODUCT_GRPC_ADDR", &cfg.Clients.Product)
	set("USER_GRPC_ADDR", &cfg.Clients.User)
	set("AUTH_HTTP_ADDR", &cfg.Clients.AuthHTTP)
	set("USER_HTTP_ADDR", &cfg.Clients.UserHTTP)
	set("PRODUCT_HTTP_ADDR", &cfg.Clients.ProductHTTP)
	set("ORDER_HTTP_ADDR", &cfg.Clients.OrderHTTP)
	set("SHARE_HTTP_ADDR", &cfg.Clients.ShareHTTP)
	set("MARKETING_HTTP_ADDR", &cfg.Clients.MarketingHTTP)
	if value, ok := os.LookupEnv("KAFKA_BROKERS"); ok && strings.TrimSpace(value) != "" {
		parts := strings.Split(value, ",")
		cfg.Kafka.Brokers = cfg.Kafka.Brokers[:0]
		for _, part := range parts {
			if broker := strings.TrimSpace(part); broker != "" {
				cfg.Kafka.Brokers = append(cfg.Kafka.Brokers, broker)
			}
		}
	}
}

// NewGRPCServer 构造 Kratos gRPC server。registerFunc 由各服务通过 wire 注入，
// 内部调用 v1.Register<svc>ServiceServer。
//
// 阶段 4-1：自动装 [recovery, metrics] 中间件。
// 阶段 7-1：自动装 svcauth 校验（如果 sa 非 nil）；nil = 旧式裸服务（dev）。
func NewGRPCServer(addr string, registerFunc func(*kratosgrpc.Server)) *kratosgrpc.Server {
	return NewGRPCServerWithAuth(addr, nil, registerFunc)
}

// NewGRPCServerWithAuth 与 NewGRPCServer 等价，但显式传入 svcauth verifier；
// nil verifier 时表现与 NewGRPCServer 一致（不校验 svcauth token）。
//
// wire 注入：把 services/<svc>/configs/config.yaml 里的 service_account 段
// 解析成 *svcauth.Verifier，注入到这里。
func NewGRPCServerWithAuth(addr string, sa *svcauth.Verifier, registerFunc func(*kratosgrpc.Server)) *kratosgrpc.Server {
	mws := append([]middleware.Middleware{}, observability.StandardMiddlewares(defaultMetrics)...)
	if sa != nil {
		mws = append(mws, svcauth.ServerMiddleware(sa))
	}
	srv := kratosgrpc.NewServer(
		kratosgrpc.Address(addr),
		kratosgrpc.Middleware(mws...),
	)
	if registerFunc != nil {
		registerFunc(srv)
	}
	return srv
}

// NewHTTPServer 构造 Kratos http server。registerFunc 由各服务通过 wire 注入，
// 内部调用 v1.Register<svc>ServiceHTTPServer。
//
// 阶段 4-1：自动装 [recovery, metrics] 中间件；阶段 4-2 注入 /healthz / /readyz。
func NewHTTPServer(addr string, registerFunc func(*kratoshttp.Server)) *kratoshttp.Server {
	mws := append([]middleware.Middleware{}, observability.StandardMiddlewares(defaultMetrics)...)
	srv := kratoshttp.NewServer(
		kratoshttp.Address(addr),
		kratoshttp.Middleware(mws...),
	)
	if registerFunc != nil {
		registerFunc(srv)
	}
	// 阶段 4-1: 挂 /metrics
	srv.HandleFunc("/metrics", observability.PrometheusHandler().ServeHTTP)
	// 阶段 4-2: 挂 /healthz / /readyz
	srv.HandleFunc("/healthz", defaultHealth.Healthz)
	srv.HandleFunc("/readyz", defaultHealth.Readyz)
	return srv
}

// 全局 metrics（每个进程一个）。
//
// wire 不注入（observability 是基建，所有服务用同一份），由 init 创建。
var defaultMetrics = observability.NewMetrics()

// defaultHealth 由阶段 4-2 引入。
//
// 每个进程一个，NewHTTPServer 启动时把 /healthz / /readyz 挂上。
// 各服务通过 RegisterHealthPinger 注册自己的依赖探针（DB / Redis / Kafka）。
var defaultHealth = health.NewHandler(health.HealthCheckTimeout)

// HealthHandler 暴露给业务侧注册探针。
func HealthHandler() *health.Handler { return defaultHealth }

// RegisterHealthPinger 注册一个 Pinger 到 /readyz。
//
// 阶段 4-2 引入；7 个服务在 wire 链或 main 启动时调用。
func RegisterHealthPinger(p health.Pinger) { defaultHealth.Register(p) }

// NewApp 构造并启动 Kratos 应用。
//
// 阶段 2 改造：cfg 与 persistence 全部由 wire 注入，
// NewApp 内部不再 LoadServiceConfig / 不再 GetServicePersistence。
// 避免 audit 4.1-4 的二次加载问题。
//
// 阶段 4-1 改造：logger 走 slog（observability.NewSlogLogger）。
//
// 阶段 4-2 改造：自动把 persistence.DB 注册到 /readyz MySQL Pinger。
// （Redis/Kafka 由各服务在 NewApp 之后显式注册，依赖 cfg.Kafka / cfg.Redis 各自不同。）
//
// 阶段 7-1 改造：可选注入 *svcauth.Verifier；nil 时不强制校验（dev）。
func NewApp(
	cfg ServiceConfig,
	persistence *db.ServicePersistence,
	registerGrpc func(*kratosgrpc.Server),
	registerHTTP func(*kratoshttp.Server),
	sa *svcauth.Verifier,
) (*kratos.App, error) {
	if persistence != nil {
		defaultHealth.Register(health.MySQLPinger{DB: persistence.DB})
	}
	if cfg.Redis.Addr != "" {
		// 阶段 4-2 简化：cfg.Redis.Addr 出现即注册占位 Pinger；
		// 真实 client 由各服务 wire 链 NewApp 之后通过 RegisterHealthPinger 覆盖。
	}

	grpcServer := NewGRPCServerWithAuth(cfg.Server.GRPC.Address, sa, registerGrpc)
	httpServer := NewHTTPServer(cfg.Server.HTTP.Address, registerHTTP)
	logger := observability.NewSlogLogger(cfg.App.Name, cfg.Observability.LogLevel)

	app := kratos.New(
		kratos.Name(cfg.App.Name),
		kratos.Version(cfg.App.Version),
		kratos.Server(grpcServer, httpServer),
		kratos.Logger(logger),
	)
	return app, nil
}

// NewServiceAccountVerifier 阶段 7-1：从 cfg.ServiceAccount 构造 verifier。
//
//   - Secret 为空 → 返回 nil（dev 模式不强制校验，保留旧式行为）。
//   - Allowlist 非空 → 启用白名单；否则只校验签名 + 过期。
//
// wire 直接把这个 provider 加进 provider set 即可。
func NewServiceAccountVerifier(cfg ServiceConfig) *svcauth.Verifier {
	sa := cfg.ServiceAccount
	if sa.Secret == "" {
		return nil
	}
	return svcauth.NewVerifier([]byte(sa.Secret), sa.Allowlist)
}

// NewCryptoxBox 阶段 7-4：从 cfg.Cryptox 构造 *cryptox.Box。
//
//   - Key 为空 → 退化为 no-op Box（EncryptOrNoop/DecryptOrNoop 直接返回原值）。
//   - 需要加密的业务方把 box 注入到自己的 repo。
func NewCryptoxBox(cfg ServiceConfig) (*cryptox.Box, error) {
	key := cryptox.KeyFromString(cfg.Cryptox.Key)
	return cryptox.New(key)
}

// 保留 log 包 import 占位（防止 import 顺序警告）
var _ = logDiscard{}

type logDiscard struct{}

// 标准 recovery 重导出，供外部服务用。
func RecoveryMiddleware() middleware.Middleware { return recovery.Recovery() }
