# 项目审计报告

> 本报告对 `share-shop` 当前仓库状态做了一次"冷启动"式通读，结合 `docs/` 中的设计文档与 `backend/`、`frontend/` 的实际代码，给出**功能点、架构、当前实现差距、优化方向**。
>
> 重要结论：仓库处于**工程脚手架 / 模板阶段**——Proto、目录、Wire 接线、配置结构都已铺好，但几乎所有业务方法都是 `return nil, nil` / `fmt.Sprintf("...")` 的桩函数；前端也是空壳。下面所有"待实现"指的是这个事实。

---

## 1. 项目定位与业务目标

按照 `docs/design.md`、`docs/architecture.md` 的描述，本项目目标是一个**「分享 + 三级分销 + 微信小程序商城」** 系统：

- 用户通过微信小程序登录，浏览商品（自营 + 商户），下单支付。
- 用户可通过分享链接/二维码让"下级"完成购买；按 `commission_config` 比例向"上 N 级"分佣，落 `commission_log`，并写入 `user_wallet`。
- 管理后台管理商品、订单、用户、分销配置。
- 营销服务基于订单事件更新"热门推荐"权重。
- 全部流量经过 `gateway-service`，由它做 JWT 校验、RBAC、限流、路由。

### 1.1 业务功能点（按文档列出，实际未实现）

| 模块 | 功能 | 文档来源 | 实现状态 |
| --- | --- | --- | --- |
| 认证 | 微信授权登录 `wx.login → code → openid/session_key` | api-spec §auth-service | ❌ `WXClient.Code2Session` 返回 `""` |
| 认证 | 管理端账号密码登录、RBAC、JWT 签发与刷新 | api-spec §auth-service | ❌ token 是 `auth-<id>-<nano>`，无 JWT、无刷新 |
| 用户 | 增删改查、分页/搜索 | api-spec §user-service | ❌ 仅定义 `UserUseCase`，仓储全部 stub |
| 用户 | 三级分销关系 `user_distribution`（parent_id、level、path） | design.md §用户模块 | ❌ |
| 用户 | 用户钱包（积分/余额/币种）`user_wallet` | design.md §用户模块 | ❌ |
| 商品 | 商品 CRUD（含 merchant、sku、stock、image、description） | api-spec §product-service | ❌ |
| 订单 | 下单、查询、取消，状态机；订单事件发布 | api-spec §order-service、design.md §订单 | ❌ `OrderDomainService.CanCancel` 之外无逻辑 |
| 营销 | 热门推荐（`GetHotRecommendations`） | api-spec §marketing-service | ❌ |
| 分享 | 创建分享短链/二维码、解析 share_token | api-spec §share-service | ❌ token 是 `share-<id>-<nano>` |
| 返佣 | 监听订单事件 → 按 `commission_config` 算分佣 → 写 `commission_log` / `user_wallet` | design.md §分享与返佣 | ❌ `AuthConsumer.Start` 直接 `return nil` |
| 网关 | JWT 解析、RBAC、限流、路由转发、统一错误 | architecture.md §gateway-service | ❌ 当前 gateway gRPC 只暴露 `Ping` |
| 前端-小程序 | 登录、商品列表、商品详情、购物车、订单、分享、佣金钱包 | architecture.md §前端拆分 | ❌ 只有 `<div>Share Shop Miniapp</div>` |
| 前端-管理 | 商品/订单/用户/分销配置 CRUD、Dashboard | architecture.md §前端拆分 | ❌ 只有 `<h1>Admin Home</h1>` |

### 1.2 跨域非功能需求

- 链路追踪（Jaeger/Zipkin）、指标（Prometheus）、日志聚合（ELK/Loki）：**无任何埋点**。
- mTLS / 服务账号：**未实现**。
- 限流 / 熔断：**未实现**。
- 数据库迁移、Schema 初始化：**没有任何 DDL/迁移脚本**（只看到 SQL 查询文件）。

---

## 2. 项目架构

### 2.1 顶层结构

