// 阶段 6-1：admin 服务层 barrel
//
// 业务代码统一从 '@/services' 导入，避免散落各 service 文件的相对路径。

export { authApi } from './auth';
export { userApi } from './user';
export { productApi } from './product';
export { orderApi } from './order';
export { shareApi } from './share';
export { marketingApi } from './marketing';
export { gatewayApi } from './gateway';
export { default as http } from './http';
