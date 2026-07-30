export interface User {
  sub: string;
  email: string;
  name: string;
  role: 'admin' | 'user';
  balance: string;
}

export interface Product {
  id: number;
  slug: string;
  name: string;
  description: string;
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

export interface Delivery {
  order_no: string;
  items: Array<{ id: number; payload: string }>;
}