```
share-shop/
├── docs/                            # 设计 / 接口 / 部署文档（已具备）
├── backend/                         # Go 1.23 + Kratos v2.9.2 + GORM
│   ├── go.mod                       # 单一 module: share-shop
│   ├── pkg/                         # 跨服务公共库
│   │   ├── bootstrap/               # 启动器：GRPC/HTTP server, NewApp
│   │   ├── db/                      # gorm 工厂 + ServiceConfig + 单例
│   │   ├── idgen/                   # snowflake ID 生成器
│   │   └── sqlloader/               # 通过 `-- name: xxx` 标记从 *.sql 加载命名 SQL
│   └── services/                    # 7 个微服务
│       ├── gateway-service/
│       ├── auth-service/
│       ├── user-service/
│       ├── product-service/
│       ├── order-service/
│       ├── marketing-service/
│       └── share-service/
└── frontend/
    ├── admin/   (React + antd)      # 管理后台
    └── miniapp/ (React)             # 微信小程序端
```

### 2.2 单个微服务的目录布局

每个服务都遵循 Kratos 风格 + DDD-lite：

```
services/<svc>/
├── api/proto/v1/
│   ├── <svc>-service.proto         # 业务 RPC 与 message
│   └── <svc>_service.pb.go         # protoc 已生成的代码（注意：现在所有 .pb.go 里都只有 PingRequest/PingReply）
├── cmd/
│   ├── main.go                     # signal context + Run
│   ├── app.go                      # initApp -> initializeApp
│   ├── wire.go                     # //go:build wireinject，定义 wire.Build
│   └── wire_gen.go                 # 当前是手写的等价生成结果
├── configs/
│   ├── bootstrap.yaml              # 服务基础信息（实际未使用）
│   ├── config.yaml                 # 实际加载的（app/server/persistence + 闲置的 redis）
│   └── sql/queries.sql             # 通过 sqlloader 加载的命名 SQL
└── internal/
    ├── application/usecase/        # 当前只有 ping.go
    ├── biz/                        # DDD 业务层
    │   ├── dto/                    # 空文件：`dto placeholder for $svc`
    │   ├── entity/                 # 纯结构体（如 user.go、order.go）
    │   ├── repository/             # 仓储接口（未注入实现）
    │   ├── service/                # 领域服务（桩）
    │   └── usecase/                # 业务用例（部分服务有实现，但下游 stub）
    ├── data/                       # 数据访问适配层
    │   ├── cache/                  # 类型 interface{}，无真实实现
    │   ├── external/               # WXClient 等
    │   ├── mq/                     # 消费器桩
    │   ├── persistence/            # 仓储实现（方法体都是 return nil）
    │   └── sql/                    # （空目录）
    ├── domain/repository/          # 与 biz/repository 重复定义接口
    ├── infrastructure/persistence/ # PingRepository（仅 ping）
    ├── server/
    │   ├── server.go               # 与 pkg/bootstrap/bootstrap.go 重复实现
    │   ├── grpc/server.go          # 当前只实现 Ping（与 proto 对不上）
    │   ├── http/handler.go         # /health + /ping 两个路由
    │   └── middleware/middleware.go
```

### 2.3 关键依赖

`backend/go.mod` 直接依赖：
- `github.com/go-kratos/kratos/v2 v2.9.2`
- `github.com/google/wire v0.5.0`
- `gorm.io/driver/mysql v1.5.0`
- `gorm.io/gorm v1.25.1`

**缺失的依赖（按设计文档需要）**：
- Redis 客户端（`go-redis`）：`config.yaml` 里写了 redis 配置但代码未引用。
- MQ 客户端（RabbitMQ / Kafka）：所有 `data/mq` 桩。
- JWT 库（`github.com/golang-jwt/jwt/v5`）。
- 微信 SDK / HTTP 客户端。
- 链路追踪（`kratos/contrib/observability/otel`、`otel` SDK）。
- 配置中心 / 远程配置：没有 nacos / consul client。

### 2.4 启动链路（按 `wire_gen.go` 还原）

