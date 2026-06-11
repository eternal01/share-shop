package entity

// WalletTransaction 钱包流水：每一次余额/积分变动都留痕。
//
// 阶段 3 批次 3 引入。
//   - Type: credit / debit
//   - BizType: order_commission / order_refund / manual_adjust 等
//   - BizID: 业务侧 ID（如 order_id、commission_log_id）
type WalletTransaction struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Amount    int64  `json:"amount"`   // 正数；扣减在 biz 校验负数
	Type      string `json:"type"`     // credit / debit
	BizType   string `json:"biz_type"` // 业务类型
	BizID     int64  `json:"biz_id"`   // 业务 ID
	Currency  string `json:"currency"` // CNY / POINT
	Remark    string `json:"remark"`   // 备注
	CreatedAt int64  `json:"created_at"`
}
