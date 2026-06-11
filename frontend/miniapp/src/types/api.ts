// 阶段 6-2：miniapp TypeScript 类型
//
// 与 admin/src/types/api.ts 同源（来自 docs/openapi/*.json）。
// 后续可由 openapi-typescript 自动生成，本文件先 hand-write 兜底。

export interface AuthReply {
  token: string;
  refreshToken: string;
  expiresIn: string;
  userId: string;
  role: string;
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

export interface OrderItem {
  productId: string;
  quantity: number;
  unitPrice: string;
}

export interface Order {
  id: string;
  userId: string;
  status: string;
  totalAmount: string;
  payAmount: string;
  paymentMethod?: string;
  shareToken?: string;
  createdAt?: string;
  updatedAt?: string;
  items?: OrderItem[];
}

export interface CreateOrderRequest {
  userId: string;
  items: OrderItem[];
  totalAmount: string;
  payAmount: string;
  shareToken?: string;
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

export interface CreateShareRequest {
  userId: string;
  productId: string;
  channel?: string;
}

export interface Recommendation {
  productId: string;
  productName?: string;
  score?: string;
  reason?: string;
}

export interface DistributionNode {
  userId: string;
  nickname?: string;
  level?: number;
  commission?: string;
}

// 请求/响应
export interface ListProductsReply {
  products?: Product[];
  total?: string;
}

export interface ListOrdersReply {
  orders?: Order[];
  total?: string;
}

export interface HotReply {
  products?: Recommendation[];
}

export interface DistributionReply {
  userId?: string;
  nodes?: DistributionNode[];
}
