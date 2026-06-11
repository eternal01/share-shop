# Share Shop Admin

管理后台，技术栈：**Vite 5 + React 18 + TypeScript + antd 5 + React Router 6 + Zustand + axios**。

视觉风格向 [go-admin](https://github.com/GoAdminGroup/go-admin) 看齐：高密度数据表、紧凑行、左侧 label 必填星号表单、Dashboard 卡片+折线图。

## 目录结构

```
frontend/admin/
├── index.html
├── package.json
├── tsconfig.json
├── tsconfig.node.json
├── vite.config.ts                # dev proxy /api/* -> gateway
└── src/
    ├── main.tsx                  # React 18 createRoot 入口
    ├── App.tsx                   # antd ConfigProvider + 主题 + RouterProvider
    ├── router.tsx                # 路由表 + RequireAuth 守卫
    ├── types/api.ts              # 7 个服务对应的 TS 类型（与 miniapp 同步）
    ├── styles/
    │   └── goadmin.css           # go-admin 视觉：紧凑表(36px) / 圆角 4 / 红色星号 / StatCard 色块
    ├── services/
    │   ├── http.ts               # axios 实例 + 401/错误拦截 + RpcStatus 解包
    │   ├── auth.ts               # login / refresh
    │   ├── user.ts               # users CRUD + distribution
    │   ├── product.ts            # products CRUD + reserve/release
    │   ├── order.ts              # orders CRUD + cancel
    │   ├── share.ts              # shares create + resolve
    │   ├── marketing.ts          # hot recommendations
    │   ├── gateway.ts            # gateway route 调试
    │   └── index.ts              # barrel
    ├── stores/
    │   └── auth.ts               # Zustand 鉴权 store（localStorage 持久化）
    ├── layouts/
    │   └── AdminLayout.tsx       # 三段式：左侧深色菜单 + 顶栏 + 内容
    ├── components/
    │   ├── StatCard.tsx          # Dashboard 统计卡（蓝/绿/橙/红/紫色块）
    │   └── Trend.tsx             # 纯 CSS 柱图（无 @ant-design/plots 依赖）
    └── pages/
        ├── Login.tsx             # 账号密码登录
        ├── Dashboard.tsx         # 4 张统计卡 + 7 天趋势 + 近期订单 + Top 10
        ├── Users.tsx             # 用户列表 / 新建 / 编辑
        ├── Products.tsx          # 商品列表 / 新建 / 编辑
        ├── Orders.tsx            # 订单列表 / 详情
        ├── Shares.tsx            # 分享 token 创建 / 解析
        ├── Marketing.tsx         # 热门推荐
        └── Gateway.tsx           # gateway 路由调试（mock 模式提示）
```

## 本地开发

```bash
# 安装依赖（Node ≥ 22）
mise use node@22      # 或 nvm use 22 / fnm use 22
npm install
npm run dev
# 浏览器打开 http://localhost:5173
```

`vite.config.ts` 已配置 `/api/*` proxy 到 `http://127.0.0.1:8000`（gateway 暴露端口），可通过 `VITE_GATEWAY` 覆盖：

```bash
VITE_GATEWAY=http://192.168.1.10:8000 npm run dev
```

启动前确保后端至少 [gateway-service](https://github.com/) 在 8000 端口监听；其它服务可按需启动。

## 静态检查与构建

```bash
npm run lint     # tsc --noEmit（两个 tsconfig 串行跑）
npm run build    # tsc -b + vite build，产物到 dist/
npm run preview  # 本地预览 dist/
```

构建产物为纯静态资源，可被 nginx / k8s ingress 静态托管。

## 鉴权流

1. 访问任意非 `/login` 路由 → `router.tsx` 的 `RequireAuth` 检查 Zustand 里的 token。
2. 调 `authApi.login` 拿到 `{ token, refreshToken, userId, role }`，写入 store。
3. `http.ts` 的 request 拦截器自动给每个请求加 `Authorization: Bearer <token>`。
4. 后端 401 → 拦截器清 store 并跳 `/login`。
5. 登出时清 store 跳 `/login`（后端 JWT 是无状态的，没有 logout RPC）。

## 主题与样式

通过 antd `ConfigProvider` 的 `theme` token 全局控制：

```ts
{
  token: { colorPrimary: '#1677ff', borderRadius: 4, fontSize: 13 },
  components: {
    Table: { headerBg: '#fafafa', headerSplitColor: 'transparent' },
    Card: { borderRadiusLG: 4 },
    Button: { borderRadius: 4 },
  },
}
```

`goadmin.css` 提供 go-admin 视觉细节：

- `.ant-table-row` 行高 36px（antd 默认 54px → 紧凑）
- 表单必填星号改红色
- StatCard 色块（蓝/绿/橙/红/紫）通过 `Tone` 参数切换
- 整体圆角收紧到 4px

## 路由表

| 路径 | 页面 | 鉴权 |
| --- | --- | --- |
| `/login` | Login | 否 |
| `/` | Dashboard | 是 |
| `/users` | Users | 是 |
| `/products` | Products | 是 |
| `/orders` | Orders | 是 |
| `/shares` | Shares | 是 |
| `/marketing` | Marketing | 是 |
| `/gateway` | Gateway | 是 |

## HTTP 拦截器

`src/services/http.ts` 处理三件事：

1. **请求头** — 默认注入 `Authorization: Bearer <token>`（`auth: false` 选项可跳过）。
2. **401** — 清 store + 跳 `/login`。
3. **业务错误** — Kratos HTTP handler 把错误包成 `RpcStatus { code, message, details }` 放在响应体里，拦截器统一 toast。

## 类型来源

`src/types/api.ts` 当前为 hand-write 兜底版（防止 codegen 没跑过编译失败）。后续可改成 re-export `frontend/shared/api.generated.ts`（见 [frontend/shared/README.md](../shared/README.md)）。

## 后续

- 把 `types/api.ts` 改成单一来源 re-export `shared/api.generated.ts`。
- 给 401 响应加自动 refresh 流程。
- 接入 e2e 测试（cypress / playwright）。
