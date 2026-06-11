package entity

type Recommendation struct {
	ID        int64  `json:"id"`
	ProductID int64  `json:"product_id"`
	Score     int    `json:"score"`
	Reason    string `json:"reason"`
	Type      string `json:"type"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
	DeletedAt int64  `json:"deleted_at"`
}
