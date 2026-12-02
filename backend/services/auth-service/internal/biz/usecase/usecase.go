// Package usecase 是 auth-service 的业务逻辑层。
//
// 阶段 3 批次 2：
//   - 注入 *auth.Manager（JWT 签发/解析）、WXClient、AdminRepo、AuthCache。
//   - WXLogin 调真 jscode2session（dev 模式跳过 HTTP，把 code 当 openid）。
//   - Login 走 bcrypt 校验管理员密码。
//   - RefreshToken 流程：verify refresh → 比对 Redis → 签新 access + 轮换 refresh。
//   - ValidateToken 走 *auth.Manager.Verify，签名错/过期统一 errs.Unauthorized / errs.TokenExpired。
//   - 错误码化：所有 errors.New 替换为 pkg/errs.Xxx。
package usecase

import (
	"context"
	"golang.org/x/crypto/bcrypt"
	"strings"

	pkgauth "share-shop/pkg/auth"
	"share-shop/pkg/errs"
	"share-shop/services/auth-service/internal/biz/entity"
	"share-shop/services/auth-service/internal/biz/repository"
	"share-shop/services/auth-service/internal/data/cache"
	"share-shop/services/auth-service/internal/data/external"
)

// AuthUseCase 是 auth-service 暴露给 handler 的业务接口。
type AuthUseCase interface {
	WXLogin(ctx context.Context, code string) (*entity.AuthToken, error)
	Login(ctx context.Context, username, password string) (*entity.AuthToken, error)
	RefreshToken(ctx context.Context, refreshToken string) (*entity.AuthToken, error)
	ValidateToken(ctx context.Context, token string) (bool, error)
}

// UserProvisioner resolves a WeChat OpenID to the canonical business user ID.
type UserProvisioner interface {
	EnsureUserByOpenID(ctx context.Context, openid string) (*entity.User, error)
}

type authUseCase struct {
	userProvisioner UserProvisioner
	authRepo        repository.AuthRepository
	adminRepo       repository.AdminRepository
	jwtMgr          *pkgauth.Manager
	wxClient        *external.WXClient
	cache           *cache.AuthCache
}

// NewAuthUseCase 构造 authUseCase，注入所有依赖。
func NewAuthUseCase(
	userProvisioner UserProvisioner,
	authRepo repository.AuthRepository,
	adminRepo repository.AdminRepository,
	jwtMgr *pkgauth.Manager,
	wxClient *external.WXClient,
	cache *cache.AuthCache,
) AuthUseCase {
	return &authUseCase{
		userProvisioner: userProvisioner,
		authRepo:        authRepo,
		adminRepo:       adminRepo,
		jwtMgr:          jwtMgr,
		wxClient:        wxClient,
		cache:           cache,
	}
}

// WXLogin 微信小程序登录：
//  1. WXClient.Code2Session 拿 openid
//  2. 通过 user-service 幂等确保业务用户、钱包和分销关系存在
//  3. 签 access + refresh
//  4. 写 auth_tokens + Redis
func (uc *authUseCase) WXLogin(ctx context.Context, code string) (*entity.AuthToken, error) {
	if strings.TrimSpace(code) == "" {
		return nil, errs.BadRequest("empty wx login code")
	}

	openid, err := uc.wxClient.Code2Session(ctx, code)
	if err != nil {
		return nil, err
	}

	if uc.userProvisioner == nil {
		return nil, errs.Internal("user provisioner is not configured")
	}
	user, err := uc.userProvisioner.EnsureUserByOpenID(ctx, openid)
	if err != nil {
		return nil, errs.Internal("ensure business user: " + err.Error())
	}
	if user == nil || user.ID == 0 {
		return nil, errs.Internal("user service returned empty user")
	}
	if user.Status == "disabled" {
		return nil, errs.Forbidden("user disabled")
	}
	return uc.issueToken(ctx, user.ID, "user")
}

// Login 管理员账号密码登录（bcrypt 校验）。
func (uc *authUseCase) Login(ctx context.Context, username, password string) (*entity.AuthToken, error) {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" {
		return nil, errs.BadRequest("username and password are required")
	}

	admin, err := uc.adminRepo.FindByUsername(ctx, username)
	if err != nil {
		return nil, errs.Internal("find admin: " + err.Error())
	}
	if admin == nil {
		return nil, errs.Unauthorized("user not found")
	}
	if admin.Status == "disabled" {
		return nil, errs.Forbidden("admin disabled")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)); err != nil {
		return nil, errs.InvalidPassword("password mismatch")
	}

	role := admin.Role
	if role == "" {
		role = "admin"
	}
	return uc.issueToken(ctx, admin.ID, role)
}

// RefreshToken 走轮换流程：verify refresh → 比对 Redis → 签新 access + 新 refresh。
func (uc *authUseCase) RefreshToken(ctx context.Context, refreshToken string) (*entity.AuthToken, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, errs.BadRequest("refresh_token is required")
	}

	claims, err := uc.jwtMgr.Verify(refreshToken)
	if err != nil {
		return nil, err
	}
	if claims.Role != "" && !strings.HasPrefix(claims.Role, "refresh:") {
		return nil, errs.Unauthorized("not a refresh token")
	}

	userID := claims.UserID
	cached, err := uc.cache.GetRefresh(ctx, userID)
	if err == nil && cached != "" && cached != refreshToken {
		return nil, errs.Unauthorized("refresh token rotated or revoked")
	}

	role := strings.TrimPrefix(claims.Role, "refresh:")
	if role == "" {
		role = "user"
	}
	return uc.issueToken(ctx, userID, role)
}

// ValidateToken 调 JWT Manager.Verify，签名错/过期自动映射到 errs.Unauthorized / errs.TokenExpired。
//
// 返回值用 bool 是因为旧 handler 用 ok/error 风格；
// 业务失败已通过 err 表达，ok 永远为 true（无 err 时）。
func (uc *authUseCase) ValidateToken(ctx context.Context, token string) (bool, error) {
	if strings.TrimSpace(token) == "" {
		return false, errs.BadRequest("token is required")
	}
	if _, err := uc.jwtMgr.Verify(token); err != nil {
		return false, err
	}
	return true, nil
}

// issueToken 是 WXLogin / Login / RefreshToken 共同的签发路径。
//
// 流程：签 access + refresh（refresh 在 claims.Role 加 "refresh:" 前缀）→ 写 auth_tokens（access）→ 写 Redis access + refresh。
func (uc *authUseCase) issueToken(ctx context.Context, userID int64, role string) (*entity.AuthToken, error) {
	if uc.jwtMgr == nil {
		return nil, errs.Internal("jwt manager not injected")
	}

	access, exp, err := uc.jwtMgr.Sign(userID, role)
	if err != nil {
		return nil, errs.Internal("sign access: " + err.Error())
	}
	refresh, _, err := uc.jwtMgr.Sign(userID, "refresh:"+role)
	if err != nil {
		return nil, errs.Internal("sign refresh: " + err.Error())
	}

	tok := &entity.AuthToken{
		Token:        access,
		RefreshToken: refresh,
		UserID:       userID,
		Role:         role,
		ExpiresAt:    exp.Unix(),
	}

	// 写 DB（access）；失败 fallback 到日志即可，不阻塞登录。
	if err := uc.authRepo.SaveToken(ctx, tok); err != nil {
		_ = err
	}
	// 写 Redis：access + refresh。
	if uc.cache != nil {
		_ = uc.cache.SetAccess(ctx, userID, access)
		_ = uc.cache.SetRefresh(ctx, userID, refresh)
	}
	return tok, nil
}
