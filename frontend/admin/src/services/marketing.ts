// 阶段 6-1：admin 营销服务 API

import http from './http';
import type { HotReply } from '@/types/api';

export const marketingApi = {
  hot(params: { userId?: string; count?: number }) {
    return http.get<unknown, { data: HotReply }>('/api/v1/recommendations/hot', { params });
  },
};
