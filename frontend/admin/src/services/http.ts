// 阶段 6-1：admin 统一 HTTP 客户端
//
// 走 Vite proxy：dev 时 /api/* -> http://127.0.0.1:8000（gateway）。
// 401 自动清 token 跳登录页；后端 biz error 通过 antd message 提示。
//
// 注意：后端 HTTP handler 是 Kratos 生成的，错误响应是 google.rpc.Status JSON。
// 我们用 RpcStatus 形状去解析（code=0 业务成功，非 0 业务失败）。

import axios, { type AxiosInstance, type AxiosResponse } from 'axios';
import { message } from 'antd';
import { useAuthStore } from '@/stores/auth';

interface ErrorResponse {
  code: number;
  message: string;
  details?: unknown[];
}

const http: AxiosInstance = axios.create({
  baseURL: '/',
  timeout: 15_000,
  headers: { 'Content-Type': 'application/json' },
});

// ---- request: 自动带 Bearer token ----
http.interceptors.request.use((config) => {
  const token = useAuthStore.getState().token;
  if (token) {
    config.headers = config.headers ?? {};
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

// ---- response: 解包 + 错误处理 ----
http.interceptors.response.use(
  (resp: AxiosResponse) => {
    const data = resp.data as ErrorResponse | unknown;
    // 业务错误：{ code, message, details } 且 code !== 0
    if (
      data &&
      typeof data === 'object' &&
      'code' in data &&
      'message' in data &&
      typeof (data as ErrorResponse).code === 'number' &&
      (data as ErrorResponse).code !== 0
    ) {
      const err = data as ErrorResponse;
      message.error(err.message || `请求失败 (code=${err.code})`);
      return Promise.reject(new Error(err.message));
    }
    return resp;
  },
  (err) => {
    // HTTP 层错误（401/403/500/网络）
    const status = err?.response?.status;
    if (status === 401) {
      useAuthStore.getState().clear();
      // 用 window.location 避免在 hooks 外拿不到 navigate
      if (window.location.pathname !== '/login') {
        window.location.href = '/login';
      }
    }
    const msg = err?.response?.data?.message || err.message || '网络错误';
    message.error(msg);
    return Promise.reject(err);
  },
);

export default http;
