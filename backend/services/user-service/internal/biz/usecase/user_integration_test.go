package usecase

import (
	"context"
	"strings"
	"sync"
	"testing"

	"share-shop/services/user-service/internal/biz/entity"
	"share-shop/services/user-service/internal/biz/repository"
)

// 阶段 5-2：user-service usecase 集成测试。
//
// 重点覆盖三级分销的 level / path 计算。

// ---- mocks ----

type mockUserRepo struct {
	mu     sync.Mutex
	byID   map[int64]*entity.User
	nextID int64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{byID: map[int64]*entity.User{}, nextID: 1}
}

func (r *mockUserRepo) FindByOpenID(_ context.Context, openid string) (*entity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, user := range r.byID {
		if user.OpenID == openid {
			return user, nil
		}
	}
	return nil, nil
}

func (r *mockUserRepo) Create(ctx context.Context, u *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if u.ID == 0 {
		u.ID = r.nextID
		r.nextID++
	}
	r.byID[u.ID] = u
	return nil
}
func (r *mockUserRepo) Update(ctx context.Context, u *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byID[u.ID] = u
	return nil
}
func (r *mockUserRepo) Delete(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byID, id)
	return nil
}
func (r *mockUserRepo) GetByID(ctx context.Context, id int64) (*entity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.byID[id], nil
}
func (r *mockUserRepo) List(ctx context.Context, offset, limit int) ([]*entity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*entity.User, 0, len(r.byID))
	for _, u := range r.byID {
		out = append(out, u)
	}
	return out, nil
}
func (r *mockUserRepo) ListWithFilter(ctx context.Context, keyword string, offset, limit int) ([]*entity.User, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*entity.User, 0)
	for _, u := range r.byID {
		if keyword == "" || strings.Contains(u.Nickname, keyword) || strings.Contains(u.Mobile, keyword) {
			out = append(out, u)
		}
	}
	return out, int64(len(out)), nil
}
func (r *mockUserRepo) FindByReferralCode(ctx context.Context, code string) (*entity.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.byID {
		if u.ReferralCode == code {
			return u, nil
		}
	}
	return nil, nil
}

type mockDistRepo struct {
	mu  sync.Mutex
	all map[int64][]*entity.UserDistribution
}

func newMockDistRepo() *mockDistRepo {
	return &mockDistRepo{all: map[int64][]*entity.UserDistribution{}}
}

func (r *mockDistRepo) GetByUserID(ctx context.Context, userID int64) ([]*entity.UserDistribution, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*entity.UserDistribution, 0)
	for _, d := range r.all[userID] {
		out = append(out, d)
	}
	return out, nil
}
func (r *mockDistRepo) GetAncestors(ctx context.Context, userID int64) ([]*entity.UserDistribution, error) {
	return nil, nil
}
func (r *mockDistRepo) Create(ctx context.Context, d *entity.UserDistribution) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.all[d.UserID] = append(r.all[d.UserID], d)
	return nil
}

type mockWalletRepo struct {
	mu      sync.Mutex
	wallets map[int64]*entity.UserWallet
}

func newMockWalletRepo() *mockWalletRepo {
	return &mockWalletRepo{wallets: map[int64]*entity.UserWallet{}}
}

func (r *mockWalletRepo) GetByUserID(ctx context.Context, userID int64) (*entity.UserWallet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.wallets[userID], nil
}
func (r *mockWalletRepo) EnsureExists(ctx context.Context, userID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.wallets[userID]; !ok {
		r.wallets[userID] = &entity.UserWallet{UserID: userID, Currency: "CNY"}
	}
	return nil
}
func (r *mockWalletRepo) IncBalance(ctx context.Context, userID int64, amount int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	w := r.wallets[userID]
	if w == nil {
		w = &entity.UserWallet{UserID: userID, Currency: "CNY"}
		r.wallets[userID] = w
	}
	w.Balance += amount
	return nil
}

type mockWalletTxRepo struct{}

func (r *mockWalletTxRepo) Create(ctx context.Context, t *entity.WalletTransaction) error { return nil }

func newWiredUC() (UserUseCase, *mockUserRepo, *mockDistRepo, *mockWalletRepo) {
	ur := newMockUserRepo()
	dr := newMockDistRepo()
	wr := newMockWalletRepo()
	uc := NewUserUseCase(ur, dr, wr, &mockWalletTxRepo{})
	return uc, ur, dr, wr
}

func TestEnsureUserByOpenID_DoesNotRecreateDeletedIdentity(t *testing.T) {
	uc, users, _, wallets := newWiredUC()
	users.byID[44] = &entity.User{ID: 44, OpenID: "deleted-openid", Status: "active", DeletedAt: 123}
	user, err := uc.EnsureUserByOpenID(context.Background(), "deleted-openid")
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != 44 || user.Status != "disabled" || user.DeletedAt == 0 {
		t.Fatalf("deleted user was not rejected safely: %+v", user)
	}
	if len(users.byID) != 1 || len(wallets.wallets) != 0 {
		t.Fatalf("deleted identity was recreated or provisioned: users=%d wallets=%d", len(users.byID), len(wallets.wallets))
	}
}

