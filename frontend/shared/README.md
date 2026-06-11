# frontend/shared (阶段 6-3)

由 [backend/scripts/openapi-ts-codegen.py](../../backend/scripts/openapi-ts-codegen.py) 自动生成的 TypeScript 资源。**不要手改**。

## 内容

- `api.generated.ts` — 7 个服务（auth / user / product / order / share / marketing / gateway）的所有 TypeScript interface
- `client.generated.ts` — 每个 operationId 一个 typed fetch 模板，运行时由前端项目自己选实现（axios / Taro.request / fetch）

## 生成方式

```bash
# 在 backend/ 目录下：
make gen-frontend-types

# 校验（CI 用）：
make gen-frontend-types-check
```

输入：`docs/openapi/<svc>-service.json`（由 `make openapi` 从 proto 生成）。
输出：本目录下两个文件。

## 字段命名约定

- 字段名沿用 OpenAPI 的 **camelCase**（如 `v1UserReply.parentId`），与 axios / Taro.request 默认序列化结果一致。
- proto int64 字段全部映射为 `string`，避免 JS 精度丢失（`Number('9007199254740993')` 会丢精度）。
- 空 schema（如 `OrderServiceCancelOrderBody`）映射为 `Record<string, never>`。

## admin / miniapp 怎么用

### 共享类型

两个项目都从相对路径引：

```ts
// frontend/admin/src/types/api.ts（已 hand-write 兜底版）
// 后续可改成 re-export 本目录：
export * from '../../../shared/api.generated';
```

阶段 6-3 的 hand-write 版（`frontend/admin/src/types/api.ts` 和 `frontend/miniapp/src/types/api.ts`）保留作为兜底，避免在 codegen 没跑过的情况下编译失败；后续阶段可以把它们直接 re-export `shared/api.generated.ts`。

### 客户端

`client.generated.ts` 里只声明 `__fetcher`，运行时由前端项目实现：

**admin (Vite + axios)**:
```ts
// frontend/admin/src/services/runtime.ts
import axios from 'axios';
declare global {
  type FetcherOpts = { method: string; path: string; query?: Record<string, unknown>; body?: unknown };
  // 适配 client.generated.ts 里的 __fetcher
}
const http = axios.create({ baseURL: '/', timeout: 15_000 });
(window as unknown as { __fetcher: <T>(o: FetcherOpts) => Promise<T> }).__fetcher =
  async <T>({ method, path, query, body }: FetcherOpts) => {
    const r = await http.request<T>({ method, url: path, params: query, data: body });
    return r.data;
  };
```

**miniapp (Taro)**:
```ts
// frontend/miniapp/src/services/runtime.ts
import Taro from '@tarojs/taro';
declare const __fetcher: <T>(opts: { method: string; path: string; query?: Record<string, unknown>; body?: unknown }) => Promise<T>;
(global as unknown as { __fetcher: typeof __fetcher }).__fetcher =
  async <T>({ method, path, query, body }: Parameters<typeof __fetcher<T>>[0]) => {
    // Taro.request 实现
  };
```

## 为什么不直接 re-export

两个项目 `tsconfig.json` 的 `paths.@/*` 都指向各自的 `src/`，跨项目 re-export 在
Vite / Taro 里走 symlink 或 monorepo 都能跑，但需要额外的构建配置。
现阶段保留"两份手写兜底 + 共享 codegen"双轨制，迁移成本最低。

## 后续

- 阶段 7：把 admin / miniapp 改成从 `shared/api.generated.ts` 单一来源，删 hand-write 兜底。
- 加 axios / Taro 适配的 fetcher 工具类，避免每个项目自己再写一遍。
