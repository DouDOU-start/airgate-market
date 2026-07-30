import type { Delivery, Order, Product, User } from './types';

export class ApiError extends Error {
  status: number;
  code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    credentials: 'include',
    ...init,
    headers: {
      ...(init?.body ? { 'Content-Type': 'application/json' } : {}),
      ...init?.headers,
    },
  });
  if (!response.ok) {
    const payload = (await response.json().catch(() => ({}))) as {
      error?: string;
      message?: string;
    };
    throw new ApiError(
      response.status,
      payload.error ?? 'request_failed',
      payload.message ?? `请求失败（${response.status}）`,
    );
  }
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

export const api = {
  products: () => request<Product[]>('/api/v1/products'),
  me: () => request<User>('/api/v1/auth/me'),
  logout: () => request<void>('/api/v1/auth/logout', { method: 'POST' }),
  orders: () => request<Order[]>('/api/v1/orders'),
  createOrder: (productId: number, quantity: number) =>
    request<Order>('/api/v1/orders', {
      method: 'POST',
      body: JSON.stringify({ product_id: productId, quantity }),
    }),
  delivery: (orderId: number) => request<Delivery>(`/api/v1/orders/${orderId}/delivery`),
  adminProducts: () => request<Product[]>('/api/v1/admin/products'),
  createProduct: (data: ProductForm) =>
    request<Product>('/api/v1/admin/products', { method: 'POST', body: JSON.stringify(data) }),
  updateProduct: (id: number, data: ProductForm) =>
    request<Product>(`/api/v1/admin/products/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  disableProduct: (id: number) =>
    request<void>(`/api/v1/admin/products/${id}`, { method: 'DELETE' }),
  importInventory: (id: number, items: string[]) =>
    request<{ imported: number }>(`/api/v1/admin/products/${id}/inventory`, {
      method: 'POST',
      body: JSON.stringify({ items }),
    }),
  adminOrders: () => request<Order[]>('/api/v1/admin/orders'),
};

export interface ProductForm {
  slug: string;
  name: string;
  description: string;
  price: string;
  enabled: boolean;
  sort_order: number;
}

