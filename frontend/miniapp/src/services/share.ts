// 阶段 6-2：miniapp 分享服务

import { request } from './http';
import type { CreateShareRequest, DistributionReply, Share } from '@/types/api';

export const shareService = {
  create(body: CreateShareRequest) {
    return request<Share>({ url: '/api/v1/shares', method: 'POST', data: body });
  },
  resolve(shareToken: string) {
    return request<Share>({ url: `/api/v1/shares/${shareToken}` });
  },
  /** 用户分销网络（看自己的一/二/三级下级）。 */
  distribution(userId: string) {
    return request<DistributionReply>({ url: `/api/v1/users/${userId}/distribution` });
  },
};
