package http

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"share-shop/pkg/errs"
)

// toHTTPError 把业务错误转 gRPC status（Kratos HTTP gateway 会映射为 HTTP code）。
func toHTTPError(err error) error {
	if err == nil {
		return nil
	}
	if e, ok := err.(*errs.Error); ok {
		switch e.Reason {
		case errs.ReasonNotFound:
			return status.Error(codes.NotFound, e.Message)
		case errs.ReasonBadRequest:
			return status.Error(codes.InvalidArgument, e.Message)
		case errs.ReasonUnauthorized, errs.ReasonTokenExpired, errs.ReasonInvalidPassword, errs.ReasonWxLoginFailed:
			return status.Error(codes.Unauthenticated, e.Message)
		case errs.ReasonForbidden:
			return status.Error(codes.PermissionDenied, e.Message)
		case errs.ReasonConflict:
			return status.Error(codes.AlreadyExists, e.Message)
		case errs.ReasonInsufficientStock:
			return status.Error(codes.ResourceExhausted, e.Message)
		default:
			return status.Error(codes.Internal, e.Message)
		}
	}
	return status.Error(codes.Internal, err.Error())
}
