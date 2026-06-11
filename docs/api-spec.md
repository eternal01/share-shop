# API 规范

## 统一网关入口
所有前端请求通过 `gateway-service` 统一入口转发，网关负责：
- JWT 鉴权与角色校验
- 请求路由和服务限流
- 统一异常返回与日志埋点
- 小程序端和管理端差异化鉴权

## 认证与鉴权
- 小程序端：微信授权后获取 JWT，后续请求携带 `Authorization: Bearer <token>`。
- 管理端：账号密码登录后获取 JWT，并在网关中执行 RBAC 权限校验。

## auth-service
### REST
- `POST /api/v1/auth/wx-login`
  - 请求：`{ code, iv, encryptedData }`
  - 响应：`{ token, refreshToken, expiresIn, userId, role }`
- `POST /api/v1/auth/login`
  - 请求：`{ username, password }`
  - 响应：`{ token, refreshToken, expiresIn, userId, role }`
- `POST /api/v1/auth/refresh`
  - 请求：`{ refreshToken }`
  - 响应：`{ token, refreshToken, expiresIn }`

### gRPC
- `WxLogin(WxLoginRequest) returns (AuthReply)`
- `Login(LoginRequest) returns (AuthReply)`
- `RefreshToken(RefreshRequest) returns (AuthReply)`

## user-service
### REST
- `POST /api/v1/users`
- `GET /api/v1/users`
- `GET /api/v1/users/{id}`
- `PUT /api/v1/users/{id}`
- `DELETE /api/v1/users/{id}`
- `GET /api/v1/users/{id}/distribution`

### gRPC
- `CreateUser(CreateUserRequest) returns (UserReply)`
- `GetUser(GetUserRequest) returns (UserReply)`
- `UpdateUser(UpdateUserRequest) returns (UserReply)`
- `DeleteUser(DeleteUserRequest) returns (DeleteReply)`
- `ListUsers(ListUsersRequest) returns (ListUsersReply)`
- `GetDistribution(GetDistributionRequest) returns (DistributionReply)`

## product-service
### REST
- `POST /api/v1/products`
- `GET /api/v1/products`
- `GET /api/v1/products/{id}`
- `PUT /api/v1/products/{id}`
- `DELETE /api/v1/products/{id}`

### gRPC
- `CreateProduct(CreateProductRequest) returns (ProductReply)`
- `GetProduct(GetProductRequest) returns (ProductReply)`
- `UpdateProduct(UpdateProductRequest) returns (ProductReply)`
- `DeleteProduct(DeleteProductRequest) returns (DeleteReply)`
- `ListProducts(ListProductsRequest) returns (ListProductsReply)`

## order-service
### REST
- `POST /api/v1/orders`
- `GET /api/v1/orders/{id}`
- `GET /api/v1/orders`
- `POST /api/v1/orders/{id}/cancel`

### gRPC
- `CreateOrder(CreateOrderRequest) returns (OrderReply)`
- `GetOrder(GetOrderRequest) returns (OrderReply)`
- `ListOrders(ListOrdersRequest) returns (ListOrdersReply)`
- `CancelOrder(CancelOrderRequest) returns (OrderReply)`

## marketing-service
### REST
- `GET /api/v1/recommendations/hot`

### gRPC
- `GetHotRecommendations(RecommendationRequest) returns (HotReply)`

## share-service
### REST
- `POST /api/v1/shares`
- `GET /api/v1/shares/{token}`

### gRPC
- `CreateShare(CreateShareRequest) returns (ShareReply)`
- `ResolveShare(ResolveShareRequest) returns (ShareReply)`

## gateway-service
- 负责用户请求鉴权、RBAC 校验、路由转发、限流与异常统一处理。
- 对外暴露 HTTP/REST 接口，内部根据路由呼叫对应后端服务。
- 网关可以对小程序端和管理端请求执行不同的权限策略。
