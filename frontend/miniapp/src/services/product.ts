// 阶段 6-2：miniapp 商品服务

import { request } from './http';
import type { ListProductsReply, Product } from '@/types/api';

export const productService = {
  list(params: { keyword?: string; page?: number; pageSize?: number; status?: string }) {
    return request<ListProductsReply>({ url: '/api/v1/products', params });
  },
  get(id: string) {
    return request<Product>({ url: `/api/v1/products/${id}` });
  },
};
