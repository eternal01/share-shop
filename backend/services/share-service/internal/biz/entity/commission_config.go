package entity

type CommissionConfig struct {
	ID           int64   `json:"id"`
	Level        int     `json:"level"`
	Ratio        float32 `json:"ratio"`
	CurrencyType string  `json:"currency_type"`
	Status       string  `json:"status"`
	CreatedAt    int64   `json:"created_at"`
	UpdatedAt    int64   `json:"updated_at"`
	DeletedAt    int64   `json:"deleted_at"`
}
