// 阶段 6-2：miniapp 鉴权服务
//
// 调 wx.login 拿 code -> 发到 auth-service.wx-login 换 token。

import Taro from '@tarojs/taro';
import { request } from './http';
import { AuthStore } from '@/stores/auth';
import type { AuthReply } from '@/types/api';

export const authService = {
  /** 调 wx.login 拿 code，再换后端 token。 */
  async wxLogin(): Promise<AuthReply> {
    const { code } = await Taro.login();
    const data = await request<AuthReply>({
      url: '/api/v1/auth/wx-login',
      method: 'POST',
      data: { code },
      // 登录前不带 token
      auth: false,
    });
    AuthStore.setAuth(data);
    return data;
  },

  /** 刷新 token。 */
  async refresh(): Promise<AuthReply> {
    const refreshToken = AuthStore.getRefreshToken();
    const data = await request<AuthReply>({
      url: '/api/v1/auth/refresh',
      method: 'POST',
      data: { refreshToken },
    });
    AuthStore.setAuth(data);
    return data;
  },

  /** 本地登出（无状态 JWT，仅清本地）。 */
  logout(): void {
    AuthStore.clear();
  },

  /**
   * dev-only：本地构造一个假 token 方便 mock 联调。
   * 后端 wx-login 接通后此方法应废弃（只用于 h5 dev 模式）。
   */
  devMockLogin(userId = '1', role = 'user'): void {
    AuthStore.setAuth({
      token: `mock-${userId}-${Date.now()}`,
      refreshToken: `mock-refresh-${userId}`,
      expiresIn: '7200',
      userId,
      role,
    });
  },
};
