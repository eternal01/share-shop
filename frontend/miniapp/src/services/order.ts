// 阶段 6-2：miniapp 订单服务

import { request } from './http';
import type { CreateOrderRequest, ListOrdersReply, Order } from '@/types/api';

export const orderService = {
  list(params: { userId?: string; page?: number; pageSize?: number }) {
    return request<ListOrdersReply>({ url: '/api/v1/orders', params });
  },
  get(id: string) {
    return request<Order>({ url: `/api/v1/orders/${id}` });
  },
  create(body: CreateOrderRequest, idempotencyKey: string) {
    return request<Order>({
      url: '/api/v1/orders',
      method: 'POST',
      data: body,
      headers: { 'Idempotency-Key': idempotencyKey },
    });
  },
  cancel(id: string) {
    return request<Order>({ url: `/api/v1/orders/${id}/cancel`, method: 'POST', data: {} });
  },
};