```
main.go
  └─ initApp()
       └─ initializeApp()                          [cmd/wire_gen.go]
            ├─ bootstrap.LoadServiceConfig("configs/config.yaml")
            ├─ persistence.InitFromConfig(cfg.Persistence)
            │     └─ db.GetServicePersistence(cfg)  ← sync.Once 全进程单例
            │           ├─ db.NewDB(cfg.DB)         ← gorm mysql
            │           └─ sqlloader.LoadSQLDir(cfg.SQLDir)
            ├─ persistence.NewPingRepository(nil, queries)
            ├─ usecase.NewPingUsecase(repo)
            ├─ grpcsvc.New<svc>ServiceServer(pingUsecase)
            ├─ grpcsvc.NewRegister(grpcServer)
            ├─ httpx.NewHTTPHandler(pingUsecase)
            ├─ httpx.NewRegisterRoutes(handler, middleware)
            └─ bootstrap.NewApp("configs/config.yaml", registerGrpc, registerHTTP)
                  ├─ bootstrap.LoadServiceConfig(...)   ← 第二次加载
                  ├─ db.GetServicePersistence(...)       ← 第二次拿（命中单例）
                  ├─ NewGRPCServer / NewHTTPServer
                  └─ kratos.New(...).Run()
```

---

## 3. 当前实现 vs 文档的差距（重点）

| 维度 | 设计要求 | 当前实现 | 问题 |
| --- | --- | --- | --- |
| 业务 RPC | `auth-service.proto` 定义 `WxLogin/Login/RefreshToken` | `auth_service.pb.go` 只生成 `PingRequest/PingReply` | 编译期不一致；即使补 `WxLogin` 实现也找不到 message |
| 业务实现 | 通过仓储真实读写 MySQL | 所有 `Repo.*` 方法 `return nil, nil` | 进程能起，但不提供任何业务能力 |
| Token | JWT（带角色、刷新） | 字符串拼接 `auth-<id>-<nano>` | 无签名、无解析、无过期检查 |
| 密码 | bcrypt 之类 | `Login` 完全不校验密码 | 安全漏洞级别 |
| 微信 | 调用 `https://api.weixin.qq.com/sns/jscode2session` | `Code2Session` 返回 `""` | wx-login 永远登录失败 |
| 网关 | JWT 解析、路由、限流、RBAC | `GatewayServiceServer` 只有 `Ping` | gateway 实际是"7 个 ping 服务" |
| 事件 | 订单事件 → 返佣 / 推荐 | `AuthConsumer.Start` / `*Consumer` 全为空 | 整个事件驱动链路是空头 |
| 缓存 | Redis 存 token / 热门推荐 | `AuthCache` 用 `interface{}` 持有，方法 `return ""` | 无连接、无真实缓存 |
| 仓储实现 | gorm 真实写 | 仓储 `db interface{}` + 返回 `nil` | 实际不调用数据库 |
| DTO | DTO 数据传输对象 | `dto.go` 内容是 `// dto placeholder for $svc` | 模板残留 |
| Domain 仓储 | `internal/domain/repository` 与 `internal/biz/repository` 重复 | 重复定义 | 目录结构冗余 |
| HTTP | Kratos `http.Server` + 编码器 + 错误器 | `srv.HandlePrefix("/", stdhttp.NewServeMux())` | 绕过了 Kratos 的中间件链和编解码 |
| Wire | 用 `wire` 生成接线 | `wire_gen.go` 是手写 | `go generate` 跑不起来；proto 改了就脱节 |
| 配置 | `bootstrap.yaml` 基础 + `config.yaml` 业务 | 实际只读 `config.yaml`；`bootstrap.yaml` 死代码 | 配置分层失效 |
| 部署 | Dockerfile / docker-compose / k8s manifests | 完全没有 | 文档写"k8s/docker-compose"，无产物 |
| 前端 | React + antd 管理后台 + 小程序 | `package.json` 的 `start`/`build` 是 `echo` | 没有 vite / webpack / Taro / 实际页面 |

---

## 4. 优化空间（按优先级）

> 排序原则：**先修结构性 / 会让后续工作反复返工的**，再做"修边角"。
> ⚠️ 标注 = 修改前最好先讨论或拆 PR。

### 4.1 P0：架构与一致性

