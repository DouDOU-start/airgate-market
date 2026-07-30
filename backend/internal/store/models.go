package store

import "time"

// Session 是 Market 自身的服务端会话，Core access token 仅以密文保存。
type Session struct {
	ID             int64
	TokenHash      string
	UserSub        string
	Email          string
	Name           string
	Role           string
	AccessTokenEnc string
	ExpiresAt      time.Time
	CreatedAt      time.Time
}

// Product 是对外销售的商品。
type Product struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	PriceUnits  int64     `json:"-"`
	Price       string    `json:"price"`
	Enabled     bool      `json:"enabled"`
	SortOrder   int       `json:"sort_order"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ProductMutation 是商品的可写字段集合。
type ProductMutation struct {
	Slug        string
	Name        string
	Description string
	PriceUnits  int64
	Enabled     bool
	SortOrder   int
}

// Order 是订单及其支付、发货状态。
type Order struct {
	ID             int64      `json:"id"`
	OrderNo        string     `json:"order_no"`
	UserSub        string     `json:"-"`
	UserEmail      string     `json:"user_email,omitempty"`
	ProductID      int64      `json:"product_id"`
	ProductName    string     `json:"product_name"`
	UnitPriceUnits int64      `json:"-"`
	UnitPrice      string     `json:"unit_price"`
	Quantity       int        `json:"quantity"`
	AmountUnits    int64      `json:"-"`
	Amount         string     `json:"amount"`
	Status         string     `json:"status"`
	CoreDebitID    string     `json:"core_debit_id,omitempty"`
	CoreRefundID   string     `json:"core_refund_id,omitempty"`
	FailureReason  string     `json:"failure_reason,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	PaidAt         *time.Time `json:"paid_at,omitempty"`
	DeliveredAt    *time.Time `json:"delivered_at,omitempty"`
	CancelledAt    *time.Time `json:"cancelled_at,omitempty"`
	RefundedAt     *time.Time `json:"refunded_at,omitempty"`
}

// DeliveryItem 是订单交付内容。Payload 只会返回给订单本人或管理员。
type DeliveryItem struct {
	ID      int64  `json:"id"`
	Payload string `json:"payload"`
}
