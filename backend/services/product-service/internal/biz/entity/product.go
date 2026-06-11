package entity

type Product struct {
	ID          int64  `json:"id"`
	MerchantID  int64  `json:"merchant_id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	SKU         string `json:"sku"`
	Price       int64  `json:"price"`
	Stock       int64  `json:"stock"`
	Status      string `json:"status"`
	Image       string `json:"image"`
	Description string `json:"description"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
	DeletedAt   int64  `json:"deleted_at"`
}
