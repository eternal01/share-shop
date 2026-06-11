package entity

type UserWallet struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Points    int64  `json:"points"`
	Balance   int64  `json:"balance"`
	Currency  string `json:"currency"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
	DeletedAt int64  `json:"deleted_at"`
}
