import { useCallback, useEffect, useState } from 'react';
import {
  Boxes,
  ChevronRight,
  CircleDollarSign,
  Clipboard,
  LogIn,
  LogOut,
  PackageCheck,
  RefreshCw,
  Settings2,
  ShieldCheck,
  ShoppingBag,
} from 'lucide-react';
import { ApiError, api, type ProductForm } from './api';
import type { Delivery, Order, Product, User } from './types';

type View = 'market' | 'orders' | 'admin';

const emptyProduct: ProductForm = {
  slug: '',
  name: '',
  description: '',
  price: '1',
  enabled: true,
  sort_order: 0,
};

export default function App() {
  const [user, setUser] = useState<User | null>(null);
  const [products, setProducts] = useState<Product[]>([]);
  const [orders, setOrders] = useState<Order[]>([]);
  const [view, setView] = useState<View>('market');
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');

  const load = useCallback(async () => {
    setMessage('');
    const productList = await api.products();
    setProducts(productList);
    try {
      const current = await api.me();
      setUser(current);
      setOrders(await api.orders());
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        setUser(null);
        setOrders([]);
        return;
      }
      throw error;
    }
  }, []);

  useEffect(() => {
    void load().catch((error: unknown) => setMessage(errorMessage(error)));
  }, [load]);

  const purchase = async (product: Product) => {
    if (!user) {
      window.location.href = '/api/v1/auth/login';
      return;
    }
    if (!window.confirm(`确认使用 ${product.price} 平台余额购买「${product.name}」？`)) return;
    setBusy(true);
    setMessage('');
    try {
      await api.createOrder(product.id, 1);
      await load();
      setView('orders');
      setMessage('购买成功，资源已经自动交付。');
    } catch (error) {
      setMessage(errorMessage(error));
    } finally {
      setBusy(false);
    }
  };

  const logout = async () => {
    await api.logout();
    setUser(null);
    setOrders([]);
    setView('market');
  };

  return (
    <div className="app-shell">
      <header className="topbar">
        <button className="brand" onClick={() => setView('market')}>
          <span className="brand-mark"><ShoppingBag size={19} /></span>
          <span><strong>AirGate</strong><small>MARKET</small></span>
        </button>
        <nav>
          <NavButton active={view === 'market'} onClick={() => setView('market')} icon={<Boxes size={16} />} label="资源商城" />
          {user ? <NavButton active={view === 'orders'} onClick={() => setView('orders')} icon={<PackageCheck size={16} />} label="我的订单" /> : null}
          {user?.role === 'admin' ? <NavButton active={view === 'admin'} onClick={() => setView('admin')} icon={<Settings2 size={16} />} label="商城管理" /> : null}
        </nav>
        <div className="account-area">
          {user ? (
            <>
              <span className="balance"><CircleDollarSign size={15} />{user.balance}</span>
              <span className="identity">{user.name || user.email}</span>
              <button className="icon-button" title="刷新" onClick={() => void load()}><RefreshCw size={16} /></button>
              <button className="icon-button" title="退出" onClick={() => void logout()}><LogOut size={16} /></button>
            </>
          ) : (
            <a className="primary-button compact" href="/api/v1/auth/login"><LogIn size={16} />平台账号登录</a>
          )}
        </div>
      </header>

      <main>
        {message ? <div className="notice">{message}</div> : null}
        {view === 'market' ? <Market products={products} busy={busy} onPurchase={purchase} /> : null}
        {view === 'orders' && user ? <Orders orders={orders} /> : null}
        {view === 'admin' && user?.role === 'admin' ? <Admin onChanged={load} /> : null}
      </main>

      <footer><ShieldCheck size={14} />身份与余额由 AirGate Core 统一管理，库存内容加密保存</footer>
    </div>
  );
}

function NavButton({ active, onClick, icon, label }: { active: boolean; onClick: () => void; icon: React.ReactNode; label: string }) {
  return <button className={active ? 'nav-button active' : 'nav-button'} onClick={onClick}>{icon}{label}</button>;
}

