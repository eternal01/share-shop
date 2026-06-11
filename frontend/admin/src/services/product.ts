// 阶段 6-1：admin 商品服务 API

import http from './http';
import type {
  CreateProductRequest,
  DeleteReply,
  ListProductsReply,
  Product,
  ReleaseStockReply,
  ReleaseStockRequest,
  ReserveStockReply,
  ReserveStockRequest,
  UpdateProductRequest,
} from '@/types/api';

export const productApi = {
  list(params: { page?: number; pageSize?: number; keyword?: string; status?: string }) {
    return http.get<unknown, { data: ListProductsReply }>('/api/v1/products', { params });
  },
  get(id: string) {
    return http.get<unknown, { data: Product }>(`/api/v1/products/${id}`);
  },
  create(body: CreateProductRequest) {
    return http.post<unknown, { data: Product }>('/api/v1/products', body);
  },
  update(id: string, body: UpdateProductRequest) {
    return http.put<unknown, { data: Product }>(`/api/v1/products/${id}`, body);
  },
  remove(id: string) {
    return http.delete<unknown, { data: DeleteReply }>(`/api/v1/products/${id}`);
  },
  reserve(id: string, body: ReserveStockRequest) {
    return http.post<unknown, { data: ReserveStockReply }>(`/api/v1/products/${id}/reserve`, body);
  },
  release(id: string, body: ReleaseStockRequest) {
    return http.post<unknown, { data: ReleaseStockReply }>(`/api/v1/products/${id}/release`, body);
  },
};
