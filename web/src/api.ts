import type { AdminInventoryPage, AdminOrderPage, BalanceLogPage, Category, Delivery, InventoryFilter, Order, OrderPage, PaymentMethods, PaymentOrder, PaymentOrderPage, Product, SiteSettings, User } from './types';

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
  const isFormData = typeof FormData !== 'undefined' && init?.body instanceof FormData;
  const response = await fetch(path, {
    credentials: 'include',
    ...init,
    headers: {
      ...(init?.body && !isFormData ? { 'Content-Type': 'application/json' } : {}),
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
  siteSettings: () => request<SiteSettings>('/api/v1/site-settings'),
  categories: () => request<Category[]>('/api/v1/categories'),
  products: () => request<Product[]>('/api/v1/products'),
  me: () => request<User>('/api/v1/auth/me'),
  logout: () => request<void>('/api/v1/auth/logout', { method: 'POST' }),
  walletHistory: (page = 1, pageSize = 20) => {
    const query = new URLSearchParams({ page: String(page), page_size: String(pageSize) });
    return request<BalanceLogPage>(`/api/v1/wallet/history?${query}`);
  },
  paymentMethods: () => request<PaymentMethods>('/api/v1/payment/methods'),
  createPaymentOrder: (amount: number, method: string) =>
    request<PaymentOrder>('/api/v1/payment/orders', {
      method: 'POST',
      body: JSON.stringify({ amount, method, subject: '账户充值' }),
    }),
  paymentOrder: (outTradeNo: string) =>
    request<PaymentOrder>(`/api/v1/payment/orders/${encodeURIComponent(outTradeNo)}`),
  paymentOrders: (page = 1, pageSize = 20) => {
    const query = new URLSearchParams({ page: String(page), page_size: String(pageSize) });
    return request<PaymentOrderPage>(`/api/v1/payment/orders?${query}`);
  },
  orders: (limit = 20, offset = 0, q = '') => {
    const query = new URLSearchParams({ limit: String(limit), offset: String(offset) });
    if (q.trim()) query.set('q', q.trim());
    return request<OrderPage>(`/api/v1/orders?${query}`);
  },
  createOrder: (productId: number, quantity: number) =>
    request<Order>('/api/v1/orders', {
      method: 'POST',
      body: JSON.stringify({ product_id: productId, quantity }),
    }),
  delivery: (orderId: number) => request<Delivery>(`/api/v1/orders/${orderId}/delivery`),
  adminDelivery: (orderId: number) => request<Delivery>(`/api/v1/admin/orders/${orderId}/delivery`),
  adminProducts: () => request<Product[]>('/api/v1/admin/products'),
  adminCategories: () => request<Category[]>('/api/v1/admin/categories'),
  createCategory: (data: CategoryForm) =>
    request<Category>('/api/v1/admin/categories', { method: 'POST', body: JSON.stringify(data) }),
  updateCategory: (id: number, data: CategoryForm) =>
    request<Category>(`/api/v1/admin/categories/${id}`, { method: 'PUT', body: JSON.stringify(data) }),
  deleteCategory: (id: number) => request<void>(`/api/v1/admin/categories/${id}`, { method: 'DELETE' }),
  uploadProductImage: (file: File) => {
    const form = new FormData();
    form.append('image', file);
    return request<{ image_url: string }>('/api/v1/admin/product-images', {
      method: 'POST',
      body: form,
    });
  },
  deleteProductImage: (imageURL: string) => {
    const prefix = '/api/v1/product-images/';
    if (!imageURL.startsWith(prefix)) return Promise.resolve();
    const filename = imageURL.slice(prefix.length);
    return request<void>(`/api/v1/admin/product-images/${encodeURIComponent(filename)}`, {
      method: 'DELETE',
    });
  },
  createProduct: (data: ProductForm) =>
    request<Product>('/api/v1/admin/products', { method: 'POST', body: JSON.stringify(data) }),
  updateProduct: (id: number, data: ProductForm) =>
    request<Product>(`/api/v1/admin/products/${id}`, {
      method: 'PUT',
      body: JSON.stringify(data),
    }),
  setProductEnabled: (id: number, enabled: boolean) =>
    request<Product>(`/api/v1/admin/products/${id}/enabled`, {
      method: 'PUT',
      body: JSON.stringify({ enabled }),
    }),
  deleteProduct: (id: number) =>
    request<void>(`/api/v1/admin/products/${id}`, { method: 'DELETE' }),
  importInventory: (id: number, items: string[]) =>
    request<{ imported: number }>(`/api/v1/admin/products/${id}/inventory`, {
      method: 'POST',
      body: JSON.stringify({ items }),
    }),
  adminInventory: (id: number, status: InventoryFilter, limit: number, offset: number) => {
    const query = new URLSearchParams({ status, limit: String(limit), offset: String(offset) });
    return request<AdminInventoryPage>(`/api/v1/admin/products/${id}/inventory?${query}`);
  },
  deleteInventory: (productId: number, itemId: number) =>
    request<void>(`/api/v1/admin/products/${productId}/inventory/${itemId}`, { method: 'DELETE' }),
  writeOffInventory: (productId: number, itemId: number) =>
    request<void>(`/api/v1/admin/products/${productId}/inventory/${itemId}/write-off`, { method: 'POST' }),
  restoreInventory: (productId: number, itemId: number) =>
    request<void>(`/api/v1/admin/products/${productId}/inventory/${itemId}/restore`, { method: 'POST' }),
  adminOrders: (limit: number, offset: number, q = '') => {
    const query = new URLSearchParams({ limit: String(limit), offset: String(offset) });
    if (q.trim()) query.set('q', q.trim());
    return request<AdminOrderPage>(`/api/v1/admin/orders?${query}`);
  },
  refundOrder: (orderId: number, reason = '') =>
    request<Order>(`/api/v1/admin/orders/${orderId}/refund`, {
      method: 'POST',
      body: JSON.stringify({ reason }),
    }),
  updateSiteSettings: (data: SiteSettings) =>
    request<SiteSettings>('/api/v1/admin/site-settings', { method: 'PUT', body: JSON.stringify(data) }),
};

export interface ProductForm {
  slug: string;
  name: string;
  category_id: number | null;
  description: string;
  image_url: string;
  price: string;
  enabled: boolean;
  sort_order: number;
}

export interface CategoryForm {
  name: string;
  enabled: boolean;
  sort_order: number;
}
