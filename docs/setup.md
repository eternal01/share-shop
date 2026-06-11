# 本地开发搭建

一步步把"代码 → 跑起来"，覆盖依赖安装、基础设施、启动、调试。

## 0. 工具链

用 [mise](https://mise.jdx.dev/) 统一管理 go / node / 未来其它 SDK（不用 asdf / nvm）：

```bash
# 装 mise（macOS）
brew install mise
# 或（Linux）
curl https://mise.run | sh

# 仓库根目录的 mise.toml 已固定：
#   go    = 1.26.4
#   node  = 22
mise install
mise current            # 验证：go 1.26.4 / node 22
```

> 工具链变更：项目内 `package.json` 里的 npm scripts 都通过 `mise exec --` 间接调用 node/npm，避免污染全局 PATH。

### 其它系统工具

| 工具 | 用途 | 装法 |
| --- | --- | --- |
| protoc | proto 编译 | `apt install -y protobuf-compiler`（Linux）/ `brew install protobuf`（macOS） |
| protoc-gen-go | 生成 `*.pb.go` | `go install google.golang.org/protobuf/cmd/protoc-gen-go@latest` |
| protoc-gen-go-grpc | 生成 `*_grpc.pb.go` | `go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest` |
| protoc-gen-go-http | Kratos HTTP handler | `go install github.com/go-kratos/kratos/cmd/protoc-gen-go-http@latest` |
| protoc-gen-openapiv2 | OpenAPI v2 导出（可选） | `go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest` |
| buf | proto lint + breaking（CI） | `brew install bufbuild/buf/buf` 或 `mise use buf@latest` |
| docker / docker compose | 基础设施 | Docker Desktop 或 colima |
| wire | 依赖注入生成 | `go install github.com/google/wire/cmd/wire@latest` |

## 1. 启动基础设施

后端依赖 MySQL / Redis / Kafka。最简单：docker-compose。

```bash
cd deploy
docker compose -f docker-compose.yml up -d mysql redis kafka zookeeper
# 等 10-15s 让 Kafka 集群就绪
docker compose -f docker-compose.yml ps
```

每个服务连接信息（与 `backend/services/*/configs/config.yaml` 一致）：

- MySQL：`127.0.0.1:3306`，user=`share`，password=`share`，db=`share_shop`（root password 留空，docker-compose 里没强求）
- Redis：`127.0.0.1:6379`
- Kafka：`127.0.0.1:9092`

> 如果只跑 gateway + auth + product 这几个不依赖 DB 的服务，dev 模式可以省掉 MySQL；其它服务会有依赖错误。

## 2. 启动后端

每个微服务独立进程。开发期建议用 tmux / iTerm 拆分窗口：

```bash
cd backend
go mod download

# 7 个服务（每个开一个终端 / tab）
go run ./services/gateway-service/cmd &
go run ./services/auth-service/cmd &
go run ./services/user-service/cmd &
go run ./services/product-service/cmd &
go run ./services/order-service/cmd &
go run ./services/share-service/cmd &
go run ./services/marketing-service/cmd &

# 验证
curl -s http://127.0.0.1:8080/healthz   # gateway
curl -s http://127.0.0.1:8000/healthz   # auth-service
```

端口表：

| 服务 | HTTP | gRPC |
| --- | --- | --- |
| gateway-service | 8080 | 9080 |
| auth-service | 8000 | 9000 |
| user-service | 8001 | 9001 |
| product-service | 8002 | 9002 |
| order-service | 8003 | 9003 |
| share-service | 8004 | 9004 |
| marketing-service | 8005 | 9005 |

> 调整端口：改 `backend/services/<svc>/configs/config.yaml` 的 `server.http.addr` / `server.grpc.addr`，并同步 `deploy/k8s/01-configmap.yaml`。

## 3. 启动前端

### 管理后台

```bash
cd frontend/admin
mise exec -- npm install
mise exec -- npm run dev
# 浏览器开 http://localhost:5173
# 默认账号：见 auth-service 的 seed（admin / admin 之类，按你的 seed 调整）
```

`vite.config.ts` 已配置 `/api/*` proxy 到 `http://127.0.0.1:8080`（gateway）。换地址：

```bash
VITE_GATEWAY=http://192.168.1.10:8080 mise exec -- npm run dev
```

### 微信小程序（H5 调试）

```bash
cd frontend/miniapp
mise exec -- npm install
SHARE_SHOP_API_BASE=http://127.0.0.1:8080 mise exec -- npm run dev:h5
# 浏览器开 http://localhost:10086
```

### 微信小程序（真机 / 模拟器）

```bash
cd frontend/miniapp
mise exec -- npm run dev:weapp
# 产物在 dist/，用"微信开发者工具"导入
# project.config.json 里的 miniprogramRoot 默认是 dist/
```

未申请 AppID 时，开发者工具可用"测试号"模式。

## 4. 静态检查

```bash
# 后端
cd backend
gofmt -l .              # 应空
go vet ./...            # 0 issue
go test -count=1 ./...  # 全 ok
make lint-errors        # biz/usecase 层无 raw errors
make lint-buf           # buf lint + breaking（CI 必跑，本地可选）

# 前端
cd ../frontend/admin
mise exec -- npm run lint     # tsc --noEmit
mise exec -- npm run build    # 生产构建

cd ../miniapp
mise exec -- npm run lint
mise exec -- npm run build:h5
```

## 5. 重新生成类型 / proto

改了 `.proto` 文件后必须重生下游产物：

```bash
cd backend
make proto                       # 全部 7 服务 pb/grpc/http
make proto-order                 # 单服务（其它服务：proto-auth / proto-user / proto-product / proto-share / proto-marketing / proto-gateway）
make openapi                     # 导出 OpenAPI v2 到 ../docs/openapi/<svc>-service.json
make gen-frontend-types          # OpenAPI → frontend/shared/{api,client}.generated.ts

# CI 必跑：与已提交产物对比
make gen-frontend-types-check
```

## 6. 数据库迁移

dev 用 `pkg/sqlloader` 启动期自动跑 `migrations/*.sql`。新加表：

```bash
# 1. 写 SQL
cat > backend/services/user-service/migrations/003_add_user_status.sql <<'EOF'
ALTER TABLE user ADD COLUMN status VARCHAR(16) NOT NULL DEFAULT 'active';
EOF

# 2. 重启服务
go run ./services/user-service/cmd
```

prod：建议换成 [golang-migrate](https://github.com/golang-migrate/migrate) / Atlas 等更成熟工具，CI/CD 阶段显式 `migrate up`，不在启动期跑。

## 7. 调试

- **日志级别**：Kratos `conf.logger.level=debug` 打 verbose 日志。
- **追踪**：每个服务默认启用 OpenTelemetry trace，通过 `pkg/observability` 输出到 stdout（jaeger/zipkin 可选）。
- **db 慢查询**：GORM logger 默认开，慢查询阈值 200ms（`pkg/db.New` 可调）。
- **本地 mock**：
  - dev 模式 JWT secret / svcauth secret / cryptox key 全留空 → 透明 no-op。
  - 小程序 H5 调试可点"开发者 mock 登录"按钮直接进首页（[frontend/miniapp/src/services/auth.ts](../frontend/miniapp/src/services/auth.ts) `devMockLogin`）。

## 8. 常见问题

### Q: 启动 `product-service` 报 "dial tcp 127.0.0.1:3306: connect: connection refused"

基础设施没起。`cd deploy && docker compose up -d mysql redis kafka zookeeper`。

### Q: 前端调接口 401

1. 后端有没有启动？`curl http://127.0.0.1:8080/healthz`
2. VITE_GATEWAY / SHARE_SHOP_API_BASE 配的是不是后端实际地址？
3. 浏览器 localStorage 里的 token 是不是旧的？清掉重登。

### Q: `make proto` 报 `protoc: command not found`

装 protoc：`apt install -y protobuf-compiler`（Linux）/ `brew install protobuf`（macOS）。`go install` 的几个 `protoc-gen-*` 在 `$GOPATH/bin`，确保 `$GOPATH/bin` 在 `PATH` 里。

### Q: Taro 编译报 `ProgressPlugin` schema 校验失败

`frontend/miniapp/package.json` 已用 `overrides` 把 webpack 锁到 5.94.0（Taro 3.6.40 自带 webpackbar@5.0.2 与 webpack ≥ 5.95 不兼容）。如果 Taro 升级到 3.7+ 可移除此 pin。

### Q: CI 上 `make lint-buf` 失败

buf breaking 需要 `origin/main` 存在；本地 clone 浅拷贝时可能没有。`git fetch origin main:main` 或在 CI 里 `actions/checkout` 用 `fetch-depth: 0`。
