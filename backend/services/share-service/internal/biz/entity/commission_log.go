package entity

type CommissionLog struct {
	ID                int64  `json:"id"`
	OrderID           int64  `json:"order_id"`
	BeneficiaryUserID int64  `json:"beneficiary_user_id"`
	Level             int    `json:"level"`
	Amount            int64  `json:"amount"`
	Currency          string `json:"currency"`
	Status            string `json:"status"`
	CreatedAt         int64  `json:"created_at"`
	UpdatedAt         int64  `json:"updated_at"`
	DeletedAt         int64  `json:"deleted_at"`
}
