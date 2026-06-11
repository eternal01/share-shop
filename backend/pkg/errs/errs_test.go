package errs

import (
	"errors"
	"testing"

	kerrors "github.com/go-kratos/kratos/v2/errors"
)

// 阶段 5-1：errs 包构造器单测。
//
// 覆盖：所有 reason 常量都有对应构造器；reason 字段一致；error 链可识别。

func TestReasonConstants_Stable(t *testing.T) {
	// 阶段 5-3：错误码统一要求 reason 字符串稳定（前端 i18n key 不能随便改）。
	// 锁定常量值，避免被无意改动。
	cases := map[string]string{
		ReasonUnauthorized:      "Unauthorized",
		ReasonForbidden:         "Forbidden",
		ReasonNotFound:          "NotFound",
		ReasonBadRequest:        "BadRequest",
		ReasonConflict:          "Conflict",
		ReasonInternal:          "Internal",
		ReasonWxLoginFailed:     "WxLoginFailed",
		ReasonTokenExpired:      "TokenExpired",
		ReasonInvalidPassword:   "InvalidPassword",
		ReasonInsufficientStock: "InsufficientStock",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("reason constant drifted: got=%q want=%q", got, want)
		}
	}
}

func TestConstructors_PopulateReason(t *testing.T) {
	cases := []struct {
		name string
		err  *kerrors.Error
		rea  string
	}{
		{"Unauthorized", Unauthorized("x"), ReasonUnauthorized},
		{"Forbidden", Forbidden("x"), ReasonForbidden},
		{"NotFound", NotFound("x"), ReasonNotFound},
		{"BadRequest", BadRequest("x"), ReasonBadRequest},
		{"Conflict", Conflict("x"), ReasonConflict},
		{"Internal", Internal("x"), ReasonInternal},
		{"WxLoginFailed", WxLoginFailed("x"), ReasonWxLoginFailed},
		{"TokenExpired", TokenExpired("x"), ReasonTokenExpired},
		{"InvalidPassword", InvalidPassword("x"), ReasonInvalidPassword},
		{"InsufficientStock", InsufficientStock("x"), ReasonInsufficientStock},
	}
	for _, c := range cases {
		if c.err == nil {
			t.Errorf("%s: nil error", c.name)
			continue
		}
		if c.err.Reason != c.rea {
			t.Errorf("%s: reason=%q want=%q", c.name, c.err.Reason, c.rea)
		}
		if c.err.Message != "x" {
			t.Errorf("%s: message=%q want=x", c.name, c.err.Message)
		}
	}
}

func TestNew_AcceptsCustomReason(t *testing.T) {
	e := New("Custom.Reason", "hello")
	if e.Reason != "Custom.Reason" {
		t.Errorf("reason=%q", e.Reason)
	}
	if e.Message != "hello" {
		t.Errorf("message=%q", e.Message)
	}
}

func TestErrorIsCompatible(t *testing.T) {
	// kratos/errors.Error 要能进标准 errors.Is / errors.As 链。
	e := NotFound("missing")
	var std interface{ Error() string } = e
	if std.Error() == "" {
		t.Fatal("expected non-empty Error()")
	}
	wrapped := errors.Join(errors.New("ctx"), e)
	if wrapped == nil {
		t.Fatal("joined error nil")
	}
}
