package entity

type OrderItem struct {
	ID                 int64  `json:"id"`
	StockReservationID string `json:"-"`
	OrderID            int64  `json:"order_id"`
	ProductID          int64  `json:"product_id"`
	Quantity           int    `json:"quantity"`
	UnitPrice          int64  `json:"unit_price"`
	CreatedAt          int64  `json:"created_at"`
	UpdatedAt          int64  `json:"updated_at"`
	DeletedAt          int64  `json:"deleted_at"`
}