1. **Proto 与生成代码严重错位**。`*.pb.go` 缺少业务 message，因此即使补 handler 也无法注册。  
   - 行动：所有 `*.proto` 重新跑 `protoc`（建议引入 `buf`），生成 `*.pb.go` + `*_grpc.pb.go` + `http` 注解，替换当前"只有 Ping"的生成文件。
2. **仓储 / 用例 / handler 全部 stub**。`internal/data/persistence/*Repo` 需要用 gorm + 命名 SQL 真正落地；`biz/usecase` 需要拿到仓储实现；`server/grpc/server` 需要把 `Ping` 替换为 proto 中声明的全部 RPC。
3. **DB 单例是 bug**：`db.GetServicePersistence` 使用 `sync.Once`，意味着 7 个不同服务的进程只能跑第一个加载的 config。  
   - 行动：去掉 `Once`，改为 `NewServicePersistence` 由 wire 注入；或者把单例下沉到"每个进程一份"，但要明确语义。⚠️
4. **bootstrap 配置加载两次**。`wire_gen.go` 和 `bootstrap.NewApp` 都 `LoadServiceConfig`，且都传了同一个 yaml 路径。  
   - 行动：让 `bootstrap.NewApp` 接受已经解析好的 `ServiceConfig`，避免重复 IO。
5. **两套 server 构造**：`pkg/bootstrap/bootstrap.go` 和 `internal/server/server.go` 实现重复。  
   - 行动：以 `pkg/bootstrap` 为准，删除 `internal/server/server.go`（或反过来，但只留一套）。
6. **HTTP 不走 Kratos**。`kratoshttp.NewServer` 后接 `stdhttp.NewServeMux()`，让所有 Kratos 中间件（tracing、logging、recovery、metadata）失效。  
   - 行动：改用 `kratoshttp.NewServer(...).Handle(...)` 走 proto 注解路由，或至少 `srv.HandlePrefix("/", mux)` 时挂上 Kratos 中间件。
7. **目录重复**：`internal/biz/repository` 与 `internal/domain/repository` 同时存在接口定义。  
   - 行动：选其一（建议保留 `biz/repository`，与 Kratos 主流风格一致），删掉另一份；同步清掉 `internal/data/sql` 空目录、`internal/data/cache` 占位等。
8. **DTO 模板残留**：`dto.go` 内容是 `// dto placeholder for $svc`。  
   - 行动：要么补真实 DTO，要么删除该包（DTO 通常用 proto message 即可）。

### 4.2 P0：网关与鉴权

9. **gateway 实际没路由**。当前 gateway gRPC 仍是 `Ping`，需要实现：
   - JWT 解析（含 `kid` 切换、过期校验、撤销/黑名单）
   - 路由表（基于 `gateway_routes` 表，proto 里已有 `Route`/`RouteRequest`），实际调用下游 gRPC 或 HTTP
   - 限流（`kratos ratelimit` / `aegis`）
   - 统一错误格式
   - 透传 trace id
10. **gateway HTTP 入口** 缺失：所有前端文档说"统一通过 gateway 暴露 REST"，但当前 gateway 只有 `Ping`，需要从 proto 注解生成 HTTP handler（或前置 BFF 层）。
11. **JWT 工具**：抽到 `pkg/auth`，提供 `Sign/Verify/Parse`，auth-service 签发，其它服务/gateway 解析；`role` / `perm` 写入 claims。

### 4.3 P0：业务实现缺口

12. **auth-service**：
    - 真实 `wx-login` 调 `jscode2session`
    - 管理员密码登录（bcrypt）
    - `RefreshToken` 真正发新 token
    - `SaveToken` 写到 `auth_tokens` 表（或 Redis 优先）
13. **user-service**：
    - 用户 CRUD 用 gorm 落地
    - 三级分销：在 `CreateUser` 时按 `parent_id` 维护 `user_distribution` 树（path 字段是闭包表典型做法）
    - 钱包增减流水（`user_wallet` 增删要走事务）
