# Share Shop Miniapp

微信小程序（编译目标 weapp + h5），技术栈：**Taro 3 + React 18 + TypeScript**。

视觉风格向 [得物小程序](https://m.dewu.com) 看齐：行式商品卡（左图右文）、大留白、橙红色价格、Hero 渐变。

## 目录结构

```
frontend/miniapp/
├── project.config.json           # 微信开发者工具配置（AppID / 编译设置）
├── babel.config.js               # Taro babel preset
├── tsconfig.json                 # paths.@/* -> src/*; types=[taro, react, node]
├── config/
│   └── index.ts                  # Taro 构建配置 + webpack alias
└── src/
    ├── app.tsx                   # Taro 入口
    ├── app.config.ts             # 全局页面路由表 + 窗口样式
    ├── app.scss                  # 全局样式（得物风：行式商品卡 / 钱包 Hero / Tab 激活态等）
    ├── types/api.ts              # 与 admin 同源 TS 类型
    ├── services/
    │   ├── http.ts               # Taro.request 统一拦截（401 + RpcStatus）
    │   ├── auth.ts               # wxLogin + refresh + logout + devMockLogin
    │   ├── product.ts
    │   ├── order.ts
    │   ├── share.ts
    │   ├── marketing.ts
    │   └── index.ts
    ├── stores/
    │   └── auth.ts               # 极简 store（内存 + Taro.storage 持久化）
    ├── components/
    │   ├── Banner.tsx            # 顶部 Hero 渐变 banner
    │   ├── ProductCard.tsx       # 行式商品卡（200rpx 灰底 + 标题/价格/库存）
    │   └── PriceTag.tsx          # 大字价 + 货币符号 + 已售数
    └── pages/
        ├── login/                # 微信一键登录 + dev mock 登录（仅 dev 编译可见）
        ├── index/                # 热门推荐首页
        ├── products/             # 商品列表（搜索 + ProductCard）
        ├── product-detail/       # 商品详情 + 购买 + 分享
        ├── orders/               # 我的订单
        ├── order-detail/         # 订单详情 + 取消
        ├── share/                # 分销网络 + 推广 token 生成
        ├── wallet/               # 钱包 Hero + 流水（mock）
        └── profile/              # 个人中心 + 4 个入口卡 + 登出
```

## 本地开发

```bash
# 安装依赖（Node ≥ 22）
mise use node@22
npm install

# 微信小程序（产物在 dist/，用微信开发者工具导入）
npm run dev:weapp

# H5 调试
npm run dev:h5
```

### 后端地址

通过 `SHARE_SHOP_API_BASE` 环境变量注入，**运行时** 通过 `process.env.SHARE_SHOP_API_BASE` 读取（编译时 Taro 会替换为字面量字符串）：

```bash
SHARE_SHOP_API_BASE=http://127.0.0.1:8000 npm run dev:h5
```

dev 默认 `http://127.0.0.1:8000`（gateway 暴露端口）；prod 由 CI 注入线上域名。

### 微信开发者工具配置

`project.config.json` 设置 `miniprogramRoot: dist/`，开发者工具"导入项目"指向 `frontend/miniapp/`，即可在模拟器中预览。

如果还没有 AppID，可先用"测试号"模式（开发者工具允许）。

## 静态检查与构建

```bash
npm run lint         # tsc --noEmit
npm run build:weapp  # 产物到 dist/，给微信开发者工具上传
npm run build:h5     # 产物到 dist/，可被 nginx 托管
```

### 构建注意事项

本项目用 `overrides` 把 webpack 锁到 5.94.0。原因：Taro 3.6.40 自带的 `webpackbar@5.0.2` 在 webpack ≥ 5.95 上会因 `ProgressPlugin` 新增的 schema 校验而崩溃（[上游 issue](https://github.com/…)）。如果以后升级 Taro 到 3.7+ 可以移除此 pin。

## 鉴权流

1. `profile` 页未登录 → "立即登录" 跳 `pages/login/index`。
2. `Login.tsx` 调 `Taro.login()` 拿 code → `authService.wxLogin()` 发到 `auth-service.wx-login`（POST `/api/v1/auth/wx-login`）。
3. 后端返 `{ token, refreshToken, expiresIn, userId, role }` → 写 `AuthStore`（Taro.storage）→ 跳首页。
4. `http.ts` 自动给后续请求加 `Authorization: Bearer <token>`。
5. 后端 401 → 清 store + 跳登录页。
6. dev 模式（H5）可点"开发者 mock 登录"按钮，直接构造假 token，方便本地联调。

## 三级分销

- `product-detail` 接收 `?shareToken=...` 入参（从分享卡片/链接进），下单时透传给 `orderService.create`。
- `share/index` 调 `shareService.distribution(uid)` 拿 1/2/3 级下级树，渲染成三组卡片（10% / 5% / 2% 佣金比例固定）。

> 佣金比例当前在前端硬编码（`share/index.tsx` 的 `levelSummary`）。后续可从 `commission-config` 接口拉取。

## 状态管理

不引第三方状态库（避免增加 h5 体积）。`AuthStore` 是一个简单 module-scope 对象 + `Taro.storage` 持久化：

```ts
// src/stores/auth.ts
export const AuthStore = {
  hydrate(): void { /* 从 storage 恢复 */ },
  getToken(): string { return state.token; },
  getUserId(): string { return state.userId; },
  isLoggedIn(): boolean { return Boolean(state.token); },
  setAuth(a: AuthReply): void { /* 写内存 + storage */ },
  clear(): void { /* 清内存 + storage */ },
};
```

页面级状态一律 `useState` / `useEffect`，不抽 store。

## 已知限制

- **没有原生 TabBar**：当前用 `Taro.navigateTo` 跳转。后续阶段可在 `app.config.ts` 加 `tabBar` 字段，把"首页 / 订单 / 个人中心"做成原生 tab。
- **没有自定义导航栏**：依赖微信默认导航。
- **钱包/流水 mock**：后端 user proto 暂无 wallet 字段，前端在 `wallet/index.tsx` 直接 mock 0。
- **支付 mock**：`order-detail` 调支付时弹 toast 提示，不会跳真实收银台。

## 后续

- 把 `types/api.ts` 改成单一来源 re-export `frontend/shared/api.generated.ts`。
- 等后端 user proto 加 wallet 字段后接入真实余额与流水。
- 加 weapp 自定义 TabBar 提升切换体验。
- 接入 e2e 测试（minitest / taro-test）。
