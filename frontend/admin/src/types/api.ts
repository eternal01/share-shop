// 阶段 6-1：admin TypeScript 类型定义
//
// 直接对应 backend/services/<svc>/api/proto/v1/*.proto + docs/openapi/*.swagger.json。
// 后端 proto 字段是 snake_case（如 user_id / total_amount），OpenAPI 已经是 camelCase，
// 这里统一用 camelCase，与 axios 序列化结果对齐（axios 默认发什么字段名就用什么）。
//
// 数字约定：后端 ID/金额/时间戳全部是 int64（string 编码，避免 JS 精度丢失）。
// 时间戳单位：proto 字段没标 google.protobuf.Timestamp 时是 unix 秒。

// ---------- auth ----------

export interface LoginRequest {
  username: string;
  password: string;
}

export interface WxLoginRequest {
  code: string;
  iv?: string;
  encryptedData?: string;
}

export interface RefreshRequest {
  refreshToken: string;
}

export interface AuthReply {
  token: string;
  refreshToken: string;
  expiresIn: string; // int64
  userId: string;    // int64
  role: string;      // 'admin' | 'user' | ''
}

// ---------- user ----------

export interface CreateUserRequest {
  openid?: string;
  mobile?: string;
  nickname?: string;
  parentId?: string;
}

export interface UpdateUserRequest {
  mobile?: string;
  nickname?: string;
  parentId?: string;
}

export interface User {
  id: string;
  openid?: string;
  mobile?: string;
  nickname?: string;
  level?: number;
  parentId?: string;
  createdAt?: string;
  updatedAt?: string;
}

export interface ListUsersReply {
  users?: User[];
  total?: string;
}

export interface DistributionNode {
  userId: string;
  nickname?: string;
  level?: number;
  commission?: string;
}

export interface DistributionReply {
  userId?: string;
  nodes?: DistributionNode[];
}

// ---------- product ----------

export interface CreateProductRequest {
  merchantId?: string;
  name?: string;
  category?: string;
  sku?: string;
  price?: string;
  stock?: string;
}

export interface UpdateProductRequest {
  name?: string;
  category?: string;
  sku?: string;
  price?: string;
  stock?: string;
}

export interface Product {
  id: string;
  merchantId?: string;
  name?: string;
  category?: string;
  sku?: string;
  price?: string;
  stock?: string;
  status?: string;
  createdAt?: string;
  updatedAt?: string;
}

export interface ListProductsReply {
  products?: Product[];
  total?: string;
}

export interface ReserveStockRequest {
  quantity: number;
}

export interface ReserveStockReply {
  newStock?: string;
  success?: boolean;
}

export interface ReleaseStockRequest {
  quantity: number;
}

export interface ReleaseStockReply {
  success?: boolean;
}

// ---------- order ----------

export interface OrderItem {
  productId: string;
  quantity: number;
  unitPrice: string;
}

export interface CreateOrderRequest {
  userId: string;
  items: OrderItem[];
  totalAmount: string;
  payAmount: string;
  shareToken?: string;
}

export interface Order {
  id: string;
  userId: string;
  status: string;
  totalAmount: string;
  payAmount: string;
  shareToken?: string;
  createdAt?: string;
  updatedAt?: string;
  items?: OrderItem[];
}

export interface ListOrdersReply {
  orders?: Order[];
  total?: string;
}

// ---------- share ----------

export interface CreateShareRequest {
  userId: string;
  productId: string;
  channel?: string;
}

export interface Share {
  id: string;
  userId: string;
  productId: string;
  shareToken: string;
  channel?: string;
  expiresAt?: string;
  createdAt?: string;
}

// ---------- marketing ----------

export interface Recommendation {
  productId: string;
  productName?: string;
  score?: string;
  reason?: string;
}

export interface HotReply {
  products?: Recommendation[];
}

// ---------- gateway ----------

export interface RouteRequest {
  path: string;
  method: string;
  body?: string; // base64
  headers?: Record<string, string>;
}

export interface RouteReply {
  status?: number;
  body?: string; // base64
  headers?: Record<string, string>;
}

// ---------- common ----------

export interface RpcStatus {
  code: number;
  message: string;
  details?: unknown[];
}

export interface DeleteReply {
  success?: boolean;
}