14. **product-service**：商品 / 商户 CRUD + 库存预占（创建订单时锁库存）
15. **order-service**：
    - 状态机：`created → paid → shipped → completed / cancelled / refunded`
    - 订单创建 → 校验库存、扣减、生成 `order_item`
    - 订单事件发布（建议用本地 outbox 模式 + 定时投递，不要直接在事务里发 MQ）
16. **share-service**：分享短链 + 二维码 + `share_token` 过期 + 解析时被 order-service 引用
17. **marketing-service**：订阅订单事件 + 维护 `recommendation.score` + Redis 缓存热点
18. **事件链路**：
    - 统一事件 schema（建议 `pkg/events` 放通用 `OrderPaid/OrderCompleted`）
    - share-service / marketing-service 实现消费者
    - 需要补一个 `pkg/mq`（rabbitmq / kafka 二选一，建议先 kafka），并定义 `Topic/Producer/Consumer` 接口

### 4.4 P1：可观测性 / 运维

19. **结构化日志**：用 `kratos log` + `log/slog`（Go 1.21+）替换 `log.Printf`。
20. **链路追踪**：`kratos tracing otel` + 启动时注册 `otel.SetTracerProvider`，所有 gRPC/HTTP 出口带 trace。
21. **指标**：`kratos metrics` + Prometheus `/metrics`。
22. **健康检查**：当前 `/health` 永远返回 `ok`。改为 `Readiness`/`Liveness`/`Startuper`（k8s 习惯），并加 DB / Redis / MQ 探活。
23. **配置中心**：
    - 拆 `bootstrap.yaml` / `config.yaml` 语义：`bootstrap` = 服务自身元信息，`config` = 业务 + 基础设施
    - 支持环境变量覆盖（`${DB_DSN}` 之类）
    - 远程配置可选：nacos / apollo（先不做，作为后续）
24. **DDL 与迁移**：补 `migrations/` 目录（`golang-migrate` / `atlas` 二选一），提供建表 SQL。
25. **部署产物**：补 `deploy/docker-compose.yml`（含 mysql/redis/kafka/prometheus/loki 等）和 `deploy/k8s/` 基础 manifest；CI（GitHub Actions）跑 `go test / go build / buf lint`。

### 4.5 P1：代码质量与工程化

26. **测试**：
    - `*_test.go` 一个都没有。先为 `pkg/idgen`、`pkg/sqlloader` 写单测
    - 关键 usecase（`auth.WXLogin` / `order.CreateOrder`）写集成测试，使用 `dockertest` 起容器化依赖
27. **错误码**：引入 `kratos/errors` 体系（`errors.NotFound`、`errors.BadRequest` …），替换裸 `errors.New`。
28. **命名/缩进**：`bootstrap.go` 用 4 空格，其它用 2 空格；`dto placeholder for $svc` 等模板注释需清理。
29. **Wire 化**：让 `wire_gen.go` 真正由 `wire` 生成（`go generate ./...`），而不是手写等价物。
30. **gorm 模型**：当前实体是手写 struct，应与数据库表一一对应（标签、索引、软删除）。建议把 entity 拆成 `po`（持久化对象）+ `dto`（对外 DTO）+ `vo`（值对象）。
31. **雪花 ID**：`pkg/idgen` 的 epoch/节点 ID 是常量，所有进程生成出来的 ID 会冲突；需要从环境变量或配置注入 nodeID，并提供 workerID 分配器（基于 Redis/zk）。
32. **限流 / 熔断**：aegis 已经间接拉入，直接用 `kratos/middleware/ratelimit` 即可。
33. **API 文档**：OpenAPI/Swagger 输出（Kratos protoc 自带）补到 `docs/api-spec.md`。

### 4.6 P2：前端

34. **构建系统**：`miniapp` / `admin` 的 `package.json` 没有任何 bundler/脚手架。  
    - `admin` 选 **Vite + React + antd + React Router + Zustand/Redux + axios/swr**  
    - `miniapp` 选 **Taro**（React 语法，一码多端）或原生 WXML（按团队偏好）
