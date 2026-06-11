# Share Shop

一个基于 **React 前端 + Go (Kratos v2) 后端** 的微服务电商系统：

- **管理后台**（Vite + React + antd，go-admin 视觉风格）
- **微信小程序**（Taro 3 + React，得物风视觉）
- **7 个后端微服务**（auth / user / product / order / share / marketing / gateway）
- **统一 API 网关** + **服务间 HMAC** + **审计** + **幂等** + **字段加密**

适合作为"中小型商城 SaaS 模板"或"DDD + 微服务落地参考"。

## 仓库结构

```
share-shop/
├── README.md                       # 本文件
├── mise.toml                       # 工具链（go 1.26.4, node 22）
├── docs/                           # 详细文档
├── deploy/                         # docker-compose + k8s 资源
├── backend/                        # Go monorepo
│   ├── Makefile                    # proto/openapi/codegen/lint 入口
│   ├── pkg/                        # 跨服务公共库
│   ├── scripts/                    # codegen 脚本
│   ├── third_party/proto/
│   └── services/                   # 7 个微服务
└── frontend/
    ├── admin/                      # 管理后台 (Vite + React + antd)
    ├── miniapp/                    # 微信小程序 (Taro 3 + React)
    └── shared/                     # OpenAPI 生成的 TS 类型
```

## 技术栈

| 层 | 技术 |
| --- | --- |
| 后端语言 | Go 1.26.4 |
| 后端框架 | [Kratos v2](https://github.com/go-kratos/kratos) |
| 微服务通信 | gRPC + Protocol Buffers |
| API 网关 | Kratos HTTP 入口 + 路由转发 |
| ORM | GORM v1 |
| 缓存 | Redis (go-redis) |
| 消息队列 | Kafka (sarama) |
| 鉴权 | JWT (HS256) + 服务账号 HMAC-SHA256 |
| 可观测性 | Prometheus + OpenTelemetry |
| 容器化 | Docker + Docker Compose + Kubernetes |
| 管理后台 | Vite 5 + React 18 + TypeScript + antd 5 + Zustand + axios |
| 小程序 | Taro 3 + React 18 + TypeScript（编译 weapp + h5） |
| 类型生成 | OpenAPI v2 → TypeScript（`make gen-frontend-types`） |
| 工具链 | [mise](https://mise.jdx.dev/) |

## 5 分钟上手

完整步骤见 [docs/setup.md](docs/setup.md)，下面是最小骨架：

```bash
# 1. 装工具链
mise install                    # go 1.26.4 + node 22

# 2. 启动基础设施
cd deploy
docker compose -f docker-compose.yml up -d mysql redis kafka zookeeper
cd ..

# 3. 启动后端 7 服务（每个开一个终端 / 用 tmux）
cd backend
go run ./services/gateway-service/cmd &
go run ./services/auth-service/cmd &
go run ./services/user-service/cmd &
go run ./services/product-service/cmd &
go run ./services/order-service/cmd &
go run ./services/share-service/cmd &
go run ./services/marketing-service/cmd &

# 4. 启动管理后台
cd ../frontend/admin
mise exec -- npm install
mise exec -- npm run dev        # http://localhost:5173

# 5. 启动小程序（H5）
cd ../miniapp
mise exec -- npm install
SHARE_SHOP_API_BASE=http://127.0.0.1:8000 mise exec -- npm run dev:h5
# http://localhost:10086
```

## 文档索引

### 上手

- [docs/setup.md](docs/setup.md) — 工具链 / 基础设施 / 启动 / 调试 / FAQ
- [docs/architecture.md](docs/architecture.md) — 拓扑 / 服务 / 调用 / 数据流 / DDD / 表结构 / 认证流程
- [docs/api-spec.md](docs/api-spec.md) — REST + gRPC 路由清单

### 后端

- [docs/backend.md](docs/backend.md) — 7 服务总览、目录、配置、proto 重生、错误码
- [docs/backend-libraries.md](docs/backend-libraries.md) — `pkg/` 下所有公共库
- [docs/security.md](docs/security.md) — 鉴权 / 幂等 / 审计 / 加密 / 密钥管理

### 前端

- [frontend/admin/README.md](frontend/admin/README.md) — 管理后台
- [frontend/miniapp/README.md](frontend/miniapp/README.md) — 微信小程序
- [frontend/shared/README.md](frontend/shared/README.md) — OpenAPI 生成的 TS 类型

### 部署 / 参与

- [docs/deployment.md](docs/deployment.md) — docker-compose / k8s / 前端 / 可观测 / 密钥
- [docs/contributing.md](docs/contributing.md) — PR 流程 / 改 proto / commit 约定

## 核心能力

### 业务

- **三级分销**：分享 → 推广 token → 下单带 token → 自动按 1/2/3 级（10%/5%/2%）分佣
- **订单状态机**：created → paid → shipped → completed / canceled
- **热门推荐**：marketing-service 维护，订单事件触发权重更新
- **商品 + 库存预占/释放**：product-service 持有锁

### 工程

- **proto 单源**：所有接口定义在 `backend/services/*/api/proto/v1/*.proto`，前端类型从 OpenAPI 自动生成
- **wire 依赖注入**：每个服务用 `google/wire` 组装
- **DDD 分层**：`internal/biz` / `internal/data` / `internal/server` / `internal/service`
- **统一错误码**：`pkg/errs` 构造器 + `make lint-errors` 强制
- **可观测性**：每个服务自带 `/metrics` + `/healthz` + `/readyz`
- **CI 友好**：`make proto` / `make openapi` / `make gen-frontend-types-check` / `make lint-errors` / `make lint-buf`

## 许可证

本仓库是内部项目模板，未指定开源许可证。如需对外开源，请加 `LICENSE` 文件。
