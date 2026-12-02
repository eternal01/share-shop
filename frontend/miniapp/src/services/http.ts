// 阶段 6-2：miniapp 统一 HTTP 客户端
//
// 走 Taro.request：dev 默认走本地 mock（编译到 h5 跑时用）。
// 401 自动清 token 跳登录页；业务错误统一 toast。
//
// 基础地址：通过 process.env.SHARE_SHOP_API_BASE 注入；
// dev 时可指向 http://127.0.0.1:8000（gateway），prod 时由运维在 CI 注入。

import Taro from '@tarojs/taro';
import { AuthStore } from '@/stores/auth';

const API_BASE = process.env.SHARE_SHOP_API_BASE ?? 'http://127.0.0.1:8080';

interface RpcStatus {
  code: number;
  message: string;
  details?: unknown[];
}

interface RequestOptions {
  url: string;
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE';
  data?: unknown;
  params?: Record<string, string | number | undefined>;
  auth?: boolean;
  headers?: Record<string, string>;
}

function buildUrl(path: string, params?: Record<string, string | number | undefined>): string {
  const base = path.startsWith('http') ? path : `${API_BASE}${path}`;
  if (!params) return base;
  const qs = Object.entries(params)
    .filter(([, v]) => v !== undefined && v !== '')
    .map(([k, v]) => `${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`)
    .join('&');
  return qs ? `${base}?${qs}` : base;
}

export async function request<T>(opts: RequestOptions): Promise<T> {
  const headers: Record<string, string> = { ...opts.headers, 'Content-Type': 'application/json' };
  if (opts.auth !== false) {
    const token = AuthStore.getToken();
    if (token) headers.Authorization = `Bearer ${token}`;
  }
  const resp = await Taro.request({
    url: buildUrl(opts.url, opts.params),
    method: opts.method ?? 'GET',
    data: opts.data,
    header: headers,
  });

  if (resp.statusCode === 401) {
    AuthStore.clear();
    Taro.showToast({ title: '请先登录', icon: 'none' });
    setTimeout(() => {
      Taro.reLaunch({ url: '/pages/login/index' });
    }, 600);
    throw new Error('unauthorized');
  }
  if (resp.statusCode < 200 || resp.statusCode >= 300) {
    Taro.showToast({ title: `网络错误 ${resp.statusCode}`, icon: 'none' });
    throw new Error(`http ${resp.statusCode}`);
  }

  const body = resp.data as RpcStatus | T;
  if (
    body &&
    typeof body === 'object' &&
    'code' in body &&
    'message' in body &&
    typeof (body as RpcStatus).code === 'number' &&
    (body as RpcStatus).code !== 0
  ) {
    const err = body as RpcStatus;
    Taro.showToast({ title: err.message || '请求失败', icon: 'none' });
    throw new Error(err.message);
  }
  return body as T;
}
