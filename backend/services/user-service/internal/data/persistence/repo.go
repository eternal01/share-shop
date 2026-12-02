// Package persistence 是 user-service 的仓储实现。
//
// 阶段 3 批次 3：
//   - 构造函数统一接 *db.ServicePersistence（DB + Queries 双绑）。
//   - UserRepo / DistributionRepo / WalletRepo 走命名 SQL。
//   - 引入 WalletTransactionRepo。
//
// 阶段 7-4：
//   - UserRepo.mobile 走 AES-GCM 落库（透明 codec：写时 EncryptOrNoop，读时 DecryptOrNoop）。
//   - box 为 nil 或 no-op 模式时，原样落明文（dev/test 友好）。
package persistence

import (
	"context"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"share-shop/pkg/cryptox"
	"share-shop/pkg/db"
	"share-shop/services/user-service/internal/biz/entity"
)

// userPO 描述 users 表。
type userPO struct {
	ID           int64  `gorm:"column:id;primaryKey;autoIncrement"`
	OpenID       string `gorm:"column:openid;size:64;uniqueIndex"`
	Mobile       string `gorm:"column:mobile;size:32"`
	Nickname     string `gorm:"column:nickname;size:64"`
	ParentID     int64  `gorm:"column:parent_id;default:0;index"`
	Level        int    `gorm:"column:level;default:0"`
	ReferralCode string `gorm:"column:referral_code;size:32;uniqueIndex"`
	Status       string `gorm:"column:status;size:16;default:active"`
	CreatedAt    int64  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    int64  `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt    int64  `gorm:"column:deleted_at;default:0"`
}

func (userPO) TableName() string { return "users" }

// FindByOpenID 按微信 OpenID 查找业务用户。
func (r *UserRepo) FindByOpenID(ctx context.Context, openid string) (*entity.User, error) {
	openid = strings.TrimSpace(openid)
	if openid == "" {
		return nil, nil
	}
	var po userPO
	if err := r.db.WithContext(ctx).Where("openid = ?").Take(&po).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return po.toEntity(), nil
}

// CreateUserGraph 在单个事务内创建用户、完整分销路径和钱包。
func (r *UserRepo) CreateUserGraph(ctx context.Context, u *entity.User, parentPath string) error {
	if u == nil {
		return gorm.ErrInvalidData
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		po := &userPO{
			OpenID: u.OpenID, Mobile: r.encryptMobile(u.Mobile), Nickname: u.Nickname,
			ParentID: u.ParentID, Level: u.Level, ReferralCode: u.ReferralCode,
			Status: u.Status, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt,
		}
		if err := tx.Create(po).Error; err != nil {
			return err
		}
		u.ID = po.ID
		if parentPath == "" && u.ParentID > 0 {
			parentPath = strconv.FormatInt(u.ParentID, 10)
		}
		path := strconv.FormatInt(u.ID, 10)
		if parentPath != "" {
			path = parentPath + "/" + path
		}
		if err := tx.Exec(
			"INSERT INTO user_distributions (user_id, referrer_id, level, path, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
			u.ID, u.ParentID, u.Level, path, u.CreatedAt, u.UpdatedAt,
		).Error; err != nil {
			return err
		}
		return tx.Exec(
			"INSERT IGNORE INTO user_wallets (user_id, points, balance, currency, created_at, updated_at) VALUES (?, 0, 0, 'CNY', ?, ?)",
			u.ID, u.CreatedAt, u.UpdatedAt,
		).Error
	})
}

func (p *userPO) toEntity() *entity.User {
	return &entity.User{
		ID:           p.ID,
		OpenID:       p.OpenID,
		Mobile:       p.Mobile,
		Nickname:     p.Nickname,
		ParentID:     p.ParentID,
		Level:        p.Level,
		ReferralCode: p.ReferralCode,
		Status:       p.Status,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
		DeletedAt:    p.DeletedAt,
	}
}

// UserRepo 实现 biz/repository.UserRepository。
type UserRepo struct {
	db      *gorm.DB
	queries map[string]string
	box     *cryptox.Box // 阶段 7-4：mobile 字段透明加解密；nil = noop（明文）
}

// NewUserRepo 构造 UserRepo（不加密）。
func NewUserRepo(p *db.ServicePersistence) *UserRepo {
	return &UserRepo{db: p.DB, queries: p.Queries}
}

// NewUserRepoWithCryptox 阶段 7-4：注入 cryptox.Box，对 mobile 字段透明加解密。
func NewUserRepoWithCryptox(p *db.ServicePersistence, box *cryptox.Box) *UserRepo {
	return &UserRepo{db: p.DB, queries: p.Queries, box: box}
}

// Create 写入用户。
func (r *UserRepo) Create(ctx context.Context, u *entity.User) error {
	if u == nil {
		return nil
	}
	po := &userPO{
		OpenID:       u.OpenID,
		Mobile:       r.encryptMobile(u.Mobile),
		Nickname:     u.Nickname,
		ParentID:     u.ParentID,
		Level:        u.Level,
		ReferralCode: u.ReferralCode,
		Status:       u.Status,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	}
	if err := r.db.WithContext(ctx).Create(po).Error; err != nil {
		return err
	}
	u.ID = po.ID
	return nil
}

// Update 更新用户。
func (r *UserRepo) Update(ctx context.Context, u *entity.User) error {
	if u == nil || u.ID == 0 {
		return nil
	}
	q, ok := r.queries["user.update"]
	if !ok {
		return nil
	}
	mobile := r.encryptMobile(u.Mobile)
	return r.db.WithContext(ctx).Exec(q,
		mobile, u.Nickname, u.ParentID, u.Level, u.ReferralCode, u.Status, u.UpdatedAt, u.ID,
	).Error
}

// encryptMobile / decryptMobile 阶段 7-4：box 为 nil 或 no-op 时返回原值（dev 友好）。
func (r *UserRepo) encryptMobile(s string) string {
	if r.box == nil {
		return s
	}
	return r.box.EncryptOrNoop(s)
}

func (r *UserRepo) decryptMobile(s string) string {
	if r.box == nil {
		return s
	}
	return r.box.DecryptOrNoop(s)
}

// Delete 按 id 删用户。
func (r *UserRepo) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return nil
	}
	q, ok := r.queries["user.delete"]
	if !ok {
		return nil
	}
	return r.db.WithContext(ctx).Exec(q, id).Error
}

// GetByID 按 id 查用户。
func (r *UserRepo) GetByID(ctx context.Context, id int64) (*entity.User, error) {
	if id == 0 {
		return nil, nil
	}
	q, ok := r.queries["user.get_by_id"]
	if !ok {
		return nil, nil
	}
	var po userPO
	if err := r.db.WithContext(ctx).Raw(q, id).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	u := po.toEntity()
	u.Mobile = r.decryptMobile(po.Mobile)
	return u, nil
}

// List 分页查用户。
func (r *UserRepo) List(ctx context.Context, offset, limit int) ([]*entity.User, error) {
	items, _, err := r.ListWithFilter(ctx, "", offset, limit)
	return items, err
}

// ListWithFilter 阶段 4-4：keyword 模糊匹配 nickname / mobile + created_at DESC 排序 + total。
//
// keyword 为空时退化为无 WHERE；limit<=0 默认 20，offset<0 强制 0。
func (r *UserRepo) ListWithFilter(ctx context.Context, keyword string, offset, limit int) ([]*entity.User, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	keyword = strings.TrimSpace(keyword)

	listQ, ok := r.queries["user.list"]
	if !ok {
		return nil, 0, nil
	}
	var pos []userPO
	if err := r.db.WithContext(ctx).Raw(listQ, keyword, keyword, keyword, limit, offset).Scan(&pos).Error; err != nil {
		return nil, 0, err
	}
	out := make([]*entity.User, 0, len(pos))
	for i := range pos {
		u := pos[i].toEntity()
		u.Mobile = r.decryptMobile(pos[i].Mobile)
		out = append(out, u)
	}

	// total：与 list 同口径的 COUNT。
	countQ, ok := r.queries["user.count"]
	if !ok {
		return out, int64(len(out)), nil
	}
	var total int64
	if err := r.db.WithContext(ctx).Raw(countQ, keyword, keyword, keyword).Scan(&total).Error; err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// FindByReferralCode 按推荐码查用户。
func (r *UserRepo) FindByReferralCode(ctx context.Context, code string) (*entity.User, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, nil
	}
	const q = "SELECT id, openid, mobile, nickname, parent_id, level, referral_code, status, created_at, updated_at, deleted_at FROM users WHERE referral_code = ? LIMIT 1"
	var po userPO
	if err := r.db.WithContext(ctx).Raw(q, code).Scan(&po).Error; err != nil {
		return nil, err
	}
	if po.ID == 0 {
		return nil, nil
	}
	u := po.toEntity()
	u.Mobile = r.decryptMobile(po.Mobile)
	return u, nil
}