function Market({ products, busy, onPurchase }: { products: Product[]; busy: boolean; onPurchase: (product: Product) => void }) {
  return (
    <section>
      <div className="hero">
        <div>
          <span className="eyebrow">DIGITAL INVENTORY</span>
          <h1>即买即用的<br /><em>数字资源货架</em></h1>
          <p>平台账户、余额与充值体系完全通用。下单后自动扣款、锁定库存并即时交付。</p>
        </div>
        <div className="hero-stat"><strong>{products.reduce((sum, product) => sum + product.stock, 0)}</strong><span>当前可售库存</span></div>
      </div>
      {products.length === 0 ? <Empty text="暂时没有在售商品" /> : (
        <div className="product-grid">
          {products.map((product) => (
            <article className="product-card" key={product.id}>
              <div className="product-topline"><span>#{product.slug}</span><span className={product.stock ? 'stock in' : 'stock out'}>{product.stock ? `库存 ${product.stock}` : '暂时缺货'}</span></div>
              <h2>{product.name}</h2>
              <p>{product.description || '购买后自动展示交付内容。'}</p>
              <div className="product-bottom">
                <div className="price"><small>平台余额</small><strong>{product.price}</strong></div>
                <button className="primary-button" disabled={busy || product.stock === 0} onClick={() => void onPurchase(product)}>立即购买<ChevronRight size={16} /></button>
              </div>
            </article>
          ))}
        </div>
      )}
    </section>
  );
}

function Orders({ orders }: { orders: Order[] }) {
  const [deliveries, setDeliveries] = useState<Record<number, Delivery>>({});
  const [error, setError] = useState('');
  const reveal = async (order: Order) => {
    try {
      const delivery = await api.delivery(order.id);
      setDeliveries((current) => ({ ...current, [order.id]: delivery }));
    } catch (cause) {
      setError(errorMessage(cause));
    }
  };
  return (
    <section className="page-section">
      <div className="section-heading"><div><span className="eyebrow">PURCHASE HISTORY</span><h1>我的订单</h1></div><span>{orders.length} 笔</span></div>
      {error ? <div className="notice">{error}</div> : null}
      {orders.length === 0 ? <Empty text="还没有购买记录" /> : (
        <div className="order-list">
          {orders.map((order) => (
            <article className="order-card" key={order.id}>
              <div><span className="order-no">{order.order_no}</span><h3>{order.product_name} × {order.quantity}</h3><small>{formatTime(order.created_at)}</small></div>
              <div className="order-amount"><strong>{order.amount}</strong><span className={`status ${order.status}`}>{statusText(order.status)}</span></div>
              {order.status === 'delivered' ? <button className="secondary-button" onClick={() => void reveal(order)}>查看交付</button> : null}
              {deliveries[order.id] ? (
                <div className="delivery-box">
                  {deliveries[order.id].items.map((item) => <SecretLine key={item.id} value={item.payload} />)}
                </div>
              ) : null}
            </article>
          ))}
        </div>
      )}
    </section>
  );
}

function SecretLine({ value }: { value: string }) {
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    await navigator.clipboard.writeText(value);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1500);
  };
  return <div className="secret-line"><code>{value}</code><button onClick={() => void copy()}><Clipboard size={14} />{copied ? '已复制' : '复制'}</button></div>;
}

