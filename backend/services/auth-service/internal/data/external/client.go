// Package external 是 auth-service 的外部服务调用层。
//
// 阶段 3 批次 2：WXClient 调真 jscode2session。
// dev 友好：app_id 或 app_secret 留空时跳过 HTTP，把 code 本身当 openid 兜底。
package external

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"share-shop/pkg/errs"
)

// WXConfig 描述微信小程序 jscode2session 所需参数。
//
// 字段值由 wire 从 bootstrap.ServiceConfig.WX 注入。
type WXConfig struct {
	AppID     string
	AppSecret string
	Endpoint  string
}

// WXClient 调 https://api.weixin.qq.com/sns/jscode2session 把 js_code 换成 openid / session_key / unionid。
type WXClient struct {
	cfg     WXConfig
	http    *http.Client
	devMode bool // app_id 或 app_secret 留空时为 true
}

// NewWXClient 构造 WXClient。
//
// devMode 时 Code2Session 跳过 HTTP 把 input code 当 openid 返回。
func NewWXClient(cfg WXConfig) *WXClient {
	return &WXClient{
		cfg: cfg,
		http: &http.Client{
			Timeout: 5 * time.Second,
		},
		devMode: cfg.AppID == "" || cfg.AppSecret == "",
	}
}

// sessionReply 描述 jscode2session 的 JSON 响应。
type sessionReply struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	UnionID    string `json:"unionid"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

// Code2Session 把 js_code 换 openid。
//
// dev 模式（AppID/Secret 留空）直接返回 code 当 openid，方便本地起服调试。
// 失败统一包装成 errs.WxLoginFailed，handler 端用 errs.Is(ReasonWxLoginFailed) 判断。
func (c *WXClient) Code2Session(ctx context.Context, code string) (string, error) {
	if code == "" {
		return "", errs.BadRequest("wx login code is required")
	}
	if c.devMode {
		return code, nil
	}

	endpoint := c.cfg.Endpoint
	if endpoint == "" {
		endpoint = "https://api.weixin.qq.com/sns/jscode2session"
	}
	q := url.Values{}
	q.Set("appid", c.cfg.AppID)
	q.Set("secret", c.cfg.AppSecret)
	q.Set("js_code", code)
	q.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return "", errs.WxLoginFailed("build request: " + err.Error())
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return "", errs.WxLoginFailed("call jscode2session: " + err.Error())
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", errs.WxLoginFailed("read jscode2session body: " + err.Error())
	}
	var sr sessionReply
	if err := json.Unmarshal(body, &sr); err != nil {
		return "", errs.WxLoginFailed("decode jscode2session: " + err.Error())
	}
	if sr.ErrCode != 0 || sr.OpenID == "" {
		return "", errs.WxLoginFailed(fmt.Sprintf("jscode2session errcode=%d errmsg=%s", sr.ErrCode, sr.ErrMsg))
	}
	return sr.OpenID, nil
}
