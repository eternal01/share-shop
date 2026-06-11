// 阶段 6-1：admin 订单服务 API

import http from './http';
import type { ListOrdersReply, Order, CreateOrderRequest } from '@/types/api';

export const orderApi = {
  list(params: { userId?: string; page?: number; pageSize?: number }) {
    return http.get<unknown, { data: ListOrdersReply }>('/api/v1/orders', { params });
  },
  get(id: string) {
    return http.get<unknown, { data: Order }>(`/api/v1/orders/${id}`);
  },
  create(body: CreateOrderRequest) {
    return http.post<unknown, { data: Order }>('/api/v1/orders', body);
  },
  cancel(id: string) {
    return http.post<unknown, { data: Order }>(`/api/v1/orders/${id}/cancel`, {});
  },
};
