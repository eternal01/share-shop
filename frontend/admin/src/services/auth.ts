// 阶段 6-1：admin 鉴权相关 API
//
// 三个端点：
//   POST /api/v1/auth/login      username/password 登录（管理员）
//   POST /api/v1/auth/wx-login   微信小程序 code 登录（小程序用，admin 不直接调）
//   POST /api/v1/auth/refresh    刷新 access token

import http from './http';
import type { AuthReply, LoginRequest, RefreshRequest, WxLoginRequest } from '@/types/api';

export const authApi = {
  login(body: LoginRequest) {
    return http.post<unknown, { data: AuthReply }>('/api/v1/auth/login', body);
  },
  wxLogin(body: WxLoginRequest) {
    return http.post<unknown, { data: AuthReply }>('/api/v1/auth/wx-login', body);
  },
  refresh(body: RefreshRequest) {
    return http.post<unknown, { data: AuthReply }>('/api/v1/auth/refresh', body);
  },
};
