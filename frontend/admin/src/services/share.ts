// 阶段 6-1：admin 分享服务 API

import http from './http';
import type { CreateShareRequest, Share } from '@/types/api';

export const shareApi = {
  create(body: CreateShareRequest) {
    return http.post<unknown, { data: Share }>('/api/v1/shares', body);
  },
  resolve(shareToken: string) {
    return http.get<unknown, { data: Share }>(`/api/v1/shares/${shareToken}`);
  },
};
