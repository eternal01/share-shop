package usecase

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	pkgauth "share-shop/pkg/auth"
	"share-shop/services/auth-service/internal/biz/entity"
	"share-shop/services/auth-service/internal/biz/repository"
	"share-shop/services/auth-service/internal/data/cache"
	"share-shop/services/auth-service/internal/data/external"
)

// 阶段 5-2：auth-service usecase 集成测试。
//
// 用内存 mock 跑通 WXLogin + Login（bcrypt）+ RefreshToken 轮换路径。

// ---- mocks ----

type mockUserRepo struct {
	mu        sync.Mutex
	byOpen    map[string]*entity.User
	byID      map[int64]*entity.User
	nextID    int64
	ensureErr error
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{byOpen: map[string]*entity.User{}, byID: map[int64]*entity.User{}, nextID: 1}
}

func (r *mockUserRepo) FindByOpenID(ctx context.Context, openid string) (*entity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.byOpen[openid], nil
}
func (r *mockUserRepo) FindByID(ctx context.Context, id int64) (*entity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.byID[id], nil
}
func (r *mockUserRepo) EnsureUserByOpenID(ctx context.Context, openid string) (*entity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.ensureErr != nil {
		return nil, r.ensureErr
	}
	if user := r.byOpen[openid]; user != nil {
		return user, nil
	}
	user := &entity.User{OpenID: openid, Status: "active", ID: r.nextID}
	r.nextID++
	r.byOpen[openid], r.byID[user.ID] = user, user
	return user, nil
}
func (r *mockUserRepo) Save(ctx context.Context, u *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u.ID == 0 {
		u.ID = r.nextID
		r.nextID++
	}
	r.byOpen[u.OpenID] = u
	r.byID[u.ID] = u
	return nil
}

type mockAuthRepo struct {
	mu     sync.Mutex
	tokens map[int64]*entity.AuthToken
}

func newMockAuthRepo() *mockAuthRepo { return &mockAuthRepo{tokens: map[int64]*entity.AuthToken{}} }

func (r *mockAuthRepo) SaveToken(ctx context.Context, t *entity.AuthToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tokens[t.UserID] = t
	return nil
}
func (r *mockAuthRepo) ValidateToken(ctx context.Context, token string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, t := range r.tokens {
		if t.Token == token {
			return true, nil
		}
	}
	return false, nil
}
func (r *mockAuthRepo) FindByUserID(ctx context.Context, userID int64) (*entity.AuthToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.tokens[userID], nil
}

type mockAdminRepo struct {
	mu    sync.Mutex
	byKey map[string]*entity.Admin
}

func newMockAdminRepo() *mockAdminRepo { return &mockAdminRepo{byKey: map[string]*entity.Admin{}} }

func (r *mockAdminRepo) FindByUsername(ctx context.Context, username string) (*entity.Admin, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.byKey[username], nil
}

func newWiredAuthUC() (AuthUseCase, *mockUserRepo, *mockAuthRepo, *mockAdminRepo) {
	ur := newMockUserRepo()
	ar := newMockAuthRepo()
	ad := newMockAdminRepo()
	mgr := pkgauth.NewManager([]byte("test-secret"), "test-iss", time.Hour)
	wx := external.NewWXClient(external.WXConfig{}) // dev 模式
	ac := cache.NewAuthCache(nil, time.Hour)        // nil redis client → noop
	uc := NewAuthUseCase(ur, ar, ad, mgr, wx, ac)
	return uc, ur, ar, ad
}

func TestWXLogin_NewUser_CreatesAndIssues(t *testing.T) {
	uc, ur, ar, _ := newWiredAuthUC()

	tok, err := uc.WXLogin(context.Background(), "mock-code-as-openid")
	if err != nil {
		t.Fatal(err)
	}
	if tok.Token == "" {
		t.Fatal("empty access token")
	}
	if !strings.HasPrefix(tok.RefreshToken, "") || tok.RefreshToken == "" {
		t.Fatal("empty refresh token")
	}
	if len(ur.byOpen) != 1 {
		t.Errorf("expected 1 user created, got %d", len(ur.byOpen))
	}
	if ar.tokens[1] == nil {
		t.Error("expected token saved")
	}
}

