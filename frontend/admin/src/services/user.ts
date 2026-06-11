// 阶段 6-1：admin 用户服务 API
//
// 对应 backend/services/user-service/api/proto/v1/user-service.proto。

import http from './http';
import type {
  CreateUserRequest,
  DeleteReply,
  DistributionReply,
  ListUsersReply,
  UpdateUserRequest,
  User,
} from '@/types/api';

export const userApi = {
  list(params: { page?: number; pageSize?: number; keyword?: string }) {
    return http.get<unknown, { data: ListUsersReply }>('/api/v1/users', { params });
  },
  get(id: string) {
    return http.get<unknown, { data: User }>(`/api/v1/users/${id}`);
  },
  create(body: CreateUserRequest) {
    return http.post<unknown, { data: User }>('/api/v1/users', body);
  },
  update(id: string, body: UpdateUserRequest) {
    return http.put<unknown, { data: User }>(`/api/v1/users/${id}`, body);
  },
  remove(id: string) {
    return http.delete<unknown, { data: DeleteReply }>(`/api/v1/users/${id}`);
  },
  distribution(id: string) {
    return http.get<unknown, { data: DistributionReply }>(`/api/v1/users/${id}/distribution`);
  },
};