func TestEnsureUserByOpenID_IsIdempotentAndCreatesWallet(t *testing.T) {
	uc, users, _, wallets := newWiredUC()
	first, err := uc.EnsureUserByOpenID(context.Background(), "wx-openid")
	if err != nil {
		t.Fatal(err)
	}
	second, err := uc.EnsureUserByOpenID(context.Background(), "wx-openid")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == 0 || second.ID != first.ID {
		t.Fatalf("expected same nonzero user id, got first=%d second=%d", first.ID, second.ID)
	}
	if len(users.byID) != 1 || wallets.wallets[first.ID] == nil {
		t.Fatalf("expected one business user and initialized wallet; users=%d wallet=%+v", len(users.byID), wallets.wallets[first.ID])
	}
}

func TestCreateUser_NoParent_Level0(t *testing.T) {
	uc, ur, _, wr := newWiredUC()
	u := &entity.User{OpenID: "o-root", Nickname: "root"}
	if err := uc.CreateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if u.Level != 0 {
		t.Errorf("level=%d", u.Level)
	}
	if wr.wallets[u.ID] == nil {
		t.Error("wallet not created")
	}
	if len(ur.byID) != 1 {
		t.Errorf("user count=%d", len(ur.byID))
	}
}

func TestCreateUser_WithParent_Level1(t *testing.T) {
	uc, _, dr, _ := newWiredUC()
	parent := &entity.User{OpenID: "o-p", Nickname: "parent"}
	if err := uc.CreateUser(context.Background(), parent); err != nil {
		t.Fatal(err)
	}
	// 给 parent 装一个 distribution 记录（level=1）
	dist := &entity.UserDistribution{UserID: parent.ID, Level: 1, Path: "1"}
	_ = dr.Create(context.Background(), dist)

	child := &entity.User{OpenID: "o-c", Nickname: "child", ParentID: parent.ID}
	if err := uc.CreateUser(context.Background(), child); err != nil {
		t.Fatal(err)
	}
	if child.Level != 2 {
		t.Errorf("level=%d want 2", child.Level)
	}
	// distribution 节点必须写入
	dist2, _ := dr.GetByUserID(context.Background(), child.ID)
	if len(dist2) == 0 {
		t.Fatal("no distribution created")
	}
	if !strings.Contains(dist2[0].Path, "/") {
		t.Errorf("path=%q want hierarchical", dist2[0].Path)
	}
}

func TestCreateUser_LevelCap3(t *testing.T) {
	uc, _, dr, _ := newWiredUC()
	parent := &entity.User{OpenID: "o-deep", Nickname: "deep"}
	if err := uc.CreateUser(context.Background(), parent); err != nil {
		t.Fatal(err)
	}
	// 模拟 parent 已经 level=3
	_ = dr.Create(context.Background(), &entity.UserDistribution{UserID: parent.ID, Level: 3, Path: "x"})

	child := &entity.User{OpenID: "o-child", Nickname: "child", ParentID: parent.ID}
	if err := uc.CreateUser(context.Background(), child); err != nil {
		t.Fatal(err)
	}
	if child.Level != 3 {
		t.Errorf("level=%d want 3 (capped)", child.Level)
	}
}

func TestListUsersWithFilter_KeywordMatch(t *testing.T) {
	uc, _, _, _ := newWiredUC()
	_ = uc.CreateUser(context.Background(), &entity.User{OpenID: "1", Nickname: "alice"})
	_ = uc.CreateUser(context.Background(), &entity.User{OpenID: "2", Nickname: "bob"})
	_ = uc.CreateUser(context.Background(), &entity.User{OpenID: "3", Mobile: "13800138000"})

	// 关键字命中 nickname
	users, total, err := uc.ListUsersWithFilter(context.Background(), "ali", 0, 10)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 {
		t.Errorf("total=%d", total)
	}
	if len(users) != 1 || users[0].Nickname != "alice" {
		t.Errorf("filter failed: %+v", users)
	}

	// 关键字命中 mobile
	users, total, _ = uc.ListUsersWithFilter(context.Background(), "13800", 0, 10)
	if total != 1 {
		t.Errorf("total=%d", total)
	}
	if len(users) != 1 {
		t.Errorf("mobile filter failed")
	}
}

func TestIncWallet_CreditThenDebit(t *testing.T) {
	uc, _, _, wr := newWiredUC()
	u := &entity.User{OpenID: "w"}
	if err := uc.CreateUser(context.Background(), u); err != nil {
		t.Fatal(err)
	}
	if err := uc.IncWallet(context.Background(), u.ID, 1000, "commission", 1, "test"); err != nil {
		t.Fatal(err)
	}
	if wr.wallets[u.ID].Balance != 1000 {
		t.Errorf("balance=%d", wr.wallets[u.ID].Balance)
	}
	if err := uc.IncWallet(context.Background(), u.ID, -300, "withdraw", 2, "test"); err != nil {
		t.Fatal(err)
	}
	if wr.wallets[u.ID].Balance != 700 {
		t.Errorf("balance=%d", wr.wallets[u.ID].Balance)
	}
}

// 防止 import 删除告警
var _ repository.UserRepository = (*mockUserRepo)(nil)
var _ repository.DistributionRepository = (*mockDistRepo)(nil)
var _ repository.WalletRepository = (*mockWalletRepo)(nil)
var _ repository.WalletTransactionRepository = (*mockWalletTxRepo)(nil)