func TestWXLogin_ExistingUser_ReusesID(t *testing.T) {
	uc, ur, _, _ := newWiredAuthUC()
	now := time.Now().Unix()
	ur.byOpen["o-existing"] = &entity.User{ID: 99, OpenID: "o-existing", Status: "active", CreatedAt: now}

	tok, err := uc.WXLogin(context.Background(), "o-existing")
	if err != nil {
		t.Fatal(err)
	}
	if tok.UserID != 99 {
		t.Errorf("expected userID=99, got %d", tok.UserID)
	}
}

func TestWXLogin_UserProvisioningFailureDoesNotIssueToken(t *testing.T) {
	uc, users, authRepo, _ := newWiredAuthUC()
	users.ensureErr = errors.New("user-service unavailable")
	if _, err := uc.WXLogin(context.Background(), "openid-failure"); err == nil {
		t.Fatal("expected provisioning error")
	}
	if len(authRepo.tokens) != 0 {
		t.Fatalf("token persisted despite provisioning failure: %+v", authRepo.tokens)
	}
}

func TestWXLogin_EmptyCode(t *testing.T) {
	uc, _, _, _ := newWiredAuthUC()
	_, err := uc.WXLogin(context.Background(), "")
	if err == nil {
		t.Fatal("expected error on empty code")
	}
}

func TestWXLogin_DisabledUser(t *testing.T) {
	uc, ur, _, _ := newWiredAuthUC()
	now := time.Now().Unix()
	ur.byOpen["o-disabled"] = &entity.User{ID: 7, OpenID: "o-disabled", Status: "disabled", CreatedAt: now}

	_, err := uc.WXLogin(context.Background(), "o-disabled")
	if err == nil {
		t.Fatal("expected forbidden error")
	}
}

func TestLogin_BcryptSuccess(t *testing.T) {
	uc, _, _, ad := newWiredAuthUC()
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret-pwd"), bcrypt.MinCost)
	ad.byKey["admin"] = &entity.Admin{ID: 1, Username: "admin", PasswordHash: string(hash), Role: "admin", Status: "active"}

	tok, err := uc.Login(context.Background(), "admin", "secret-pwd")
	if err != nil {
		t.Fatal(err)
	}
	if tok.Token == "" {
		t.Fatal("empty token")
	}
}

func TestLogin_BcryptWrongPassword(t *testing.T) {
	uc, _, _, ad := newWiredAuthUC()
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)
	ad.byKey["admin"] = &entity.Admin{ID: 1, Username: "admin", PasswordHash: string(hash), Role: "admin"}

	_, err := uc.Login(context.Background(), "admin", "wrong")
	if err == nil {
		t.Fatal("expected invalid password error")
	}
}

func TestLogin_UnknownUser(t *testing.T) {
	uc, _, _, _ := newWiredAuthUC()
	_, err := uc.Login(context.Background(), "ghost", "anything")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRefreshToken_Success(t *testing.T) {
	uc, _, _, _ := newWiredAuthUC()
	// 先登录拿一对 token
	first, err := uc.WXLogin(context.Background(), "code-r1")
	if err != nil {
		t.Fatal(err)
	}
	second, err := uc.RefreshToken(context.Background(), first.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if second.Token == first.Token {
		t.Error("expected rotated access token")
	}
	if second.RefreshToken == first.RefreshToken {
		t.Error("expected rotated refresh token")
	}
}

func TestRefreshToken_Empty(t *testing.T) {
	uc, _, _, _ := newWiredAuthUC()
	_, err := uc.RefreshToken(context.Background(), "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateToken_OK(t *testing.T) {
	uc, _, _, _ := newWiredAuthUC()
	tok, _ := uc.WXLogin(context.Background(), "code-v1")
	ok, err := uc.ValidateToken(context.Background(), tok.Token)
	if err != nil || !ok {
		t.Errorf("ok=%v err=%v", ok, err)
	}
}

func TestValidateToken_Empty(t *testing.T) {
	uc, _, _, _ := newWiredAuthUC()
	_, err := uc.ValidateToken(context.Background(), "")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateToken_BadSig(t *testing.T) {
	uc, _, _, _ := newWiredAuthUC()
	_, err := uc.ValidateToken(context.Background(), "garbage.not.a.jwt")
	if err == nil {
		t.Fatal("expected error")
	}
	// 与 errors.Is 链无关，至少是 non-nil error
	if errors.Is(err, errors.New("")) {
		t.Fatal("placeholder check")
	}
}

// 防止 import 删除告警
var _ repository.UserRepository = (*mockUserRepo)(nil)
var _ repository.AuthRepository = (*mockAuthRepo)(nil)
var _ repository.AdminRepository = (*mockAdminRepo)(nil)
