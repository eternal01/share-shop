// 阶段 6-1：admin 鉴权状态（Zustand）
//
// 只保留 token + 登录用户身份；接口权限交给后端 RBAC，admin 这边
// 只关心"是否已登录"和"当前是不是 admin"。
//
// 持久化用 localStorage，刷新页面不丢登录态；http 拦截器读 getState() 拿 token。
//
// 安全：token 存 localStorage 而非 cookie 简单，但 admin 用一个 XSS 风险更可控
// （内部工具），如果之后要严格防 XSS 可换 httpOnly cookie。

import { create } from 'zustand';
import { persist } from 'zustand/middleware';

export interface AuthState {
  token: string;
  refreshToken: string;
  userId: string;
  role: string; // 'admin' | 'user' | ''
  setAuth: (a: { token: string; refreshToken: string; userId: string; role: string }) => void;
  clear: () => void;
}

const STORAGE_KEY = 'share-shop-admin-auth';

export const useAuthStore = create<AuthState>()(
  persist(
    (set) => ({
      token: '',
      refreshToken: '',
      userId: '',
      role: '',
      setAuth: (a) => set(a),
      clear: () => set({ token: '', refreshToken: '', userId: '', role: '' }),
    }),
    {
      name: STORAGE_KEY,
      // 刷新不丢登录；显式调 clear() 才清
      partialize: (s) => ({
        token: s.token,
        refreshToken: s.refreshToken,
        userId: s.userId,
        role: s.role,
      }),
    },
  ),
);

// 路由守卫用
export const selectIsLoggedIn = (s: AuthState) => Boolean(s.token);
export const selectIsAdmin = (s: AuthState) => s.role === 'admin';
