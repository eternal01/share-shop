/* eslint-disable */
// AUTO-GENERATED. DO NOT EDIT.
// Regenerate via:
//   ./backend/scripts/openapi-ts-codegen.py
// 或者:  make gen-frontend-types

// === auto-generated from auth-service.json ===
export interface v1AuthReply {
  token?: string;
  refreshToken?: string;
  expiresIn?: string;
  userId?: string;
  role?: string;
}

export interface v1LoginRequest {
  username?: string;
  password?: string;
}

export interface v1RefreshRequest {
  refreshToken?: string;
}

export interface v1WxLoginRequest {
  code?: string;
  iv?: string;
  encryptedData?: string;
}

// === auto-generated from user-service.json ===
export interface UserServiceUpdateUserBody {
  mobile?: string;
  nickname?: string;
  parentId?: string;
}

export interface v1CreateUserRequest {
  openid?: string;
  mobile?: string;
  nickname?: string;
  parentId?: string;
}

export interface v1DeleteReply {
  success?: boolean;
}

export interface v1DistributionNode {
  userId?: string;
  nickname?: string;
  level?: number;
  commission?: string;
}

export interface v1DistributionReply {
  userId?: string;
  nodes?: v1DistributionNode[];
}

export interface v1ListUsersReply {
  users?: v1UserReply[];
  total?: string;
}

export interface v1UserReply {
  id?: string;
  openid?: string;
  mobile?: string;
  nickname?: string;
  level?: number;
  parentId?: string;
  createdAt?: string;
  updatedAt?: string;
}

// === auto-generated from product-service.json ===
export interface ProductServiceReleaseStockBody {
  quantity?: number;
}

export interface ProductServiceReserveStockBody {
  quantity?: number;
}

export interface ProductServiceUpdateProductBody {
  name?: string;
  category?: string;
  sku?: string;
  price?: string;
  stock?: string;
}

export interface v1CreateProductRequest {
  merchantId?: string;
  name?: string;
  category?: string;
  sku?: string;
  price?: string;
  stock?: string;
}

export interface v1DeleteReply {
  success?: boolean;
}

export interface v1ListProductsReply {
  products?: v1ProductReply[];
  total?: string;
}

export interface v1ProductReply {
  id?: string;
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

export interface v1ReleaseStockReply {
  success?: boolean;
}

export interface v1ReserveStockReply {
  newStock?: string;
  success?: boolean;
}

// === auto-generated from order-service.json ===
export type OrderServiceCancelOrderBody = Record<string, never>;

export interface v1CreateOrderRequest {
  userId?: string;
  items?: v1OrderItem[];
  totalAmount?: string;
  payAmount?: string;
  shareToken?: string;
}

export interface v1ListOrdersReply {
  orders?: v1OrderReply[];
  total?: string;
}

export interface v1OrderItem {
  productId?: string;
  quantity?: number;
  unitPrice?: string;
}

export interface v1OrderReply {
  id?: string;
  userId?: string;
  status?: string;
  totalAmount?: string;
  payAmount?: string;
  shareToken?: string;
  createdAt?: string;
  updatedAt?: string;
  items?: v1OrderItem[];
}

// === auto-generated from share-service.json ===
export interface v1CreateShareRequest {
  userId?: string;
  productId?: string;
  channel?: string;
}

export interface v1ShareReply {
  id?: string;
  userId?: string;
  productId?: string;
  shareToken?: string;
  channel?: string;
  expiresAt?: string;
  createdAt?: string;
}

// === auto-generated from marketing-service.json ===
export interface v1HotReply {
  products?: v1Recommendation[];
}

export interface v1Recommendation {
  productId?: string;
  productName?: string;
  score?: string;
  reason?: string;
}

// === auto-generated from gateway-service.json ===
export interface v1RouteReply {
  status?: number;
  body?: string;
  headers?: Record<string, unknown>;
}

export interface v1RouteRequest {
  path?: string;
  method?: string;
  body?: string;
  headers?: Record<string, unknown>;
}
