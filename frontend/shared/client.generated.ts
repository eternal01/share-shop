/* eslint-disable */
// AUTO-GENERATED. DO NOT EDIT.
// Regenerate via:
//   ./backend/scripts/openapi-ts-codegen.py
// 或者:  make gen-frontend-types

// Minimal fetch wrapper - 业务层用 axios / Taro.request 都可以自己包；
// 这一版只产类型 + 调用模板，运行时由前端项目自己选实现。

type FetcherOpts = { method: string; path: string; query?: Record<string, unknown>; body?: unknown };
declare const __fetcher: <T>(opts: FetcherOpts) => Promise<T>;
// === auto-generated from auth-service.json ===
import type * as T from './api.generated';

export const authClient = {
  AuthService_Login(body: T.v1LoginRequest): Promise<T.v1AuthReply> {
    return __fetcher<T.v1AuthReply>({ method: 'POST', path: '/api/v1/auth/login' });
  },

  AuthService_RefreshToken(body: T.v1RefreshRequest): Promise<T.v1AuthReply> {
    return __fetcher<T.v1AuthReply>({ method: 'POST', path: '/api/v1/auth/refresh' });
  },

  AuthService_WxLogin(body: T.v1WxLoginRequest): Promise<T.v1AuthReply> {
    return __fetcher<T.v1AuthReply>({ method: 'POST', path: '/api/v1/auth/wx-login' });
  },

};

// === auto-generated from user-service.json ===
import type * as T from './api.generated';

export const userClient = {
  UserService_ListUsers(query?: { page?: number, pageSize?: number, keyword?: string }): Promise<T.v1ListUsersReply> {
    return __fetcher<T.v1ListUsersReply>({ method: 'GET', path: '/api/v1/users' });
  },

  UserService_CreateUser(body: T.v1CreateUserRequest): Promise<T.v1UserReply> {
    return __fetcher<T.v1UserReply>({ method: 'POST', path: '/api/v1/users' });
  },

  UserService_GetUser(path: { id: string }): Promise<T.v1UserReply> {
    return __fetcher<T.v1UserReply>({ method: 'GET', path: '/api/v1/users/{id}' });
  },

  UserService_DeleteUser(path: { id: string }): Promise<T.v1DeleteReply> {
    return __fetcher<T.v1DeleteReply>({ method: 'DELETE', path: '/api/v1/users/{id}' });
  },

  UserService_UpdateUser(path: { id: string }, body: T.UserServiceUpdateUserBody): Promise<T.v1UserReply> {
    return __fetcher<T.v1UserReply>({ method: 'PUT', path: '/api/v1/users/{id}' });
  },

  UserService_GetDistribution(path: { id: string }): Promise<T.v1DistributionReply> {
    return __fetcher<T.v1DistributionReply>({ method: 'GET', path: '/api/v1/users/{id}/distribution' });
  },

};

// === auto-generated from product-service.json ===
import type * as T from './api.generated';

export const productClient = {
  ProductService_ListProducts(query?: { page?: number, pageSize?: number, keyword?: string }): Promise<T.v1ListProductsReply> {
    return __fetcher<T.v1ListProductsReply>({ method: 'GET', path: '/api/v1/products' });
  },

  ProductService_CreateProduct(body: T.v1CreateProductRequest): Promise<T.v1ProductReply> {
    return __fetcher<T.v1ProductReply>({ method: 'POST', path: '/api/v1/products' });
  },

  ProductService_GetProduct(path: { id: string }): Promise<T.v1ProductReply> {
    return __fetcher<T.v1ProductReply>({ method: 'GET', path: '/api/v1/products/{id}' });
  },

  ProductService_DeleteProduct(path: { id: string }): Promise<T.v1DeleteReply> {
    return __fetcher<T.v1DeleteReply>({ method: 'DELETE', path: '/api/v1/products/{id}' });
  },

  ProductService_UpdateProduct(path: { id: string }, body: T.ProductServiceUpdateProductBody): Promise<T.v1ProductReply> {
    return __fetcher<T.v1ProductReply>({ method: 'PUT', path: '/api/v1/products/{id}' });
  },

  ProductService_ReleaseStock(path: { id: string }, body: T.ProductServiceReleaseStockBody): Promise<T.v1ReleaseStockReply> {
    return __fetcher<T.v1ReleaseStockReply>({ method: 'POST', path: '/api/v1/products/{id}/release' });
  },

  ProductService_ReserveStock(path: { id: string }, body: T.ProductServiceReserveStockBody): Promise<T.v1ReserveStockReply> {
    return __fetcher<T.v1ReserveStockReply>({ method: 'POST', path: '/api/v1/products/{id}/reserve' });
  },

};

// === auto-generated from order-service.json ===
import type * as T from './api.generated';

export const orderClient = {
  OrderService_ListOrders(query?: { userId?: string, page?: number, pageSize?: number }): Promise<T.v1ListOrdersReply> {
    return __fetcher<T.v1ListOrdersReply>({ method: 'GET', path: '/api/v1/orders' });
  },

  OrderService_CreateOrder(body: T.v1CreateOrderRequest): Promise<T.v1OrderReply> {
    return __fetcher<T.v1OrderReply>({ method: 'POST', path: '/api/v1/orders' });
  },

  OrderService_GetOrder(path: { id: string }): Promise<T.v1OrderReply> {
    return __fetcher<T.v1OrderReply>({ method: 'GET', path: '/api/v1/orders/{id}' });
  },

  OrderService_CancelOrder(path: { id: string }, body: T.OrderServiceCancelOrderBody): Promise<T.v1OrderReply> {
    return __fetcher<T.v1OrderReply>({ method: 'POST', path: '/api/v1/orders/{id}/cancel' });
  },

};

// === auto-generated from share-service.json ===
import type * as T from './api.generated';

export const shareClient = {
  ShareService_CreateShare(body: T.v1CreateShareRequest): Promise<T.v1ShareReply> {
    return __fetcher<T.v1ShareReply>({ method: 'POST', path: '/api/v1/shares' });
  },

  ShareService_ResolveShare(path: { shareToken: string }): Promise<T.v1ShareReply> {
    return __fetcher<T.v1ShareReply>({ method: 'GET', path: '/api/v1/shares/{shareToken}' });
  },

};

// === auto-generated from marketing-service.json ===
import type * as T from './api.generated';

export const marketingClient = {
  MarketingService_GetHotRecommendations(query?: { userId?: string, count?: number }): Promise<T.v1HotReply> {
    return __fetcher<T.v1HotReply>({ method: 'GET', path: '/api/v1/recommendations/hot' });
  },

};

// === auto-generated from gateway-service.json ===
import type * as T from './api.generated';

export const gatewayClient = {
  GatewayService_Route(body: T.v1RouteRequest): Promise<T.v1RouteReply> {
    return __fetcher<T.v1RouteReply>({ method: 'POST', path: '/api/v1/gateway/route' });
  },

};
