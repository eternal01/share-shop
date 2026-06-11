package entity

type UserDistribution struct {
	ID         int64  `json:"id"`
	UserID     int64  `json:"user_id"`
	ReferrerID int64  `json:"referrer_id"`
	Level      int    `json:"level"`
	Path       string `json:"path"`
	CreatedAt  int64  `json:"created_at"`
	UpdatedAt  int64  `json:"updated_at"`
	DeletedAt  int64  `json:"deleted_at"`
}
