package store

import "time"

// SiteSettings 是商城公开品牌与页面元信息配置。
type SiteSettings struct {
	SiteName        string    `json:"site_name"`
	SiteSubtitle    string    `json:"site_subtitle"`
	SiteLogo        string    `json:"site_logo"`
	CorePortalLabel string    `json:"core_portal_label"`
	RechargeNotices []string  `json:"recharge_notices"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Category 是统一维护的商品分类。
type Category struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Enabled      bool      `json:"enabled"`
	SortOrder    int       `json:"sort_order"`
	ProductCount int       `json:"product_count"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// CategoryMutation 是商品分类的可写字段。
type CategoryMutation struct {
	Name      string
	Enabled   bool
	SortOrder int
}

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
	CategoryID  *int64    `json:"category_id,omitempty"`
	Category    string    `json:"category"`
	Description string    `json:"description"`
	ImageURL    string    `json:"image_url"`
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
	CategoryID  *int64
	Description string
	ImageURL    string
	PriceUnits  int64
	Enabled     bool
	SortOrder   int
}

// InventoryItem 是库存明细；PayloadEnc 始终为数据库中的密文。
type InventoryItem struct {
	ID            int64
	ProductID     int64
	PayloadEnc    string
	Status        string
	OrderID       *int64
	OrderNo       string
	ReservedUntil *time.Time
	CreatedAt     time.Time
	SoldAt        *time.Time
}

// InventoryCounts 是商品各状态库存数量。
type InventoryCounts struct {
	Available int64 `json:"available"`
	Reserved  int64 `json:"reserved"`
	Sold      int64 `json:"sold"`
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
