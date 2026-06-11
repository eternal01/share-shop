# 后端说明

后端 7 个微服务（Kratos v2）共享 `backend/pkg/` 下的公共库，并按 `internal/{biz,data,server}` 三段式 DDD 目录组织。

## 服务总览

| 服务 | 端口 (HTTP / gRPC) | 主要职责 | 关键 RPC |
| --- | --- | --- | --- |
| [auth-service](../backend/services/auth-service) | 8000 / 9000 | 微信授权、用户名密码登录、JWT 签发与刷新、RBAC | `WxLogin` / `Login` / `RefreshToken` |
| [user-service](../backend/services/user-service) | 8001 / 9001 | 用户档案、三级分销关系、手机号加密 | `CreateUser` / `GetUser` / `UpdateUser` / `ListUsers` / `GetDistribution` |
| [product-service](../backend/services/product-service) | 8002 / 9002 | 商品 / SKU 管理、库存预占 / 释放、审计埋点 | `CreateProduct` / `GetProduct` / `ListProducts` / `UpdateProduct` / `DeleteProduct` |
| [order-service](../backend/services/order-service) | 8003 / 9003 | 订单状态机、下单幂等、支付回调幂等、支付 | `CreateOrder` / `GetOrder` / `ListOrders` / `CancelOrder` / `PaymentCallback` |
| [share-service](../backend/services/share-service) | 8004 / 9004 | 分享 token 生成、解析、分销返佣 | `CreateShare` / `ResolveShare` |
| [marketing-service](../backend/services/marketing-service) | 8005 / 9005 | 热门推荐、营销规则 | `GetHotRecommendations` |
| [gateway-service](../backend/services/gateway-service) | 8080 / 9080 | 统一入口、JWT 解析、RBAC、限流、路由转发、错误统一 | `Route`（HTTP-RPC，调试用） |

端口号来源：`deploy/docker-compose.yml` 与各服务 `configs/config.yaml` 的 `server.http.addr` / `server.grpc.addr`。本地改端口请同步 `deploy/k8s/01-configmap.yaml` 的 env。

## 单服务目录

每个服务遵循 Kratos 约定：

```
services/<name>-service/
├── api/proto/v1/<name>-service.proto    # 接口契约
├── api/proto/v1/<name>-service.pb.go    # 由 `make proto` 生成
├── api/proto/v1/<name>-service_http.pb.go
├── api/proto/v1/<name>-service_grpc.pb.go
├── cmd/                                  # main 入口
│   └── main.go
├── configs/config.yaml                   # 启动配置（DB/Redis/Kafka/下游地址）
└── internal/
    ├── biz/                              # 业务逻辑
    │   ├── entity.go                     # 领域实体
    │   ├── repo_iface.go                 # 仓储接口
    │   └── usecase/<op>.go               # 业务用例
    ├── data/                             # 基础设施
    │   ├── persistence/<repo>.go         # GORM/MySQL 实现
    │   ├── cache/                        # Redis 实现（可选）
    │   └── mq/                           # Kafka producer/consumer
    ├── server/                           # 传输层
    │   ├── grpc/server.go                # gRPC server + Kratos middleware
    │   └── http/server.go                # HTTP server + Kratos middleware
    └── service/                          # service 适配层（pb.Register<Name>Server）
```

## 配置加载

每个服务的 `configs/config.yaml` 由 Kratos `conf` 标准读取。常用配置项：

```yaml
server:
  http: { addr: 0.0.0.0:8001, timeout: 1s }
  grpc: { addr: 0.0.0.0:9001, timeout: 2s }
data:
  mysql: { dsn: "user:pass@tcp(127.0.0.1:3306)/db?parseTime=true&loc=Local" }
  redis: { addr: "127.0.0.1:6379" }
  kafka: { brokers: ["127.0.0.1:9092"] }
clients:                                # 调下游服务的 gRPC client
  order-svc:    { endpoint: "127.0.0.1:9003" }
  product-svc:  { endpoint: "127.0.0.1:9002" }
  share-svc:    { endpoint: "127.0.0.1:9004" }
audit: { writer: "mem" }                # mem=内存；prod 应接 es/kafka
service_account: { secret: "" }         # dev 留空 = 跳过签发/校验
cryptox: { key: "" }                    # dev 留空 = 透明 no-op
```

dev 模式多数 `secret` / `key` 留空，行为是"透明 no-op"（不签发不校验 / 加密前后等价），便于本地启动。

## Proto 重生

```bash
cd backend
make proto                # 全部 7 个服务
make proto-order          # 单服务
make openapi              # 导 OpenAPI v2 到 ../docs/openapi/<svc>-service.json
make openapi-clean        # 清空
make gen-frontend-types   # OpenAPI → frontend/shared/{api,client}.generated.ts
make gen-frontend-types-check  # CI：与已提交产物对比
make lint-errors          # biz/usecase 层不允许 raw errors.New / fmt.Errorf
make lint-buf             # buf lint + breaking（需 buf + origin/main）
```

详细参数见 [backend/Makefile](../backend/Makefile)。

## 错误码

所有 `biz/usecase` 层的错误必须用 `pkg/errs` 的构造器（不允许 `errors.New` / `fmt.Errorf`），由 `make lint-errors` 强制：

```go
import "share-shop/pkg/errs"

// 业务错误
return errs.UserNotFound(errs.WithMeta("user_id", id))

// 内部错误
return errs.Internal(errs.WithCause(err))
```

错误返回到前端时会包成 `RpcStatus { code, reason, message, metadata }` 放在 HTTP 响应体里，前端拦截器统一 toast。

## 可观测性

每个服务在 HTTP/gRPC server 启动时挂载 `pkg/observability.Metrics.Middleware()`，暴露 `/metrics`（Prometheus 抓取）。

健康检查端点由 `pkg/health.Handler` 提供：

- `GET /healthz` → 200（liveness，进程在就行）
- `GET /readyz`  → 200 当 MySQL/Redis/Kafka 都通；否则 503（readiness）

K8s liveness/readiness probe 直接指向这两个端点（见 `deploy/k8s/02-deployment.template.yaml`）。

## 部署

详见 [deployment.md](deployment.md) 与 [deploy/README.md](../deploy/README.md)。

## 安全

详见 [security.md](security.md)。
