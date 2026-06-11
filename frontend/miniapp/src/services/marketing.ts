// 阶段 6-2：miniapp 营销推荐服务

import { request } from './http';
import type { HotReply } from '@/types/api';

export const marketingService = {
  hot(params: { userId?: string; count?: number }) {
    return request<HotReply>({ url: '/api/v1/recommendations/hot', params });
  },
};