function Admin({ onChanged }: { onChanged: () => Promise<void> }) {
  const [products, setProducts] = useState<Product[]>([]);
  const [orders, setOrders] = useState<Order[]>([]);
  const [form, setForm] = useState<ProductForm>(emptyProduct);
  const [editing, setEditing] = useState<number | null>(null);
  const [inventoryProduct, setInventoryProduct] = useState<number | null>(null);
  const [inventory, setInventory] = useState('');
  const [message, setMessage] = useState('');

  const loadAdmin = useCallback(async () => {
    const [productList, orderList] = await Promise.all([api.adminProducts(), api.adminOrders()]);
    setProducts(productList);
    setOrders(orderList);
  }, []);
  useEffect(() => { void loadAdmin().catch((error: unknown) => setMessage(errorMessage(error))); }, [loadAdmin]);

  const submit = async (event: React.FormEvent) => {
    event.preventDefault();
    try {
      if (editing) await api.updateProduct(editing, form);
      else await api.createProduct(form);
      setForm(emptyProduct);
      setEditing(null);
      await loadAdmin();
      await onChanged();
      setMessage('商品已保存。');
    } catch (error) { setMessage(errorMessage(error)); }
  };

  const edit = (product: Product) => {
    setEditing(product.id);
    setForm({ slug: product.slug, name: product.name, description: product.description, price: product.price, enabled: product.enabled, sort_order: product.sort_order });
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const importStock = async () => {
    if (!inventoryProduct) return;
    const items = inventory.split('\n').map((line) => line.trim()).filter(Boolean);
    try {
      const result = await api.importInventory(inventoryProduct, items);
      setInventory('');
      setInventoryProduct(null);
      await loadAdmin();
      await onChanged();
      setMessage(`成功导入 ${result.imported} 条库存。`);
    } catch (error) { setMessage(errorMessage(error)); }
  };

  return (
    <section className="page-section admin-layout">
      <div>
        <div className="section-heading"><div><span className="eyebrow">CATALOG</span><h1>商品管理</h1></div></div>
        {message ? <div className="notice">{message}</div> : null}
        <form className="admin-form" onSubmit={(event) => void submit(event)}>
          <div className="form-row"><label>商品名称<input required value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} /></label><label>英文标识<input placeholder="example-account" value={form.slug} onChange={(event) => setForm({ ...form, slug: event.target.value })} /></label></div>
          <label>商品描述<textarea rows={3} value={form.description} onChange={(event) => setForm({ ...form, description: event.target.value })} /></label>
          <div className="form-row"><label>售价<input required value={form.price} onChange={(event) => setForm({ ...form, price: event.target.value })} /></label><label>排序<input type="number" value={form.sort_order} onChange={(event) => setForm({ ...form, sort_order: Number(event.target.value) })} /></label></div>
          <label className="check"><input type="checkbox" checked={form.enabled} onChange={(event) => setForm({ ...form, enabled: event.target.checked })} />立即上架</label>
          <div className="actions"><button className="primary-button" type="submit">{editing ? '保存修改' : '创建商品'}</button>{editing ? <button className="secondary-button" type="button" onClick={() => { setEditing(null); setForm(emptyProduct); }}>取消</button> : null}</div>
        </form>
        <div className="admin-products">
          {products.map((product) => <div className="admin-product" key={product.id}><div><strong>{product.name}</strong><small>{product.slug} · {product.price} · 库存 {product.stock}</small></div><div><button onClick={() => edit(product)}>编辑</button><button onClick={() => setInventoryProduct(product.id)}>导入库存</button><button className="danger-link" onClick={() => void api.disableProduct(product.id).then(loadAdmin)}>下架</button></div></div>)}
        </div>
      </div>
      <aside>
        <div className="section-heading"><div><span className="eyebrow">LATEST ORDERS</span><h2>最近订单</h2></div></div>
        <div className="mini-orders">{orders.slice(0, 12).map((order) => <div key={order.id}><span>{order.user_email}</span><strong>{order.product_name}</strong><small>{order.amount} · {statusText(order.status)}</small></div>)}</div>
      </aside>
      {inventoryProduct ? <div className="modal-backdrop"><div className="modal"><h2>批量导入库存</h2><p>每行一条交付内容，保存时使用 AES-256-GCM 加密。</p><textarea autoFocus rows={12} placeholder={'account@example.com:password\nlicense-key-xxxx'} value={inventory} onChange={(event) => setInventory(event.target.value)} /><div className="actions"><button className="primary-button" onClick={() => void importStock()}>加密并导入</button><button className="secondary-button" onClick={() => setInventoryProduct(null)}>取消</button></div></div></div> : null}
    </section>
  );
}

function Empty({ text }: { text: string }) { return <div className="empty"><ShoppingBag size={28} /><span>{text}</span></div>; }
function statusText(status: Order['status']) { return ({ reserved: '待扣款', paid: '已支付', delivered: '已交付', cancelled: '已取消', refunded: '已退款' } as const)[status]; }
function formatTime(raw: string) { return new Intl.DateTimeFormat('zh-CN', { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(raw)); }
function errorMessage(error: unknown) { return error instanceof Error ? error.message : '操作失败，请稍后重试'; }

