# Share Shop

一个基于 **React 前端 + Go (Kratos v2) 后端** 的微服务电商系统，包含：

- **管理后台**（Vite + React + antd，go-admin 视觉风格）
- **微信小程序**（Taro 3 + React，得物风视觉）
- **7 个后端微服务**（auth / user / product / order / share / marketing / gateway）
- **统一 API 网关** + **服务间 mTLS/HMAC** + **审计** + **幂等** + **字段加密**

适合作为"中小型商城 SaaS 模板"或"DDD + 微服务落地参考"。

## 仓库结构

```
share-shop/
├── README.md                       # 本文件
├── mise.toml                       # 工具链（go 1.26.4, node 22）
├── docs/                           # 设计、部署、安全、API 规范
│   ├── architecture.md
│   ├── api-spec.md
│   ├── design.md
│   ├── deployment.md
│   ├── security.md
│   ├── backend.md
│   ├── backend-libraries.md
│   ├── setup.md
│   ├── contributing.md
│   ├── audit.md                    # 阶段实施日志
│   └── openapi/                    # 由 `make openapi` 生成
├── deploy/                         # docker-compose + k8s 资源
│   ├── Dockerfile
│   ├── docker-compose.yml
│   ├── k8s/
│   └── README.md
├── backend/                        # Go monorepo
│   ├── Makefile                    # proto/openapi/codegen/lint 入口
│   ├── go.mod
│   ├── pkg/                        # 跨服务公共库（bootstrap/svcauth/audit/...）
│   ├── scripts/                    # codegen 脚本
│   ├── third_party/proto/          # 第三方 proto
│   └── services/                   # 7 个微服务
│       ├── auth-service/
│       ├── user-service/
│       ├── product-service/
│       ├── order-service/
│       ├── share-service/
│       ├── marketing-service/
│       └── gateway-service/
└── frontend/
    ├── admin/                      # 管理后台 (Vite + React + antd)
    ├── miniapp/                    # 微信小程序 (Taro 3 + React)
    └── shared/                     # 从 OpenAPI 生成的 TS 类型（admin/miniapp 共用）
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
| 工具链 | [mise](https://mise.jdx.dev/)（替代 asdf/nvm） |

## 快速开始

最小可启动链路（DB 可选，dev 模式多数服务 DB 不可用会 graceful 退出但可观察启动日志）：

```bash
# 1. 装工具链
mise install                    # go 1.26.4 + node 22

# 2. 启动基础设施（MySQL / Redis / Kafka）
cd deploy
docker compose -f docker-compose.yml up -d mysql redis kafka zookeeper
cd ..

# 3. 启动后端（每个服务一个终端 / 推荐用 tmux）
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
mise exec -- npm run dev        # http://localhost:5173，admin/admin 登录

# 5. 启动小程序（H5 调试）
cd ../miniapp
mise exec -- npm install
SHARE_SHOP_API_BASE=http://127.0.0.1:8000 mise exec -- npm run dev:h5
# http://localhost:10086
```

详细步骤、端口、坑见 [docs/setup.md](docs/setup.md)。

## 文档索引

### 上手

- [docs/setup.md](docs/setup.md) — 本地开发环境搭建（依赖 / 端口 / 常见问题）
- [docs/architecture.md](docs/architecture.md) — 系统架构与服务划分
- [docs/design.md](docs/design.md) — DDD 分层、领域模型、表结构

### 后端

- [docs/backend.md](docs/backend.md) — 7 个服务总览、目录、配置、proto 重生
- [docs/backend-libraries.md](docs/backend-libraries.md) — `pkg/` 下所有公共库（bootstrap、svcauth、audit、idempotency、cryptox 等）
- [docs/security.md](docs/security.md) — 鉴权 / 幂等 / 审计 / 加密 / 密钥管理
- [docs/api-spec.md](docs/api-spec.md) — REST / gRPC 路由清单

### 前端

- [frontend/admin/README.md](frontend/admin/README.md) — 管理后台（go-admin 风）
- [frontend/miniapp/README.md](frontend/miniapp/README.md) — 微信小程序（得物风）
- [frontend/shared/README.md](frontend/shared/README.md) — OpenAPI 自动生成的 TS 类型

### 部署

- [docs/deployment.md](docs/deployment.md) — 部署总览
- [deploy/README.md](deploy/README.md) — docker-compose + k8s 操作步骤
- [deploy/k8s/](deploy/k8s/) — K8s manifest 模板

### 参与

- [docs/contributing.md](docs/contributing.md) — 提 PR / 改 proto / 改 schema 的流程
- [docs/audit.md](docs/audit.md) — 实施日志（每个阶段做了什么、改了哪些文件）

## 核心能力

### 业务

- **三级分销**：分享 → 推广 token → 下单带 token → 自动按 1/2/3 级（10%/5%/2%）分佣
- **订单状态机**：created → paid → shipped → completed / canceled
- **热门推荐**：marketing-service 维护，订单事件触发权重更新
- **商品 + 库存预占/释放**：product-service 持有锁

### 工程

- **proto 单源**：所有接口定义在 `backend/services/*/api/proto/v1/*.proto`，前端类型从 OpenAPI 自动生成
- **wire 依赖注入**：每个服务用 `google/wire` 组装
- **DDD 分层**：`internal/biz`（业务） / `internal/data`（基础设施） / `internal/server`（传输） / `internal/service`（pb 适配）
- **统一错误码**：`pkg/errs` 构造器 + `make lint-errors` 强制
- **可观测性**：每个服务自带 `/metrics` + `/healthz` + `/readyz`
- **CI 友好**：`make proto` / `make openapi` / `make gen-frontend-types-check` / `make lint-errors` / `make lint-buf`

## 阶段路线

| 阶段 | 内容 | 状态 |
| --- | --- | --- |
| 1 | 仓库脚手架 + Go module | ✅ |
| 2 | Proto + 各服务 `biz/data/server` 三层骨架 | ✅ |
| 3 | MySQL 持久化 + GORM 迁移 | ✅ |
| 4 | 7 服务全联通 + 部署资源（docker / k8s） | ✅ |
| 5 | 错误码 / 可观测性 / 缓存 / 事件 / 队列 | ✅ |
| 6 | 前端骨架（admin + miniapp）+ OpenAPI codegen | ✅ |
| 7 | 安全加固（mTLS / 幂等 / 审计 / 字段加密） | ✅ |
| 8 | 前端精修（goadmin / 得物风格）+ 端到端联通 | ✅ |
| 9 | 文档补全（本文档及子文档） | ✅ |

## 许可证

本仓库是内部项目模板，未指定开源许可证。如需对外开源，请加 `LICENSE` 文件。
