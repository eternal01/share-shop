// 阶段 6-1：admin gateway 服务 API
//
// 现阶段主要给运维 / 排障用：直接打 gateway 看路由转发是否正确。

import http from './http';
import type { RouteReply, RouteRequest } from '@/types/api';

export const gatewayApi = {
  route(body: RouteRequest) {
    return http.post<unknown, { data: RouteReply }>('/api/v1/gateway/route', body);
  },
};
