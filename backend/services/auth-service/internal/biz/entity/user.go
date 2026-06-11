package entity

type User struct {
	ID           int64  `json:"id"`
	OpenID       string `json:"openid"`
	Mobile       string `json:"mobile"`
	Nickname     string `json:"nickname"`
	ParentID     int64  `json:"parent_id"`
	Level        int    `json:"level"`
	ReferralCode string `json:"referral_code"`
	Status       string `json:"status"`
	CreatedAt    int64  `json:"created_at"`
	UpdatedAt    int64  `json:"updated_at"`
	DeletedAt    int64  `json:"deleted_at"`
}