35. **目录与约定**：`pages/`, `services/api.ts`, `store/`, `components/`, `hooks/`, `routes/`
36. **登录态**：localStorage 存 token + 401 拦截 → 跳登录
37. **API 客户端**：统一 baseURL、拦截器、错误提示；TS 类型从后端 OpenAPI 生成
38. **UI 组件库**：`antd` 已有，确认按需引入（`@ant-design/v5-patch-for-react-19` / `babel-plugin-import` 或 `vite-plugin-style-import`）
39. **i18n / 错误码映射**：建议把后端 `errors.Reason` 字段映射成用户可读文案
40. **管理后台**权限：基于 RBAC 角色隐藏菜单 / 路由

### 4.7 P2：安全 / 合规

41. **mTLS / 服务账号**：服务间 gRPC 通信开启 mTLS 或在 metadata 携带内部 token
42. **敏感字段**：`user.mobile` 落库要 AES 加密或至少脱敏存储
43. **审计日志**：管理后台的写操作（商品上下架、佣金调整）落审计表
44. **幂等**：创建订单、提现类操作需要 `Idempotency-Key` 头
45. **风控**：登录/支付加入图形 / 行为验证码

---

## 5. 优化计划（不写代码，先排期）

> 编号与第 4 节对应。每个 PR / 阶段尽量独立可合、可回滚。
> "★" 表示需要先讨论方案；其它为明确可执行。

### 阶段 0：基线（不破坏现状）
- [x] 跑通 `go vet ./...`、`go build ./...`，记录当前编译/测试结果作基线
- [x] 写一份"待办 TODO"清单到 `docs/audit.md`（即本文件）
- [x] 添加 GitHub Actions：`go test` / `go build`（CI 平台：GitHub Actions；buf lint 留到阶段 1）

#### 阶段 0 基线实测（实测于 2026-06-10）

> 工具链：`go version go1.26.4 linux/amd64`（由 `mise` 管理，见仓库根 `mise.toml`），shell = zsh。
> 工作目录：`/workspace/Golang/src/share-shop`，当前**非 git 仓库**、无任何 CI 配置文件。

| 检查项 | 命令 | 结果 |
| --- | --- | --- |
| 静态检查 | `go vet ./...` | ✅ exit 0，无告警 |
| 编译 | `go build ./...` | ✅ exit 0，4 个 pkg + 7 个服务共 130 个包全部编译通过 |
| 测试 | `go test -count=1 ./...` | ✅ exit 0，**130 个包全部无 `_test.go`**（基线 0 测试用例） |
| 依赖整理 | `go mod tidy` | ✅ exit 0 |
| 依赖完整性 | `go mod verify` | ✅ `all modules verified` |
| 代码风格 | `gofmt -l .` | ⚠️ **119 个文件未格式化**（混用 2 / 4 空格；阶段 0 末尾已统一执行 `gofmt -w` 修复） |
| Git | `git status` | ❌ 当前目录非 git 仓库（阶段 0 末尾 `git init`） |
| 既有 CI | `.github/`、`.gitlab-ci.yml`、`.circleci/`、`Jenkinsfile` | ❌ 均不存在（干净起点） |

> 阶段 0 收尾动作：`gofmt -w`（仅格式） / 新增 `.github/workflows/ci.yml`（`go vet` + `go build` + `go test`，不引入 buf） / `git init`。阶段 0 完成后基线应仍为：vet=0、build=0、test=0、`gofmt -l .` 输出为空。

### 阶段 1：让 proto 与代码对齐
- [ ] 引入 `buf`（buf.gen.yaml / buf.yaml），一次性重新生成所有 `*.pb.go` + `*_grpc.pb.go` + http 注解
- [ ] 把 `wire_gen.go` 改成 wire 真生成（`wire ./...`），删除手写版本
- [ ] 在每个 `internal/server/grpc/server.go` 里按 proto 实现所有 RPC 方法（先空实现 + TODO 注释，便于阶段 2 填充）
- [ ] `internal/server/http/handler.go` 走 Kratos 路由或基于 proto http 注解生成的 handler

