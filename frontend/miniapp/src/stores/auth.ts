// 阶段 6-2：miniapp 鉴权状态
//
// 极简 store：用 Taro.storage 持久化（h5 走 localStorage 桥接）。
// 不引第三方状态库，避免增加 Taro h5 体积。

import Taro from '@tarojs/taro';
import type { AuthReply } from '@/types/api';

interface AuthSnapshot {
  token: string;
  refreshToken: string;
  userId: string;
  role: string;
}

const STORAGE_KEY = 'share-shop-miniapp-auth';

let state: AuthSnapshot = {
  token: '',
  refreshToken: '',
  userId: '',
  role: '',
};

export const AuthStore = {
  hydrate(): void {
    try {
      const raw = Taro.getStorageSync(STORAGE_KEY);
      if (raw && typeof raw === 'object') {
        state = { ...state, ...(raw as AuthSnapshot) };
      }
    } catch {
      // 启动期 storage 不可用时静默
    }
  },
  getToken(): string {
    return state.token;
  },
  getRefreshToken(): string {
    return state.refreshToken;
  },
  getUserId(): string {
    return state.userId;
  },
  getRole(): string {
    return state.role;
  },
  isLoggedIn(): boolean {
    return Boolean(state.token);
  },
  setAuth(a: AuthReply): void {
    state = {
      token: a.token,
      refreshToken: a.refreshToken,
      userId: a.userId,
      role: a.role,
    };
    try {
      Taro.setStorageSync(STORAGE_KEY, state);
    } catch {
      // 存不上不阻塞当前会话
    }
  },
  clear(): void {
    state = { token: '', refreshToken: '', userId: '', role: '' };
    try {
      Taro.removeStorageSync(STORAGE_KEY);
    } catch {
      // ignore
    }
  },
};
