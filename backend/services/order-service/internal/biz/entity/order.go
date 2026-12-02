package entity

type Order struct {
	ID             int64  `json:"id"`
	IdempotencyKey string `json:"-"`
	ReservationID  string `json:"-"`
	RequestHash    string `json:"-"`
	UserID         int64  `json:"user_id"`
	Status         string `json:"status"`
	TotalAmount    int64  `json:"total_amount"`
	PayAmount      int64  `json:"pay_amount"`
	ShareToken     string `json:"share_token"`
	PaymentMethod  string `json:"payment_method"`
	EventPublished bool   `json:"event_published"`
	CreatedAt      int64  `json:"created_at"`
	UpdatedAt      int64  `json:"updated_at"`
	DeletedAt      int64  `json:"deleted_at"`
}
