package entity

type ShareRecord struct {
	ID          int64  `json:"id"`
	ShareUserID int64  `json:"share_user_id"`
	ProductID   int64  `json:"product_id"`
	ShareToken  string `json:"share_token"`
	Channel     string `json:"channel"`
	ExpiresAt   int64  `json:"expires_at"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
	DeletedAt   int64  `json:"deleted_at"`
}