### 阶段 2：基础库
- [ ] `pkg/auth`：JWT 签发与解析
- [ ] `pkg/mq`：Producer / Consumer 接口 + kafka 实现（★ 是否先 rabbitmq，看运维偏好）
- [ ] `pkg/redis`：连接工厂 + 常用工具
- [ ] `pkg/idgen`：nodeID 注入、workerID 分配器
- [ ] `pkg/errs`：基于 `kratos/errors` 的统一错误码

### 阶段 3：业务服务落地（按依赖顺序）
1. [ ] **auth-service**：wx-login + 管理员登录 + refresh；token 写 Redis + 持久化
2. [ ] **user-service**：CRUD + 三级分销（parent_id/path）+ 钱包
3. [ ] **product-service**：CRUD + 库存
4. [ ] **order-service**：状态机 + 库存预占 + outbox 发事件
5. [ ] **share-service**：分享创建 / 解析 / 订阅订单事件
6. [ ] **marketing-service**：订阅订单事件 + 维护热门
7. [ ] **gateway-service**：JWT 校验 + 路由表 + 限流 + 统一错误

### 阶段 4：可观测性与部署
- [ ] 日志（slog / kratos log）
- [ ] tracing（otel）
- [ ] metrics（prometheus）
- [ ] 健康检查细化
- [ ] `migrations/` + Makefile
- [ ] `deploy/docker-compose.yml`（含 mysql/redis/kafka/prom/loki/jaeger）
- [ ] k8s manifest（基础 Deployment + Service + Ingress + ConfigMap）

### 阶段 5：质量与测试
- [ ] `pkg/*` 单测
- [ ] usecase 集成测试
- [ ] 错误码统一
- [ ] proto buf lint + breaking 检查
- [ ] OpenAPI 文档输出

### 阶段 6：前端
- [ ] `admin`：Vite + React + antd + 路由 + 状态 + 鉴权 + 各管理页
- [ ] `miniapp`：Taro（或原生 WXML）+ 登录 + 商品 + 订单 + 分享 + 钱包
- [ ] API 客户端与 TS 类型生成

### 阶段 7：安全 / 收尾
- [ ] mTLS / 服务账号
- [ ] 敏感字段加密
- [ ] 幂等键
- [ ] 审计日志

---

## 6. 风险与决策点（需要先确认）

| 决策点 | 候选 | 推荐 | 影响 |
| --- | --- | --- | --- |
| Wire 真生成 vs 手写 | A. 真生成 / B. 保持手写 | A | 影响 `go generate` 流程和团队习惯 |
| DB 单例 | A. 删除 `Once` / B. 保留并明确语义 | A | 影响 7 个服务能否同时跑在单测里 |
| MQ 选型 | A. Kafka / B. RabbitMQ | A（与"事件驱动"叙事更契合） | 影响 `pkg/mq` 实现 |
| ID 分配 | A. Snowflake + Redis 分配 workerID / B. 直接用 DB 自增 | A | 影响 `pkg/idgen` |
| 配置中心 | A. 文件 + env 覆盖 / B. nacos | A 先上 | 影响 `pkg/config` |
| 小程序框架 | A. Taro / B. 原生 WXML | A（与 React 统一） | 影响前端工程 |
| 后端是否使用 buf | A. 引入 buf / B. 用 protoc 脚本 | A | 影响 CI 与生成产物一致性 |

---

## 7. 总结

- 当前仓库**只是工程脚手架**：proto、目录、wire 接线、配置结构齐全，但**业务方法、网关路由、事件链路、缓存、JWT、DDL、CI/CD、前端**几乎全是空壳。
- 第一优先级是**对齐 proto 与生成代码、修复 DB 单例 bug、抽出公共基础库（auth / mq / redis / errs）**，否则后续每加一个服务都要重新改一遍。
- 第二优先级是**按依赖顺序实现 7 个服务的核心用例**，先 auth → user → product → order → share/marketing → gateway。
- 第三优先级是**可观测性、迁移、部署产物、测试**，让系统具备生产落地能力。
- 前端是另一条独立线，建议单独排期。

> 详见 `docs/design.md` / `docs/api-spec.md` / `docs/deployment.md` 的原始定义；本文件不替代它们，只补充"实际代码与设计的差距"与"实施顺序"。
