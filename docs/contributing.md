# 贡献指南

向本仓库提 PR 之前请读完。

## 提 PR 前

1. **fork → branch**：`feature/xxx` 或 `fix/xxx`，不要直接在 main 上改。
2. **小步提交**：每个 commit 一个主题；commit message 用 `类型(范围): 描述`（参考下面的约定）。
3. **CI 全绿**：
   - `gofmt -l .` 为空
   - `go vet ./...` 0 issue
   - `go test -count=1 ./...` 全 ok
   - `make lint-errors` 通过
   - `make lint-buf` 通过（如果改了 `.proto`）
   - `make gen-frontend-types-check` 通过（如果改了 `.proto`）
   - 前端 `npm run lint` + `npm run build` 通过
4. **不要混入**无关改动（顺手格式化、顺手升级依赖等另开 PR）。

## 改后端代码

### 改了 `*.proto` 怎么办

```bash
cd backend
make proto                # 重生 pb/grpc/http
make openapi              # 重导 OpenAPI
make gen-frontend-types   # 重生 frontend/shared/{api,client}.generated.ts
git add services/.../api/proto/v1/*.pb.go \
        services/.../api/proto/v1/*_grpc.pb.go \
        services/.../api/proto/v1/*_http.pb.go \
        ../docs/openapi/ \
        ../frontend/shared/
```

CI 会用 `make gen-frontend-types-check` 对比已提交产物；漏了上述任一项就过不了 CI。

### 改 SQL schema

1. 在 `backend/services/<svc>/migrations/` 加一个 `NNN_xxx.sql`（不要改已跑过的旧文件）。
2. 不要在业务代码里写自动 `AutoMigrate`；统一走 sqlloader 或外部工具。
3. 如果改了共享表（用户、订单等），需在 PR 描述里 @ 相关服务的 owner。

### 加新的 pkg/ 库

1. 目录 `backend/pkg/<name>/`，包名 `<name>`。
2. 写一个 `_test.go` 覆盖主流程。
3. 不要依赖 `services/` 下任何东西；`pkg/` 是底座。
4. 在 [docs/backend-libraries.md](backend-libraries.md) 加一节。

### 加新错误码

在 `pkg/errs/errs.go` 加构造器（如 `errs.OrderTimeout`），并：

- 在 `HTTPStatus()` / `GRPCStatus()` 注册映射。
- 在前端 `frontend/admin/src/services/http.ts` 与 `frontend/miniapp/src/services/http.ts` 不需要改（拦截器只看 RpcStatus.code）。
- 在 [docs/api-spec.md](api-spec.md) 末尾的"错误码表"加一行（如果有）。

## 改前端代码

### 改了 types/api.ts

只允许：手写兜底版新增字段。如果新增字段在 backend 已有，必须走 `make gen-frontend-types` 用生成的 `frontend/shared/api.generated.ts` 替换手写版。详见 [frontend/shared/README.md](../frontend/shared/README.md) 的"为什么不直接 re-export"。

### 加新页面

1. 路由表：`frontend/admin/src/router.tsx` / `frontend/miniapp/src/app.config.ts`。
2. 鉴权：需要登录的页面被父级路由的 `RequireAuth` 守卫包住即可。
3. miniapp 路径：`/pages/<name>/index.{tsx,config.ts}`，config 里 `navigationBarTitleText` 必填。

### 视觉调整

- admin：先看 `frontend/admin/src/styles/goadmin.css` 是否已有同名 class；不要 inline `style={{}}` 散到组件里。
- miniapp：先看 `frontend/miniapp/src/app.scss` 的 utility class（`card` / `row` / `row-between` / `title-h2` 等）。

## Commit Message 约定

```
类型(范围): 描述

详细说明（可选）

Refs: #issue
```

类型：

- `feat` 新功能
- `fix` 修 bug
- `refactor` 重构（无功能变化）
- `perf` 性能优化
- `test` 加测试
- `docs` 文档
- `chore` 杂项（升级依赖、CI 配置）
- `proto` 改 proto

范围（scope）举例：`auth-service` / `pkg/audit` / `admin` / `miniapp` / `docs`。

示例：

```
feat(order-service): add Idempotency-Key to PaymentCallback

把 pkg/idempotency 的 manager 接入 order-service.PaymentCallback，
避免微信支付重试回调导致的重复入账。

Refs: #42
```

## Code Review 关注点

- **边界**：是否所有外部输入（HTTP / gRPC / Kafka）都做了校验？
- **错误**：是否用 `errs.Xxx` 构造器（而不是 `errors.New` / `fmt.Errorf`）？
- **日志**：是否带了 `trace_id` / `user_id` / `order_id` 等关键 context？
- **可观测性**：是否新增了关键指标（`pkg/observability`）？
- **测试**：核心 biz 逻辑是否有单测？集成测试至少要 smoke。
- **配置**：是否引入新的 env / yaml 字段？是否在 dev 默认值可用？

## 提 Issue

- bug 报告：复现步骤 + 期望/实际行为 + 截图/日志（注意脱敏）+ 版本（commit hash）。
- feature 提案：业务背景 + 期望接口 + 替代方案 + 影响面。
- 安全问题：私下找 maintainer，不要公开 issue。
