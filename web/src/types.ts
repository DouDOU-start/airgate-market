export interface User {
  sub: string;
  email: string;
  name: string;
  role: 'admin' | 'user';
  balance: string;
}

export interface PaymentMethod {
	key: string;
	label: string;
	icon: string;
	description: string;
}

export interface PaymentMethods {
	methods: PaymentMethod[];
	configured: boolean;
}

export interface PaymentOrder {
	out_trade_no: string;
	method: string;
	provider_id: string;
	amount: number;
	status: 'pending' | 'paid' | 'expired';
	subject: string;
	payment_url?: string;
	qr_code_content?: string;
	paid_at?: string;
	expires_at: string;
	created_at: string;
	updated_at: string;
}

export interface PaymentOrderPage {
	list: PaymentOrder[];
	total: number;
}

export interface BalanceLog {
	id: number;
	action: 'add' | 'subtract' | 'set';
	amount: string;
	before_balance: string;
	after_balance: string;
	remark: string;
	created_at: string;
}

export interface BalanceLogPage {
	list: BalanceLog[];
	total: number;
	page: number;
	page_size: number;
}

export interface SiteSettings {
  site_name: string;
  site_subtitle: string;
  site_logo: string;
  /** 侧栏跳转 Core 的入口文案，空则使用默认「AI 中转站」 */
  core_portal_label?: string;
  recharge_notices: string[];
  /** Core 门户地址（只读，来自服务端配置 authorize_url） */
  core_portal_url?: string;
  updated_at?: string;
}

export interface Category {
  id: number;
  name: string;
  enabled: boolean;
  sort_order: number;
  product_count: number;
  created_at: string;
  updated_at: string;
}

export interface Product {
  id: number;
  slug: string;
  name: string;
  category_id?: number;
  category: string;
  description: string;
  image_url: string;
  price: string;
  enabled: boolean;
  sort_order: number;
  stock: number;
  created_at: string;
  updated_at: string;
}

export interface Order {
  id: number;
  order_no: string;
  user_email?: string;
  product_id: number;
  product_name: string;
  unit_price: string;
  quantity: number;
  amount: string;
  status: 'reserved' | 'paid' | 'delivered' | 'cancelled' | 'refunded';
  failure_reason?: string;
  created_at: string;
  delivered_at?: string;
}

export interface OrderPage {
  items: Order[];
  total: number;
  limit: number;
  offset: number;
}

export interface AdminOrderPage {
  items: Order[];
  total: number;
  limit: number;
  offset: number;
}

export interface Delivery {
  order: Order;
  order_no?: string;
  items: Array<{ id: number; payload: string }>;
}

export type InventoryStatus = 'available' | 'reserved' | 'sold';
export type InventoryFilter = 'all' | InventoryStatus;

export interface AdminInventoryItem {
  id: number;
  payload: string;
  status: InventoryStatus;
  order_id?: number;
  order_no?: string;
  reserved_until?: string;
  created_at: string;
  sold_at?: string;
}

export interface AdminInventoryPage {
  items: AdminInventoryItem[];
  total: number;
  limit: number;
  offset: number;
  counts: Record<InventoryStatus, number>;
}
