// Package errs 提供统一的业务错误码与构造器。
//
// 设计原则：薄包装 kratos/errors，规定业务语义的 Reason 常量，
// 让阶段 3 业务实现可以替换散落在各处的 errors.New。
//
// Reason 字段会出现在 HTTP / gRPC 响应当中，作为前端 i18n 翻译的 key。
package errs

import (
	kerrors "github.com/go-kratos/kratos/v2/errors"
)

// 业务 Reason 常量。
//
// Reason 的命名采用"领域.行为"风格，前端按此 key 做翻译。
// HTTP code 与 gRPC code 暂用 Kratos 默认映射，阶段 5 统一审视。
const (
	ReasonUnauthorized      = "Unauthorized"
	ReasonForbidden         = "Forbidden"
	ReasonNotFound          = "NotFound"
	ReasonBadRequest        = "BadRequest"
	ReasonConflict          = "Conflict"
	ReasonInternal          = "Internal"
	ReasonWxLoginFailed     = "WxLoginFailed"
	ReasonTokenExpired      = "TokenExpired"
	ReasonInvalidPassword   = "InvalidPassword"
	ReasonInsufficientStock = "InsufficientStock"
)

// Error 是 kratos/errors.Error 的别名，方便业务侧直接返回。
type Error = kerrors.Error

// New 构造一个业务错误。
//
// reason 必须是本包定义的常量之一；message 是面向开发者/调用方的人读描述。
func New(reason, message string) *Error {
	return kerrors.New(1, reason, message)
}

// Unauthorized 401：未登录或登录态失效。
func Unauthorized(message string) *Error {
	return New(ReasonUnauthorized, message)
}

// Forbidden 403：已登录但没有权限。
func Forbidden(message string) *Error {
	return New(ReasonForbidden, message)
}

// NotFound 404：资源不存在。
func NotFound(message string) *Error {
	return New(ReasonNotFound, message)
}

// BadRequest 400：请求参数不合法。
func BadRequest(message string) *Error {
	return New(ReasonBadRequest, message)
}

// Conflict 409：资源状态冲突（如重复创建、版本过期）。
func Conflict(message string) *Error {
	return New(ReasonConflict, message)
}

// Internal 500：服务器内部错误。
func Internal(message string) *Error {
	return New(ReasonInternal, message)
}

// WxLoginFailed 微信登录失败（jscode2session 错误 / code 无效等）。
func WxLoginFailed(message string) *Error {
	return New(ReasonWxLoginFailed, message)
}

// TokenExpired token 已过期。
func TokenExpired(message string) *Error {
	return New(ReasonTokenExpired, message)
}

// InvalidPassword 密码错误。
func InvalidPassword(message string) *Error {
	return New(ReasonInvalidPassword, message)
}

// InsufficientStock 库存不足。
func InsufficientStock(message string) *Error {
	return New(ReasonInsufficientStock, message)
}
