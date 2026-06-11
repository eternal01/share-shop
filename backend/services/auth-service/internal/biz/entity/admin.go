package entity

// Admin 描述后台管理员账号。
//
// 阶段 3 批次 2 引入：Login(username, password) 走 bcrypt 校验。
// password_hash 用 bcrypt.DefaultCost 生成的 60 字节字符串。
type Admin struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"password_hash"`
	Role         string `json:"role"`   // "admin" / "merchant" / "operator"
	Status       string `json:"status"` // "active" / "disabled"
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
	DeletedAt    int64  `json:"deleted_at"`
}
