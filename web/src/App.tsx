import { useCallback, useEffect, useId, useMemo, useRef, useState, type ChangeEvent, type FormEvent, type MouseEvent, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import type { TFunction } from 'i18next';
import QRCode from 'qrcode';
import {
  Boxes,
  ArrowDown,
  ArrowDownLeft,
  ArrowUp,
  ArrowUpRight,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  CircleCheck,
  CircleDollarSign,
  Clock3,
  Clipboard,
  Download,
  ExternalLink,
  History,
  Image as ImageIcon,
  Languages,
  LogIn,
  LogOut,
  LoaderCircle,
  Minus,
  Moon,
  Package,
  PackageCheck,
  Plus,
  QrCode,
  ReceiptText,
  RefreshCw,
  RotateCcw,
  Search,
  Settings2,
  ShieldCheck,
  ShoppingBag,
  Sun,
  Tags,
  Trash2,
  TriangleAlert,
  UploadCloud,
  WalletCards,
  X,
} from 'lucide-react';
import { ApiError, api, type CategoryForm, type ProductForm } from './api';
import logoURL from './assets/logo.svg';
import { setStoredLanguage } from './i18n';
import type {
  AdminInventoryItem,
  AdminInventoryPage,
  AdminOrderPage,
  BalanceLog,
  BalanceLogPage,
  Category,
  Delivery,
  InventoryFilter,
  InventoryStatus,
  Order,
  OrderPage,
  PaymentMethod,
  PaymentOrder,
  Product,
  SiteSettings,
  User,
} from './types';

type StaticView = 'market' | 'orders' | 'wallet' | 'admin-products' | 'admin-categories' | 'admin-orders' | 'admin-settings';
type View = StaticView | 'order-delivery' | 'admin-order-delivery' | 'admin-product-inventory';
type ThemeName = 'dark' | 'light';
type ConfirmTone = 'primary' | 'warning' | 'danger';
type ToastTone = 'success' | 'error';
type AdminSection = 'products' | 'orders';
type Notify = (text: string, tone?: ToastTone) => void;

interface ConfirmationRequest {
  title: string;
  description: string;
  confirmLabel: string;
  tone: ConfirmTone;
  execute: () => Promise<void>;
}

interface ToastRequest {
  text: string;
  tone: ToastTone;
}

interface PaginationProps {
  currentPage: number;
  disabled?: boolean;
  pageCount: number;
  pageSize?: number;
  pageSizeOptions?: number[];
  summary: string;
  onPageChange: (page: number) => void;
  onPageSizeChange?: (pageSize: number) => void;
}

interface ParsedRoute {
  view: View;
  orderId: number | null;
  productId: number | null;
}

const defaultPageSizeOptions = [10, 20, 50, 100];
const defaultPageSize = 20;
const themeStorageKey = 'ag-theme';
const viewPaths: Record<StaticView, string> = {
  market: '/',
  orders: '/orders',
  wallet: '/wallet',
  'admin-products': '/admin/products',
  'admin-categories': '/admin/categories',
  'admin-orders': '/admin/orders',
  'admin-settings': '/admin/settings',
};

function deliveryPath(orderId: number): string {
  return `/orders/${orderId}/delivery`;
}

function adminDeliveryPath(orderId: number): string {
  return `/admin/orders/${orderId}/delivery`;
}

function adminInventoryPath(productId: number): string {
  return `/admin/products/${productId}/inventory`;
}

function Pagination({
  currentPage,
  disabled = false,
  pageCount,
  pageSize,
  pageSizeOptions = defaultPageSizeOptions,
  summary,
  onPageChange,
  onPageSizeChange,
}: PaginationProps) {
  const { t } = useTranslation();
  const visiblePages = paginationItems(currentPage, pageCount);
  const paginationRef = useRef<HTMLElement>(null);
  const pendingScrollRef = useRef(false);

  useEffect(() => {
    if (!pendingScrollRef.current) return;
    pendingScrollRef.current = false;
    const behavior = window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'auto' : 'smooth';
    const modalBody = paginationRef.current?.closest('.modal')?.querySelector<HTMLElement>('.modal-body');
    if (modalBody) modalBody.scrollTo({ top: 0, behavior });
    else paginationRef.current?.closest('.panel')?.scrollIntoView({ block: 'start', behavior });
  }, [currentPage]);

  const changePage = (page: number) => {
    if (disabled || page === currentPage || page < 1 || page > pageCount) return;
    pendingScrollRef.current = true;
    onPageChange(page);
  };

  return (
    <nav aria-label={t('common.pagination')} className="pagination" ref={paginationRef}>
      <div className="pagination-summary">
        <span>{summary}</span>
        <span aria-hidden="true" className="pagination-separator" />
        <strong>{currentPage} / {pageCount}</strong>
        {pageSize != null && onPageSizeChange ? (
          <label className="pagination-size">
            <span>{t('common.page_size')}</span>
            <select
              aria-label={t('common.page_size')}
              disabled={disabled}
              value={pageSize}
              onChange={(event) => {
                pendingScrollRef.current = true;
                onPageSizeChange(Number(event.target.value));
              }}
            >
              {pageSizeOptions.map((size) => (
                <option key={size} value={size}>{t('common.page_size_option', { count: size })}</option>
              ))}
            </select>
          </label>
        ) : null}
      </div>
      <div className="pagination-controls">
        <button aria-label={t('common.previous')} className="pagination-nav" disabled={disabled || currentPage <= 1} title={t('common.previous')} type="button" onClick={() => changePage(currentPage - 1)}>
          <ChevronLeft size={15} /><span>{t('common.previous')}</span>
        </button>
        <div className="pagination-pages">
          {visiblePages.map((item, index) => item === 'ellipsis'
            ? <span aria-hidden="true" className="pagination-ellipsis" key={`ellipsis-${index}`}>…</span>
            : <button aria-current={item === currentPage ? 'page' : undefined} aria-label={t('common.go_to_page', { page: item })} className="pagination-page" disabled={disabled} key={item} type="button" onClick={() => changePage(item)}>{item}</button>)}
        </div>
        <button aria-label={t('common.next')} className="pagination-nav" disabled={disabled || currentPage >= pageCount} title={t('common.next')} type="button" onClick={() => changePage(currentPage + 1)}>
          <span>{t('common.next')}</span><ChevronRight size={15} />
        </button>
      </div>
    </nav>
  );
}

function paginationItems(currentPage: number, pageCount: number): Array<number | 'ellipsis'> {
  if (pageCount <= 7) return Array.from({ length: pageCount }, (_, index) => index + 1);
  const pages = new Set([1, pageCount, currentPage - 1, currentPage, currentPage + 1]);
  if (currentPage <= 4) [2, 3, 4, 5].forEach((page) => pages.add(page));
  if (currentPage >= pageCount - 3) [pageCount - 4, pageCount - 3, pageCount - 2, pageCount - 1].forEach((page) => pages.add(page));
  const ordered = [...pages].filter((page) => page >= 1 && page <= pageCount).sort((a, b) => a - b);
  const items: Array<number | 'ellipsis'> = [];
  ordered.forEach((page, index) => {
    if (index > 0 && page - ordered[index - 1] > 1) items.push('ellipsis');
    items.push(page);
  });
  return items;
}

function useClientPagination<T>(items: T[], pageSize: number) {
  const [page, setPage] = useState(1);
  const pageCount = Math.max(1, Math.ceil(items.length / pageSize) || 1);
  const currentPage = Math.min(page, pageCount);

  useEffect(() => {
    if (page > pageCount) setPage(pageCount);
  }, [page, pageCount]);

  const pagedItems = items.slice((currentPage - 1) * pageSize, currentPage * pageSize);
  const from = items.length === 0 ? 0 : (currentPage - 1) * pageSize + 1;
  const to = Math.min(currentPage * pageSize, items.length);

  return {
    page: currentPage,
    setPage,
    pageCount,
    pagedItems,
    from,
    to,
    total: items.length,
  };
}

function useDebouncedValue<T>(value: T, delay = 280) {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = window.setTimeout(() => setDebounced(value), delay);
    return () => window.clearTimeout(timer);
  }, [delay, value]);
  return debounced;
}

function matchesQuery(query: string, ...parts: Array<string | number | null | undefined>) {
  const needle = query.trim().toLowerCase();
  if (!needle) return true;
  return parts.some((part) => String(part ?? '').toLowerCase().includes(needle));
}

function SearchField({
  value,
  onChange,
  placeholder,
  label,
}: {
  value: string;
  onChange: (value: string) => void;
  placeholder: string;
  label?: string;
}) {
  const { t } = useTranslation();
  return (
    <label className="search-field">
      <Search aria-hidden="true" className="search-field-icon" size={15} />
      <input
        aria-label={label || placeholder}
        autoComplete="off"
        placeholder={placeholder}
        type="text"
        value={value}
        onChange={(event) => onChange(event.target.value)}
      />
      {value ? (
        <button
          aria-label={t('common.clear_search')}
          className="search-field-clear"
          type="button"
          onClick={() => onChange('')}
        >
          <X size={14} />
        </button>
      ) : null}
    </label>
  );
}

function CategorySelect({
  categories,
  label,
  value,
  onChange,
}: {
  categories: Category[];
  label: string;
  value: number | null;
  onChange: (value: number | null) => void;
}) {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const [activeIndex, setActiveIndex] = useState(0);
  const rootRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const optionRefs = useRef<Array<HTMLButtonElement | null>>([]);
  const labelId = useId();
  const listboxId = useId();
  const options = useMemo(() => [
    { disabled: false, label: t('market.uncategorized'), value: null as number | null },
    ...categories
      .filter((category) => category.enabled || category.id === value)
      .map((category) => ({ disabled: !category.enabled, label: category.name, value: category.id as number | null })),
  ], [categories, t, value]);
  const selectedIndex = Math.max(0, options.findIndex((option) => option.value === value));
  const selectedOption = options[selectedIndex];
  const enabledIndices = options.map((option, index) => option.disabled ? -1 : index).filter((index) => index >= 0);
  const firstEnabledIndex = enabledIndices[0] ?? 0;
  const lastEnabledIndex = enabledIndices[enabledIndices.length - 1] ?? 0;
  const initialActiveIndex = selectedOption.disabled ? firstEnabledIndex : selectedIndex;

  useEffect(() => {
    if (!open) return;
    optionRefs.current[activeIndex]?.focus();
  }, [activeIndex, open]);

  useEffect(() => {
    if (!open) return;
    const handlePointerDown = (event: PointerEvent) => {
      if (!rootRef.current?.contains(event.target as Node)) setOpen(false);
    };
    document.addEventListener('pointerdown', handlePointerDown, true);
    return () => document.removeEventListener('pointerdown', handlePointerDown, true);
  }, [open]);

  const openList = (index = selectedIndex) => {
    setActiveIndex(index);
    setOpen(true);
  };

  const closeList = (restoreFocus = false) => {
    setOpen(false);
    if (restoreFocus) window.requestAnimationFrame(() => triggerRef.current?.focus());
  };

  const moveActive = (direction: 1 | -1) => {
    let next = activeIndex;
    for (let step = 0; step < options.length; step += 1) {
      next = (next + direction + options.length) % options.length;
      if (!options[next].disabled) {
        setActiveIndex(next);
        return;
      }
    }
  };

  return (
    <div
      className="category-select"
      ref={rootRef}
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget as Node | null)) setOpen(false);
      }}
      onKeyDown={(event) => {
        if (!open && (event.key === 'ArrowDown' || event.key === 'ArrowUp')) {
          event.preventDefault();
          openList(event.key === 'ArrowUp' ? lastEnabledIndex : initialActiveIndex);
          return;
        }
        if (!open) return;
        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
          event.preventDefault();
          moveActive(event.key === 'ArrowDown' ? 1 : -1);
        } else if (event.key === 'Home' || event.key === 'End') {
          event.preventDefault();
          setActiveIndex(event.key === 'Home' ? firstEnabledIndex : lastEnabledIndex);
        } else if (event.key === 'Escape') {
          event.preventDefault();
          event.stopPropagation();
          closeList(true);
        }
      }}
    >
      <span className="category-select-label" id={labelId}>{label}</span>
      <button
        aria-controls={open ? listboxId : undefined}
        aria-expanded={open}
        aria-haspopup="listbox"
        aria-labelledby={labelId}
        className="category-select-trigger"
        ref={triggerRef}
        type="button"
        onClick={() => open ? closeList() : openList(initialActiveIndex)}
      >
        <span className="category-select-value">
          <span>{selectedOption.label}</span>
          {selectedOption.disabled ? <small className="category-select-badge">{t('categories.disabled')}</small> : null}
        </span>
        <ChevronDown aria-hidden="true" className="category-select-chevron" size={16} />
      </button>
      {open ? (
        <div aria-labelledby={labelId} className="category-select-list" id={listboxId} role="listbox">
          {options.map((option, index) => (
            <button
              aria-disabled={option.disabled}
              aria-selected={option.value === value}
              className="category-select-option"
              key={option.value ?? 'uncategorized'}
              ref={(node) => { optionRefs.current[index] = node; }}
              role="option"
              tabIndex={index === activeIndex ? 0 : -1}
              type="button"
              onClick={() => {
                if (option.disabled) return;
                onChange(option.value);
                closeList(true);
              }}
              onFocus={() => setActiveIndex(index)}
            >
              <span>{option.label}</span>
              {option.disabled ? <small className="category-select-badge">{t('categories.disabled')}</small> : option.value === value ? <CircleCheck aria-hidden="true" size={15} /> : null}
            </button>
          ))}
        </div>
      ) : null}
    </div>
  );
}

function rangeSummary(t: TFunction, from: number, to: number, total: number) {
  return t('common.range', { from, to, total });
}

const defaultSiteSettings: SiteSettings = {
  site_name: 'AirGate',
  site_subtitle: 'MARKET',
  site_logo: '',
  core_portal_label: '',
  recharge_notices: [],
};

const emptyProduct: ProductForm = {
  slug: '',
  name: '',
  category_id: null,
  description: '',
  image_url: '',
  price: '1',
  enabled: true,
  sort_order: 0,
};

const emptyCategory: CategoryForm = {
  name: '',
  enabled: true,
  sort_order: 0,
};

function getStoredTheme(): ThemeName {
  try {
    return window.localStorage.getItem(themeStorageKey) === 'light' ? 'light' : 'dark';
  } catch {
    return 'dark';
  }
}

function parseRoute(pathname: string): ParsedRoute | null {
  const normalized = pathname === '/' ? '/' : pathname.replace(/\/+$/, '');
  const adminInventoryMatch = /^\/admin\/products\/(\d+)\/inventory$/.exec(normalized);
  if (adminInventoryMatch) {
    return { view: 'admin-product-inventory', orderId: null, productId: Number(adminInventoryMatch[1]) };
  }
  const adminDeliveryMatch = /^\/admin\/orders\/(\d+)\/delivery$/.exec(normalized);
  if (adminDeliveryMatch) {
    return { view: 'admin-order-delivery', orderId: Number(adminDeliveryMatch[1]), productId: null };
  }
  const deliveryMatch = /^\/orders\/(\d+)\/delivery$/.exec(normalized);
  if (deliveryMatch) {
    return { view: 'order-delivery', orderId: Number(deliveryMatch[1]), productId: null };
  }
  const match = Object.entries(viewPaths).find(([, path]) => path === normalized);
  return match ? { view: match[0] as StaticView, orderId: null, productId: null } : null;
}

function pathForRoute(view: View, orderId: number | null = null, productId: number | null = null): string {
  if (view === 'order-delivery' && orderId != null) return deliveryPath(orderId);
  if (view === 'admin-order-delivery' && orderId != null) return adminDeliveryPath(orderId);
  if (view === 'admin-product-inventory' && productId != null) return adminInventoryPath(productId);
  if (view === 'order-delivery') return viewPaths.orders;
  if (view === 'admin-order-delivery') return viewPaths['admin-orders'];
  if (view === 'admin-product-inventory') return viewPaths['admin-products'];
  return viewPaths[view];
}

export default function App() {
  const { t, i18n } = useTranslation();
  const [theme, setTheme] = useState<ThemeName>(getStoredTheme);
  const [siteSettings, setSiteSettings] = useState<SiteSettings>(defaultSiteSettings);
  const [user, setUser] = useState<User | null>(null);
  const [products, setProducts] = useState<Product[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [view, setView] = useState<View>(() => parseRoute(window.location.pathname)?.view ?? 'market');
  const [deliveryOrderId, setDeliveryOrderId] = useState<number | null>(() => parseRoute(window.location.pathname)?.orderId ?? null);
  const [inventoryProductId, setInventoryProductId] = useState<number | null>(() => parseRoute(window.location.pathname)?.productId ?? null);
  const [authResolved, setAuthResolved] = useState(false);
  const [busy, setBusy] = useState(false);
  const [notification, setNotification] = useState<ToastRequest | null>(null);
  const [rechargeOpen, setRechargeOpen] = useState(false);
  const initialLoadStarted = useRef(false);

  const notify = useCallback<Notify>((text, tone = 'success') => setNotification({ text, tone }), []);
  const closeNotification = useCallback(() => setNotification(null), []);

  const navigate = useCallback((nextView: View, replace = false, entityId: number | null = null) => {
    const isDeliveryView = nextView === 'order-delivery' || nextView === 'admin-order-delivery';
    const isInventoryView = nextView === 'admin-product-inventory';
    const resolvedOrderId = isDeliveryView ? entityId : null;
    const resolvedProductId = isInventoryView ? entityId : null;
    let resolvedView = nextView;
    if (isDeliveryView && resolvedOrderId == null) {
      resolvedView = nextView === 'admin-order-delivery' ? 'admin-orders' : 'orders';
    }
    if (isInventoryView && resolvedProductId == null) {
      resolvedView = 'admin-products';
    }
    const path = pathForRoute(resolvedView, resolvedOrderId, resolvedProductId);
    const state = { view: resolvedView, orderId: resolvedOrderId, productId: resolvedProductId };
    if (replace) window.history.replaceState(state, '', path);
    else if (window.location.pathname !== path) window.history.pushState(state, '', path);
    setView(resolvedView);
    setDeliveryOrderId(resolvedOrderId);
    setInventoryProductId(resolvedProductId);
    window.scrollTo({ top: 0, behavior: 'auto' });
  }, []);

  useBodyScrollLock(rechargeOpen);

  useEffect(() => {
    const syncRoute = () => {
      const route = parseRoute(window.location.pathname);
      if (!route) {
        window.history.replaceState({ view: 'market', orderId: null, productId: null }, '', viewPaths.market);
        setView('market');
        setDeliveryOrderId(null);
        setInventoryProductId(null);
        return;
      }
      const canonicalPath = pathForRoute(route.view, route.orderId, route.productId);
      if (window.location.pathname !== canonicalPath) {
        window.history.replaceState({ view: route.view, orderId: route.orderId, productId: route.productId }, '', canonicalPath);
      }
      setView(route.view);
      setDeliveryOrderId(route.orderId);
      setInventoryProductId(route.productId);
    };
    syncRoute();
    window.addEventListener('popstate', syncRoute);
    return () => window.removeEventListener('popstate', syncRoute);
  }, []);

  useEffect(() => {
    document.documentElement.setAttribute('data-theme', theme);
    try {
      window.localStorage.setItem(themeStorageKey, theme);
    } catch {
      // 存储不可用时主题切换仍需正常工作。
    }
    const themeColor = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]');
    if (themeColor) themeColor.content = theme === 'dark' ? '#15151a' : '#e2e3e9';
  }, [theme]);

  useEffect(() => {
    const language = i18n.resolvedLanguage === 'en' ? 'en' : 'zh';
    document.documentElement.lang = language === 'en' ? 'en-US' : 'zh-CN';
    const siteName = siteSettings.site_name || 'AirGate';
    document.title = siteSettings.site_subtitle ? `${siteName} - ${siteSettings.site_subtitle}` : siteName;
    const description = document.querySelector<HTMLMetaElement>('meta[name="description"]');
    if (description) description.content = t('meta.description');
    const favicon = document.querySelector<HTMLLinkElement>('link[rel="icon"]');
    if (favicon) favicon.href = siteSettings.site_logo || logoURL;
  }, [i18n.resolvedLanguage, siteSettings, t]);

  const load = useCallback(async () => {
    try {
      const [[productList, nextSiteSettings, categoryList], nextUser] = await Promise.all([
        Promise.all([api.products(), api.siteSettings(), api.categories()]),
        api.me().catch((error: unknown) => {
          if (error instanceof ApiError && error.status === 401) return null;
          throw error;
        }),
      ]);
      setProducts(productList);
      setSiteSettings(nextSiteSettings);
      setCategories(categoryList);
      setUser(nextUser);
    } finally {
      setAuthResolved(true);
    }
  }, []);

  useEffect(() => {
    if (initialLoadStarted.current) return;
    initialLoadStarted.current = true;
    void load().catch((error: unknown) => notify(errorMessage(error, t), 'error'));
  }, [load, notify, t]);

  useEffect(() => {
    if (!authResolved) return;
    if ((view === 'orders' || view === 'order-delivery' || view === 'wallet') && !user) navigate('market', true);
    if ((view === 'admin-products' || view === 'admin-categories' || view === 'admin-orders' || view === 'admin-order-delivery' || view === 'admin-product-inventory' || view === 'admin-settings') && user?.role !== 'admin') navigate('market', true);
  }, [authResolved, navigate, user, view]);

  const purchase = async (product: Product, quantity: number) => {
    setBusy(true);
    try {
      await api.createOrder(product.id, quantity);
      await load();
      navigate('orders');
      notify(t('market.purchase_success'));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setBusy(false);
    }
  };

  const logout = async () => {
    try {
      await api.logout();
      setUser(null);
      setRechargeOpen(false);
      navigate('market', true);
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    }
  };

  const toggleLanguage = () => {
    const nextLanguage = i18n.resolvedLanguage === 'en' ? 'zh' : 'en';
    void i18n.changeLanguage(nextLanguage);
    setStoredLanguage(nextLanguage);
  };

  const viewLabel = view === 'orders' || view === 'order-delivery'
    ? t('nav.orders')
    : view === 'wallet'
      ? t('nav.wallet')
    : view === 'admin-products' || view === 'admin-product-inventory'
      ? t('nav.product_admin')
      : view === 'admin-categories'
        ? t('nav.category_admin')
        : view === 'admin-orders' || view === 'admin-order-delivery'
          ? t('nav.order_admin')
          : view === 'admin-settings'
            ? t('nav.system_admin')
            : t('nav.market');

  const siteLogo = siteSettings.site_logo || logoURL;
  const corePortalURL = siteSettings.core_portal_url?.trim() || '';
  const corePortalLabel = siteSettings.core_portal_label?.trim() || t('common.ai_station');

  if (!authResolved) return <AppBootScreen />;

  return (
    <div className="app-shell">
      <aside className="app-sidebar">
        <button aria-label={siteSettings.site_name} className="brand" onClick={() => navigate('market')}>
          <span className="brand-mark"><img alt="" src={siteLogo} /></span>
          <span className="brand-copy"><strong>{siteSettings.site_name}</strong><small>{siteSettings.site_subtitle}</small></span>
        </button>

        <nav className="sidebar-nav" aria-label={t('nav.navigation')}>
          <div className="sidebar-section">
            <p className="sidebar-section-title">{t('nav.user_section')}</p>
            <div className="sidebar-section-items">
              <NavButton active={view === 'market'} href={viewPaths.market} icon={<Boxes size={18} />} label={t('nav.market')} onNavigate={() => navigate('market')} />
              {user ? <NavButton active={view === 'orders' || view === 'order-delivery'} href={viewPaths.orders} icon={<PackageCheck size={18} />} label={t('nav.orders')} onNavigate={() => navigate('orders')} /> : null}
              {user ? <NavButton active={view === 'wallet'} href={viewPaths.wallet} icon={<History size={18} />} label={t('nav.wallet')} onNavigate={() => navigate('wallet')} /> : null}
              {corePortalURL ? (
                <a
                  className="nav-button core-portal-nav"
                  href={corePortalURL}
                  rel="noopener noreferrer"
                  target="_blank"
                  title={t('common.ai_station_hint', { name: corePortalLabel })}
                >
                  <ExternalLink size={18} />
                  <span>{corePortalLabel}</span>
                </a>
              ) : null}
            </div>
          </div>
          {user?.role === 'admin' ? (
            <div className="sidebar-section management-section">
              <p className="sidebar-section-title">{t('nav.management')}</p>
              <div className="sidebar-section-items">
                <NavButton active={view === 'admin-products' || view === 'admin-product-inventory'} href={viewPaths['admin-products']} icon={<Package size={18} />} label={t('nav.product_admin')} onNavigate={() => navigate('admin-products')} />
                <NavButton active={view === 'admin-categories'} href={viewPaths['admin-categories']} icon={<Tags size={18} />} label={t('nav.category_admin')} onNavigate={() => navigate('admin-categories')} />
                <NavButton active={view === 'admin-orders' || view === 'admin-order-delivery'} href={viewPaths['admin-orders']} icon={<ReceiptText size={18} />} label={t('nav.order_admin')} onNavigate={() => navigate('admin-orders')} />
                <NavButton active={view === 'admin-settings'} href={viewPaths['admin-settings']} icon={<Settings2 size={18} />} label={t('nav.system_admin')} onNavigate={() => navigate('admin-settings')} />
              </div>
            </div>
          ) : null}
        </nav>

        {corePortalURL ? (
          <a
            className="sidebar-trust sidebar-trust-link"
            href={corePortalURL}
            rel="noopener noreferrer"
            target="_blank"
            title={t('common.ai_station_hint', { name: corePortalLabel })}
          >
            <ShieldCheck size={15} />
            <span>{t('common.secure_settlement')}</span>
          </a>
        ) : (
          <div className="sidebar-trust"><ShieldCheck size={15} /><span>{t('common.secure_settlement')}</span></div>
        )}
      </aside>

      <div className="content-shell">
        <header className="topbar">
          <div className="topbar-leading">
            <button aria-label={siteSettings.site_name} className="mobile-brand" onClick={() => navigate('market')}><img alt="" src={siteLogo} /></button>
            <span className="page-context">{viewLabel}</span>
          </div>

          <div className="account-area">
            {user ? (
              <>
                <span className="identity">{user.name || user.email}</span>
                <button aria-label={t('common.logout')} className="icon-button danger-button" title={t('common.logout')} onClick={() => void logout()}><LogOut size={17} /></button>
              </>
            ) : (
              <a className="primary-button compact login-button" href="/api/v1/auth/login"><LogIn size={17} />{t('common.login')}</a>
            )}
            <button
              aria-label={i18n.resolvedLanguage === 'en' ? t('common.switch_to_chinese') : t('common.switch_to_english')}
              className="utility-button"
              title={i18n.resolvedLanguage === 'en' ? t('common.switch_to_chinese') : t('common.switch_to_english')}
              onClick={toggleLanguage}
            >
              <Languages size={17} /><span>{i18n.resolvedLanguage === 'en' ? '中文' : 'EN'}</span>
            </button>
            <button
              aria-label={theme === 'dark' ? t('common.toggle_theme_light') : t('common.toggle_theme_dark')}
              className="icon-button"
              title={theme === 'dark' ? t('common.toggle_theme_light') : t('common.toggle_theme_dark')}
              onClick={() => setTheme((current) => (current === 'dark' ? 'light' : 'dark'))}
            >
              {theme === 'dark' ? <Sun size={17} /> : <Moon size={17} />}
            </button>
          </div>
        </header>

        <main>
          {view === 'market' ? <Market busy={busy} categories={categories} products={products} user={user} onPurchase={purchase} /> : null}
          {view === 'orders' && user ? <Orders notify={notify} onViewDelivery={(orderId) => navigate('order-delivery', false, orderId)} /> : null}
          {view === 'order-delivery' && user && deliveryOrderId != null ? <DeliveryPage backLabel={t('orders.back_to_orders')} loadDelivery={api.delivery} notify={notify} orderId={deliveryOrderId} onBack={() => navigate('orders')} /> : null}
          {view === 'wallet' && user ? <WalletHistoryPage notify={notify} user={user} onRecharge={() => setRechargeOpen(true)} /> : null}
          {(view === 'admin-products' || view === 'admin-orders') && user?.role === 'admin' ? <Admin notify={notify} section={view === 'admin-products' ? 'products' : 'orders'} onChanged={load} onViewDelivery={(orderId) => navigate('admin-order-delivery', false, orderId)} onViewInventory={(productId) => navigate('admin-product-inventory', false, productId)} /> : null}
          {view === 'admin-order-delivery' && user?.role === 'admin' && deliveryOrderId != null ? <DeliveryPage backLabel={t('admin.back_to_orders')} loadDelivery={api.adminDelivery} notify={notify} orderId={deliveryOrderId} onBack={() => navigate('admin-orders')} /> : null}
          {view === 'admin-product-inventory' && user?.role === 'admin' && inventoryProductId != null ? <InventoryPage notify={notify} productId={inventoryProductId} onBack={() => navigate('admin-products')} onChanged={load} /> : null}
          {view === 'admin-categories' && user?.role === 'admin' ? <CategoryManager notify={notify} onChanged={load} /> : null}
          {view === 'admin-settings' && user?.role === 'admin' ? <SystemSettings notify={notify} settings={siteSettings} onSaved={setSiteSettings} /> : null}
        </main>
      </div>

      {notification ? <ToastNotice notice={notification} onClose={closeNotification} /> : null}

      {rechargeOpen && user ? (
        <RechargeDialog
          notices={siteSettings.recharge_notices}
          notify={notify}
          user={user}
          onClose={() => setRechargeOpen(false)}
          onPaid={load}
        />
      ) : null}
    </div>
  );
}

function AppBootScreen() {
  return (
    <div aria-hidden="true" className="app-boot-screen">
      <div className="app-boot-mark"><img alt="" src={logoURL} /></div>
      <div className="app-boot-track"><span /></div>
    </div>
  );
}

function NavButton({ active, href, onNavigate, icon, label }: { active: boolean; href: string; onNavigate: () => void; icon: ReactNode; label: string }) {
  const handleClick = (event: MouseEvent<HTMLAnchorElement>) => {
    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    event.preventDefault();
    onNavigate();
  };
  return <a aria-current={active ? 'page' : undefined} className={active ? 'nav-button active' : 'nav-button'} data-active={active ? 'true' : undefined} href={href} onClick={handleClick}>{icon}<span>{label}</span></a>;
}

function RechargeDialog({ user, notices, notify, onClose, onPaid }: { user: User; notices: string[]; notify: Notify; onClose: () => void; onPaid: () => Promise<void> }) {
  const { t, i18n } = useTranslation();
  const [methods, setMethods] = useState<PaymentMethod[]>([]);
  const [configured, setConfigured] = useState(false);
  const [loadingMethods, setLoadingMethods] = useState(true);
  const [methodsError, setMethodsError] = useState('');
  const [selectedMethod, setSelectedMethod] = useState('');
  const [amount, setAmount] = useState('20');
  const [creating, setCreating] = useState(false);
  const [order, setOrder] = useState<PaymentOrder | null>(null);
  const [qrDataURL, setQRDataURL] = useState('');
  const [pollError, setPollError] = useState(false);
  const [remainingSeconds, setRemainingSeconds] = useState(0);

  const loadMethods = useCallback(async () => {
    setLoadingMethods(true);
    setMethodsError('');
    try {
      const result = await api.paymentMethods();
      setMethods(result.methods);
      setConfigured(result.configured);
      setSelectedMethod((current) => current || result.methods[0]?.key || '');
    } catch (error) {
      setMethodsError(errorMessage(error, t));
    } finally {
      setLoadingMethods(false);
    }
  }, [t]);

  useEffect(() => {
    void loadMethods();
  }, [loadMethods]);

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && !creating) onClose();
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [creating, onClose]);

  useEffect(() => {
    if (!order) {
      setQRDataURL('');
      return;
    }
    const content = order.qr_code_content || order.payment_url || '';
    if (!content) {
      setQRDataURL('');
      return;
    }
    let active = true;
    void QRCode.toDataURL(content, {
      width: 228,
      margin: 1,
      errorCorrectionLevel: 'M',
      color: { dark: '#111217', light: '#ffffff' },
    }).then((url) => {
      if (active) setQRDataURL(url);
    }).catch(() => {
      if (active) setQRDataURL('');
    });
    return () => { active = false; };
  }, [order]);

  useEffect(() => {
    if (!order || order.status !== 'pending') return;
    const updateRemaining = () => {
      setRemainingSeconds(Math.max(0, Math.ceil((new Date(order.expires_at).getTime() - Date.now()) / 1000)));
    };
    updateRemaining();
    const timer = window.setInterval(updateRemaining, 1000);
    return () => window.clearInterval(timer);
  }, [order?.expires_at, order?.status]);

  useEffect(() => {
    if (!order || order.status !== 'pending') return;
    let stopped = false;
    let timer = 0;
    const poll = async () => {
      try {
        const next = await api.paymentOrder(order.out_trade_no);
        if (stopped) return;
        setPollError(false);
        setOrder(next);
        if (next.status === 'paid') {
          notify(t('recharge.paid_notice'));
          await onPaid();
          return;
        }
      } catch {
        if (!stopped) setPollError(true);
      }
      if (!stopped) timer = window.setTimeout(() => void poll(), 3000);
    };
    timer = window.setTimeout(() => void poll(), 3000);
    return () => {
      stopped = true;
      window.clearTimeout(timer);
    };
  }, [notify, onPaid, order?.out_trade_no, order?.status, t]);

  const createOrder = async () => {
    const parsedAmount = Number(amount);
    if (!Number.isFinite(parsedAmount) || parsedAmount <= 0) {
      notify(t('recharge.invalid_amount'), 'error');
      return;
    }
    if (!selectedMethod) {
      notify(t('recharge.select_method'), 'error');
      return;
    }
    setCreating(true);
    try {
      const next = await api.createPaymentOrder(parsedAmount, selectedMethod);
      setOrder(next);
      setPollError(false);
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setCreating(false);
    }
  };

  const resetOrder = () => {
    setOrder(null);
    setQRDataURL('');
    setPollError(false);
  };

  const methodLabel = methods.find((method) => method.key === order?.method)?.label || order?.method || '';
  const countdown = `${String(Math.floor(remainingSeconds / 60)).padStart(2, '0')}:${String(remainingSeconds % 60).padStart(2, '0')}`;
  const rechargeNotices = notices.filter((notice) => notice.trim() !== '');

  return (
    <div className="modal-backdrop recharge-backdrop">
      <div aria-labelledby="recharge-dialog-title" aria-modal="true" className="modal recharge-modal" role="dialog">
        <div className="modal-heading">
          <div className="modal-title-group">
            <span className="modal-icon"><WalletCards size={18} /></span>
            <div><h2 id="recharge-dialog-title">{t('recharge.title')}</h2></div>
          </div>
          <button aria-label={t('common.close')} className="modal-close" disabled={creating} type="button" onClick={onClose}><X size={17} /></button>
        </div>

        {!order ? (
          <>
          <div className="modal-body recharge-form">
            <div className="recharge-balance-row">
              <span>{t('recharge.current_balance')}</span>
              <strong>{user.balance}</strong>
            </div>

            {rechargeNotices.length > 0 ? (
              <div className="recharge-notices">
                <ShieldCheck size={15} />
                <div>{rechargeNotices.map((notice, index) => <p key={`${index}-${notice}`}>{notice}</p>)}</div>
              </div>
            ) : null}

            <div className="recharge-field">
              <span className="recharge-label">{t('recharge.amount')}</span>
              <div className="amount-options">
                {[10, 20, 50, 100].map((value) => (
                  <button className={amount === String(value) ? 'active' : ''} key={value} type="button" onClick={() => setAmount(String(value))}>
                    ${value.toFixed(2)}
                  </button>
                ))}
              </div>
              <label className="custom-amount">
                <span>$</span>
                <input aria-label={t('recharge.custom_amount')} inputMode="decimal" min="0.01" placeholder={t('recharge.custom_amount')} type="number" value={amount} onChange={(event) => setAmount(event.target.value)} />
              </label>
            </div>

            <div className="recharge-field">
              <span className="recharge-label">{t('recharge.method')}</span>
              {loadingMethods ? (
                <div className="recharge-inline-state"><LoaderCircle size={16} />{t('recharge.loading_methods')}</div>
              ) : methodsError ? (
                <div className="recharge-inline-state error"><TriangleAlert size={16} /><span>{methodsError}</span><button type="button" onClick={() => void loadMethods()}>{t('common.refresh')}</button></div>
              ) : !configured || methods.length === 0 ? (
                <div className="recharge-inline-state error"><TriangleAlert size={16} />{t('recharge.not_configured')}</div>
              ) : (
                <div className="payment-methods">
                  {methods.map((method) => (
                    <button className={selectedMethod === method.key ? 'active' : ''} key={method.key} type="button" onClick={() => setSelectedMethod(method.key)}>
                      <span className={`payment-method-icon ${method.key}`}><WalletCards size={17} /></span>
                      <span><strong>{method.label}</strong></span>
                      <CircleCheck size={16} />
                    </button>
                  ))}
                </div>
              )}
            </div>

          </div>
          <div className="modal-actions recharge-actions">
            <button className="secondary-button" disabled={creating} type="button" onClick={onClose}>{t('common.cancel')}</button>
            <button className="primary-button" disabled={creating || loadingMethods || !configured || !selectedMethod} type="button" onClick={() => void createOrder()}>
              {creating ? <><LoaderCircle className="spin-icon" size={16} />{t('recharge.creating')}</> : t('recharge.pay_now')}
            </button>
          </div>
          </>
        ) : (
          <div className={`modal-body recharge-order ${order.status}`}>
            {order.status === 'pending' ? (
              <>
                <div className="payment-stage">
                  <div className="qr-frame">
                    {qrDataURL ? <img alt={t('recharge.scan_title')} src={qrDataURL} /> : <div className="qr-placeholder"><QrCode size={36} /><span>{t('recharge.generating_qr')}</span></div>}
                  </div>
                  <div className="payment-instructions">
                    <span className="payment-status pending"><span />{t('recharge.waiting')}</span>
                    <strong className="payment-amount">${order.amount.toFixed(2)}</strong>
                    <h3>{t('recharge.scan_title')}</h3>
                    <p>{t('recharge.scan_desc', { method: methodLabel })}</p>
                    <div className="payment-countdown"><Clock3 size={15} /><span>{t('recharge.expires_in')}</span><strong>{countdown}</strong></div>
                    {order.payment_url ? <a className="secondary-button payment-link" href={order.payment_url} rel="noopener noreferrer" target="_blank"><ExternalLink size={15} />{t('recharge.open_payment_page')}</a> : null}
                  </div>
                </div>
                <div className="payment-order-meta"><span>{t('recharge.order_no')}</span><code>{order.out_trade_no}</code></div>
                <div className={pollError ? 'payment-poll-note error' : 'payment-poll-note'}>
                  {pollError ? <TriangleAlert size={14} /> : <LoaderCircle size={14} />}
                  <span>{pollError ? t('recharge.poll_failed') : t('recharge.auto_check')}</span>
                </div>
              </>
            ) : order.status === 'paid' ? (
              <div className="payment-result success">
                <span className="payment-result-icon"><CircleCheck size={28} /></span>
                <h3>{t('recharge.paid')}</h3>
                <p>{t('recharge.paid_desc', { amount: order.amount.toFixed(2) })}</p>
                <div className="payment-result-balance"><span>{t('recharge.current_balance')}</span><strong>{user.balance}</strong></div>
                <button className="primary-button" type="button" onClick={onClose}>{t('recharge.done')}</button>
              </div>
            ) : (
              <div className="payment-result expired">
                <span className="payment-result-icon"><Clock3 size={28} /></span>
                <h3>{t('recharge.expired')}</h3>
                <p>{t('recharge.expired_desc')}</p>
                <button className="primary-button" type="button" onClick={resetOrder}>{t('recharge.recharge_again')}</button>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}

function Market({ products, categories, busy, user, onPurchase }: { products: Product[]; categories: Category[]; busy: boolean; user: User | null; onPurchase: (product: Product, quantity: number) => Promise<void> }) {
  const { t } = useTranslation();
  const [activeCategory, setActiveCategory] = useState('__all__');
  const [search, setSearch] = useState('');
  const [pageSize, setPageSize] = useState(defaultPageSize);
  const [detailProduct, setDetailProduct] = useState<Product | null>(null);
  const uncategorizedCount = products.filter((product) => !product.category_id).length;
  const categoryOptions = [
    { key: '__all__', label: t('market.all_categories'), count: products.length },
    ...categories.map((category) => ({
      key: `category:${category.id}`,
      label: category.name,
      count: products.filter((product) => product.category_id === category.id).length,
    })),
    // 始终展示「未分类」，与真实分类并列，便于筛选无归属商品
    { key: '__uncategorized__', label: t('market.uncategorized'), count: uncategorizedCount },
  ];
  const categoryProducts = activeCategory === '__all__'
    ? products
    : activeCategory === '__uncategorized__'
      ? products.filter((product) => !product.category_id)
      : products.filter((product) => product.category_id === Number(activeCategory.slice('category:'.length)));
  const visibleProducts = useMemo(
    () => categoryProducts.filter((product) => matchesQuery(search, product.name, product.description, product.slug, product.category, product.price)),
    [categoryProducts, search],
  );
  const { page, setPage, pageCount, pagedItems, from, to, total } = useClientPagination(visibleProducts, pageSize);

  useEffect(() => {
    if (!categoryOptions.some((option) => option.key === activeCategory)) setActiveCategory('__all__');
  }, [activeCategory, categoryOptions]);

  useEffect(() => {
    setPage(1);
  }, [activeCategory, search, setPage]);

  useBodyScrollLock(detailProduct !== null);

  useEffect(() => {
    if (!detailProduct) return;
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape' && !busy) setDetailProduct(null);
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [busy, detailProduct]);

  return (
    <section className="market-page">
      {categoryOptions.length > 1 ? (
        <div aria-label={t('market.category_filter')} className="category-grid" role="tablist">
          {categoryOptions.map((option) => (
            <button
              aria-selected={activeCategory === option.key}
              className={activeCategory === option.key ? 'category-tile active' : 'category-tile'}
              key={option.key}
              role="tab"
              type="button"
              onClick={() => setActiveCategory(option.key)}
            >
              <strong>{option.label}</strong>
              <span>{t('market.category_product_count', { count: option.count })}</span>
            </button>
          ))}
        </div>
      ) : null}

      <div className="list-toolbar market-search-toolbar">
        <SearchField
          label={t('market.search_label')}
          placeholder={t('market.search_placeholder')}
          value={search}
          onChange={setSearch}
        />
      </div>

      {products.length === 0 ? <Empty text={t('market.empty')} /> : visibleProducts.length === 0 ? <Empty text={search.trim() ? t('common.no_search_results') : t('market.category_empty')} /> : (
        <>
          <div className="product-grid">
            {pagedItems.map((product) => (
              <article className="product-card" key={product.id}>
                <button aria-label={t('market.view_product_detail', { name: product.name })} className="product-card-hitbox" type="button" onClick={() => setDetailProduct(product)} />
                <ProductImage alt={product.name} src={product.image_url} />
                <div className="product-topline"><span className="product-category">{product.category || t('market.uncategorized')}</span><span className={product.stock ? 'stock in' : 'stock out'}>{product.stock ? t('market.stock', { count: product.stock }) : t('market.out_of_stock')}</span></div>
                <div className="product-copy"><h2>{product.name}</h2><p>{product.description || t('market.description_fallback')}</p></div>
                <div className="product-bottom">
                  <div className="price"><small>{t('market.price_label')}</small><strong>{formatDisplayPrice(product.price)}</strong></div>
                </div>
              </article>
            ))}
          </div>
          {total > 0 ? (
            <Pagination
              currentPage={page}
              pageCount={pageCount}
              pageSize={pageSize}
              summary={rangeSummary(t, from, to, total)}
              onPageChange={setPage}
              onPageSizeChange={(size) => {
                setPageSize(size);
                setPage(1);
              }}
            />
          ) : null}
        </>
      )}
      {detailProduct ? <ProductDetailDialog busy={busy} product={detailProduct} user={user} onClose={() => { if (!busy) setDetailProduct(null); }} onPurchase={onPurchase} /> : null}
    </section>
  );
}

function ProductDetailDialog({ product, busy, user, onClose, onPurchase }: { product: Product; busy: boolean; user: User | null; onClose: () => void; onPurchase: (product: Product, quantity: number) => Promise<void> }) {
  const { t } = useTranslation();
  const [quantity, setQuantity] = useState(1);
  const maxQuantity = Math.max(1, Math.min(product.stock, 100));
  const total = formatPurchaseTotal(product.price, quantity);

  const confirmPurchase = () => {
    if (!user) {
      window.location.href = '/api/v1/auth/login';
      return;
    }
    void onPurchase(product, quantity);
  };

  return (
    <div className="modal-backdrop product-detail-backdrop" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
      <div aria-labelledby="product-detail-title" aria-modal="true" className="modal product-detail-modal" role="dialog">
        <div className="modal-heading product-detail-heading">
          <div className="modal-title-group"><span className="modal-icon"><Package size={18} /></span><div><h2 id="product-detail-title">{product.name}</h2></div></div>
          <button aria-label={t('common.close')} className="modal-close" disabled={busy} title={t('common.close')} type="button" onClick={onClose}><X size={17} /></button>
        </div>

        <div className="modal-body product-detail-body">
          <div className="product-detail-content">
            <div className="product-detail-badges"><span className={product.stock ? 'stock in' : 'stock out'}>{product.stock ? t('market.stock', { count: product.stock }) : t('market.out_of_stock')}</span></div>
            <div className="product-detail-description"><span>{t('market.product_description')}</span><p>{product.description || t('market.description_fallback')}</p></div>
          </div>

          <div className="product-purchase-panel">
            <div className="checkout-quantity">
              <div><span>{t('market.checkout_quantity')}</span><small>{t('market.checkout_quantity_hint', { count: maxQuantity })}</small></div>
              <div className="quantity-stepper"><button aria-label={t('market.decrease_quantity')} disabled={busy || quantity <= 1} type="button" onClick={() => setQuantity((current) => Math.max(1, current - 1))}><Minus size={15} /></button><input aria-label={t('market.checkout_quantity')} disabled={busy} max={maxQuantity} min="1" type="number" value={quantity} onChange={(event) => setQuantity(Math.max(1, Math.min(maxQuantity, Number(event.target.value) || 1)))} /><button aria-label={t('market.increase_quantity')} disabled={busy || quantity >= maxQuantity} type="button" onClick={() => setQuantity((current) => Math.min(maxQuantity, current + 1))}><Plus size={15} /></button></div>
            </div>
            <div className={user ? 'product-purchase-summary' : 'product-purchase-summary guest'}>
              <div className="product-purchase-total"><span>{t('market.checkout_price')}</span><strong>{formatDisplayPrice(total)}</strong></div>
              {user ? <div><span>{t('market.checkout_balance')}</span><strong>{user.balance}</strong></div> : null}
              <div><span>{t('market.checkout_delivery')}</span><strong>{t('market.automatic_delivery')}</strong></div>
            </div>
          </div>
        </div>

        <div className="product-detail-footer">
          <div className="product-detail-actions"><button className="secondary-button" disabled={busy} type="button" onClick={onClose}>{t('common.close')}</button><button className="primary-button" disabled={busy || product.stock === 0} type="button" onClick={confirmPurchase}>{!user ? t('common.login') : busy ? t('market.purchasing') : t('market.confirm_payment')}</button></div>
        </div>
      </div>
    </div>
  );
}

function Orders({ notify, onViewDelivery }: { notify: Notify; onViewDelivery: (orderId: number) => void }) {
  const { t, i18n } = useTranslation();
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(defaultPageSize);
  const [search, setSearch] = useState('');
  const debouncedSearch = useDebouncedValue(search);
  const [result, setResult] = useState<OrderPage | null>(null);
  const [loading, setLoading] = useState(true);

  const loadOrders = useCallback(async (nextPage: number, nextPageSize: number, keyword: string) => {
    setLoading(true);
    try {
      setResult(await api.orders(nextPageSize, (nextPage - 1) * nextPageSize, keyword));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setLoading(false);
    }
  }, [notify, t]);

  useEffect(() => {
    setPage(1);
  }, [debouncedSearch]);

  useEffect(() => {
    void loadOrders(page, pageSize, debouncedSearch);
  }, [debouncedSearch, loadOrders, page, pageSize]);

  const orders = result?.items ?? [];
  const total = result?.total ?? 0;
  const from = total > 0 && result ? result.offset + 1 : 0;
  const to = result ? Math.min(result.offset + result.items.length, total) : 0;
  const pageCount = Math.max(1, Math.ceil(total / pageSize) || 1);

  return (
    <section aria-label={t('orders.title')} className="page-section">
      <div className="list-toolbar">
        <SearchField
          label={t('orders.search_label')}
          placeholder={t('orders.search_placeholder')}
          value={search}
          onChange={setSearch}
        />
        <span className="list-toolbar-meta">{t('orders.count', { count: total })}</span>
      </div>
      {loading && !result ? <div className="list-loading"><LoaderCircle className="spin-icon" size={17} />{t('orders.loading')}</div> : null}
      {!loading && total === 0 ? <Empty text={debouncedSearch.trim() ? t('common.no_search_results') : t('orders.empty')} /> : null}
      {orders.length > 0 ? (
        <div className={loading ? 'order-list loading' : 'order-list'}>
          {orders.map((order) => (
            <article className="order-card" key={order.id}>
              <div className="order-copy"><span className="order-no">{order.order_no}</span><h3>{order.product_name} × {order.quantity}</h3><small>{formatTime(order.created_at, i18n.resolvedLanguage)}</small></div>
              <div className="order-amount"><strong>{order.amount}</strong><span className={`status ${order.status}`}>{statusText(order.status, t)}</span></div>
              {orderHasDelivery(order) ? (
                <a
                  className="secondary-button"
                  href={deliveryPath(order.id)}
                  onClick={(event) => {
                    if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
                    event.preventDefault();
                    onViewDelivery(order.id);
                  }}
                >
                  {t('orders.view_delivery')}
                </a>
              ) : null}
            </article>
          ))}
        </div>
      ) : null}
      {total > 0 ? (
        <Pagination
          currentPage={page}
          disabled={loading}
          pageCount={pageCount}
          pageSize={pageSize}
          summary={rangeSummary(t, from, to, total)}
          onPageChange={setPage}
          onPageSizeChange={(size) => {
            setPageSize(size);
            setPage(1);
          }}
        />
      ) : null}
    </section>
  );
}

function DeliveryPage({ backLabel, loadDelivery, orderId, notify, onBack }: { backLabel: string; loadDelivery: (id: number) => Promise<Delivery>; orderId: number; notify: Notify; onBack: () => void }) {
  const { t, i18n } = useTranslation();
  const [order, setOrder] = useState<Order | null>(null);
  const [delivery, setDelivery] = useState<Delivery | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setOrder(null);
    setDelivery(null);
    void loadDelivery(orderId)
      .then((result) => {
        if (cancelled) return;
        setOrder(result.order);
        setDelivery(result);
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        setOrder(null);
        setDelivery(null);
        if (!(error instanceof ApiError && (error.status === 404 || error.code === 'not_found'))) {
          notify(errorMessage(error, t), 'error');
        }
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });

    return () => {
      cancelled = true;
    };
  }, [loadDelivery, notify, orderId, t]);

  const content = delivery?.items.map((item) => item.payload).join('\n') ?? '';

  const copyAll = async () => {
    if (!delivery) return;
    try {
      await navigator.clipboard.writeText(content);
      notify(t('orders.copy_all_success', { count: delivery.items.length }));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    }
  };

  const downloadAll = () => {
    if (!order || !delivery) return;
    const blob = new Blob([content], { type: 'text/plain;charset=utf-8' });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `${safeDownloadName(`${order.order_no}-${order.product_name}`)}-delivery.txt`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
    notify(t('orders.download_success', { count: delivery.items.length }));
  };

  return (
    <section className="page-section delivery-page">
      <div className="section-heading delivery-page-heading">
        <div className="delivery-page-title">
          <button aria-label={backLabel} className="secondary-button compact delivery-back-button" type="button" onClick={onBack}>
            <ChevronLeft size={15} />
            <span>{backLabel}</span>
          </button>
          <div>
            <h1>{t('orders.delivery_title')}</h1>
            {delivery ? <p>{t('orders.delivery_subtitle', { count: delivery.items.length })}</p> : null}
          </div>
        </div>
        {order ? <span className={`status ${order.status}`}>{statusText(order.status, t)}</span> : null}
      </div>

      {loading ? (
        <div className="delivery-page-loading"><LoaderCircle className="spin-icon" size={17} />{t('orders.loading_delivery')}</div>
      ) : null}

      {!loading && !order ? (
        <div className="panel delivery-empty-panel">
          <Empty text={t('orders.delivery_not_found')} />
          <button className="secondary-button" type="button" onClick={onBack}>{backLabel}</button>
        </div>
      ) : null}

      {!loading && order && delivery ? (
        <section className="panel delivery-panel">
          <div className="delivery-order-summary">
            <div><span>{t('orders.order_no')}</span><strong>{order.order_no}</strong></div>
            <div><span>{t('orders.product')}</span><strong>{order.product_name} × {order.quantity}</strong></div>
            <div><span>{t('orders.created_at')}</span><strong>{formatTime(order.created_at, i18n.resolvedLanguage)}</strong></div>
            <span className="delivery-count">{t('orders.delivery_count', { count: delivery.items.length })}</span>
          </div>

          <div className="delivery-toolbar">
            <p>{t('orders.delivery_hint')}</p>
            <div>
              <button className="secondary-button compact-action" type="button" onClick={() => void copyAll()}><Clipboard size={15} />{t('orders.copy_all')}</button>
              <button className="primary-button compact-action" type="button" onClick={downloadAll}><Download size={15} />{t('orders.download_all')}</button>
            </div>
          </div>

          <div className="delivery-secret-list">
            {delivery.items.map((item, index) => <SecretLine index={index + 1} key={item.id} notify={notify} value={item.payload} />)}
          </div>
        </section>
      ) : null}
    </section>
  );
}

function WalletHistoryPage({ user, notify, onRecharge }: { user: User; notify: Notify; onRecharge: () => void }) {
  const { t, i18n } = useTranslation();
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(defaultPageSize);
  const [search, setSearch] = useState('');
  const [result, setResult] = useState<BalanceLogPage | null>(null);
  const [loading, setLoading] = useState(true);

  const loadHistory = useCallback(async (nextPage: number, nextPageSize: number) => {
    setLoading(true);
    try {
      setResult(await api.walletHistory(nextPage, nextPageSize));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setLoading(false);
    }
  }, [notify, t]);

  useEffect(() => {
    void loadHistory(page, pageSize);
  }, [loadHistory, page, pageSize]);

  const list = result?.list ?? [];
  const filteredList = useMemo(
    () => list.filter((item) => matchesQuery(
      search,
      item.remark,
      item.action,
      item.amount,
      item.before_balance,
      item.after_balance,
      t(`wallet_history.action.${item.action}`),
    )),
    [list, search, t],
  );
  const from = result && result.total > 0 ? (result.page - 1) * result.page_size + 1 : 0;
  const to = result ? Math.min((result.page - 1) * result.page_size + result.list.length, result.total) : 0;

  return (
    <section className="page-section wallet-history-page">
      <div className="wallet-overview">
        <div className="wallet-overview-card balance-card">
          <span className="wallet-overview-icon"><CircleDollarSign size={19} /></span>
          <div><span>{t('wallet_history.current_balance')}</span><strong>{user.balance}</strong></div>
          <button className="primary-button compact" type="button" onClick={onRecharge}><WalletCards size={15} />{t('common.recharge')}</button>
        </div>
      </div>

      <section className="panel wallet-ledger-panel">
        <div className="panel-heading wallet-ledger-heading">
          <p>{t('wallet_history.subtitle')}</p>
          <button aria-label={t('common.refresh')} className="icon-button" disabled={loading} title={t('common.refresh')} type="button" onClick={() => void loadHistory(page, pageSize)}><RefreshCw className={loading ? 'spin-icon' : ''} size={16} /></button>
        </div>

        <div className="list-toolbar panel-toolbar">
          <SearchField
            label={t('wallet_history.search_label')}
            placeholder={t('wallet_history.search_placeholder')}
            value={search}
            onChange={setSearch}
          />
        </div>

        {loading && !result ? <div className="wallet-ledger-loading"><LoaderCircle size={17} />{t('wallet_history.loading')}</div> : null}
        {!loading && result && list.length === 0 ? <Empty text={t('wallet_history.empty')} /> : null}
        {!loading && list.length > 0 && filteredList.length === 0 ? <Empty text={t('common.no_search_results')} /> : null}
        {filteredList.length > 0 ? (
          <div className={loading ? 'wallet-ledger loading' : 'wallet-ledger'}>
            <div className="wallet-ledger-header"><span>{t('wallet_history.time')}</span><span>{t('wallet_history.detail')}</span><span>{t('wallet_history.change')}</span><span>{t('wallet_history.balance')}</span></div>
            {filteredList.map((item) => <BalanceLogRow item={item} key={item.id} language={i18n.resolvedLanguage} t={t} />)}
          </div>
        ) : null}

        {result && result.total > 0 ? (
          <Pagination
            currentPage={page}
            disabled={loading}
            pageCount={Math.max(1, Math.ceil(result.total / pageSize))}
            pageSize={pageSize}
            summary={rangeSummary(t, from, to, result.total)}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
          />
        ) : null}
      </section>
    </section>
  );
}

function formatBalanceAmount(raw: string) {
  const value = Number(raw);
  return Number.isFinite(value) ? value.toFixed(2) : raw;
}

function BalanceLogRow({ item, language, t }: { item: BalanceLog; language?: string; t: TFunction }) {
  const Icon = item.action === 'add' ? ArrowDownLeft : item.action === 'subtract' ? ArrowUpRight : Minus;
  const amount = Number(item.amount);
  const amountText = Number.isFinite(amount) ? Math.abs(amount).toFixed(2) : item.amount;
  const sign = item.action === 'add' ? '+' : item.action === 'subtract' ? '−' : '';
  const before = formatBalanceAmount(item.before_balance);
  const after = formatBalanceAmount(item.after_balance);
  return (
    <div className="wallet-ledger-row">
      <time className="wallet-ledger-time" dateTime={item.created_at}>{formatTime(item.created_at, language)}</time>
      <div className="wallet-ledger-detail"><span className={`wallet-action-icon ${item.action}`}><Icon size={16} /></span><div><strong title={item.remark || t(`wallet_history.action.${item.action}`)}>{item.remark || t(`wallet_history.action.${item.action}`)}</strong><small>{t(`wallet_history.action.${item.action}`)}</small></div></div>
      <div className={`wallet-ledger-amount ${item.action}`}>{sign}{amountText}</div>
      <div className="wallet-ledger-balance" title={t('wallet_history.balance_from_to', { before, after })}>
        <span className="wallet-ledger-balance-before">{before}</span>
        <span aria-hidden="true" className="wallet-ledger-balance-arrow">→</span>
        <strong className="wallet-ledger-balance-after">{after}</strong>
      </div>
    </div>
  );
}

function SecretLine({ value, index, notify }: { value: string; index: number; notify: Notify }) {
  const { t } = useTranslation();
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(value);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1500);
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    }
  };
  return <div className="secret-line"><span className="secret-index">{String(index).padStart(2, '0')}</span><code>{value}</code><button onClick={() => void copy()}><Clipboard size={14} />{copied ? t('common.copied') : t('common.copy')}</button></div>;
}

function SystemSettings({ settings, onSaved, notify }: { settings: SiteSettings; onSaved: (settings: SiteSettings) => void; notify: Notify }) {
  const { t } = useTranslation();
  const [form, setForm] = useState<SiteSettings>(() => ({
    ...settings,
    core_portal_label: settings.core_portal_label ?? '',
    recharge_notices: settings.recharge_notices ?? [],
  }));
  const [saving, setSaving] = useState(false);

  useEffect(() => setForm({
    ...settings,
    core_portal_label: settings.core_portal_label ?? '',
    recharge_notices: settings.recharge_notices ?? [],
  }), [settings]);

  const updateRechargeNotice = (index: number, value: string) => {
    setForm((current) => ({ ...current, recharge_notices: current.recharge_notices.map((notice, itemIndex) => itemIndex === index ? value : notice) }));
  };

  const addRechargeNotice = () => {
    setForm((current) => current.recharge_notices.length >= 10 ? current : ({ ...current, recharge_notices: [...current.recharge_notices, ''] }));
  };

  const removeRechargeNotice = (index: number) => {
    setForm((current) => ({ ...current, recharge_notices: current.recharge_notices.filter((_, itemIndex) => itemIndex !== index) }));
  };

  const moveRechargeNotice = (index: number, offset: -1 | 1) => {
    setForm((current) => {
      const targetIndex = index + offset;
      if (targetIndex < 0 || targetIndex >= current.recharge_notices.length) return current;
      const next = [...current.recharge_notices];
      [next[index], next[targetIndex]] = [next[targetIndex], next[index]];
      return { ...current, recharge_notices: next };
    });
  };

  const chooseLogo = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    event.target.value = '';
    if (!file) return;
    const supportedTypes = new Set(['image/png', 'image/jpeg', 'image/webp', 'image/x-icon', 'image/vnd.microsoft.icon']);
    if (!supportedTypes.has(file.type)) {
      notify(t('settings.logo_type_error'), 'error');
      return;
    }
    if (file.size > 512 * 1024) {
      notify(t('settings.logo_size_error'), 'error');
      return;
    }
    const reader = new FileReader();
    reader.onload = () => {
      setForm((current) => ({ ...current, site_logo: String(reader.result ?? '') }));
    };
    reader.onerror = () => notify(t('settings.logo_read_error'), 'error');
    reader.readAsDataURL(file);
  };

  const save = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);
    try {
      const updated = await api.updateSiteSettings(form);
      onSaved(updated);
      notify(t('settings.saved'));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setSaving(false);
    }
  };

  const previewLogo = form.site_logo || logoURL;

  return (
    <section className="page-section system-settings-page">
      <section className="panel site-settings-panel">
        <div className="panel-heading"><div><h2>{t('settings.brand_title')}</h2><p>{t('settings.brand_hint')}</p></div></div>
        <form className="system-settings-form" onSubmit={(event) => void save(event)}>
          <div className="site-logo-editor">
            <div className="site-logo-preview"><img alt={t('settings.logo_preview')} src={previewLogo} /></div>
            <div className="site-logo-actions">
              <strong>{t('settings.site_logo')}</strong>
              <small>{t('settings.logo_hint')}</small>
              <div>
                <label className="secondary-button compact logo-upload-button"><UploadCloud size={15} />{form.site_logo ? t('settings.change_logo') : t('settings.upload_logo')}<input accept="image/png,image/jpeg,image/webp,image/x-icon,image/vnd.microsoft.icon" type="file" onChange={chooseLogo} /></label>
                {form.site_logo ? <button className="text-button" type="button" onClick={() => setForm({ ...form, site_logo: '' })}><RotateCcw size={14} />{t('settings.restore_logo')}</button> : null}
              </div>
            </div>
          </div>

          <div className="form-row"><label>{t('settings.site_name')}<input maxLength={80} required value={form.site_name} onChange={(event) => setForm({ ...form, site_name: event.target.value })} /></label><label>{t('settings.site_subtitle')}<input maxLength={80} value={form.site_subtitle} onChange={(event) => setForm({ ...form, site_subtitle: event.target.value })} /></label></div>

          <label>
            {t('settings.core_portal_label')}
            <input
              maxLength={80}
              placeholder={t('settings.core_portal_label_placeholder')}
              value={form.core_portal_label ?? ''}
              onChange={(event) => setForm({ ...form, core_portal_label: event.target.value })}
            />
            <small className="field-hint">{t('settings.core_portal_label_hint')}</small>
          </label>

          <div className="settings-subsection">
            <div className="settings-subsection-heading"><div><strong>{t('settings.recharge_title')}</strong><small>{t('settings.recharge_hint')}</small></div><span>{t('settings.notice_limit', { count: form.recharge_notices.length })}</span></div>
            <div className="settings-notice-editor">
              {form.recharge_notices.length === 0 ? <div className="settings-notice-empty">{t('settings.recharge_notice_empty')}</div> : null}
              {form.recharge_notices.map((notice, index) => (
                <div className="settings-notice-row" key={index}>
                  <span className="settings-notice-index">{String(index + 1).padStart(2, '0')}</span>
                  <input aria-label={t('settings.recharge_notice_label', { index: index + 1 })} maxLength={200} placeholder={t('settings.recharge_notice_placeholder')} value={notice} onChange={(event) => updateRechargeNotice(index, event.target.value)} />
                  <div className="settings-notice-actions"><button aria-label={t('settings.move_notice_up')} disabled={index === 0} title={t('settings.move_notice_up')} type="button" onClick={() => moveRechargeNotice(index, -1)}><ArrowUp size={14} /></button><button aria-label={t('settings.move_notice_down')} disabled={index === form.recharge_notices.length - 1} title={t('settings.move_notice_down')} type="button" onClick={() => moveRechargeNotice(index, 1)}><ArrowDown size={14} /></button><button aria-label={t('settings.remove_notice')} className="danger" title={t('settings.remove_notice')} type="button" onClick={() => removeRechargeNotice(index)}><Trash2 size={14} /></button></div>
                </div>
              ))}
              <button className="secondary-button compact settings-add-notice" disabled={form.recharge_notices.length >= 10} type="button" onClick={addRechargeNotice}><Plus size={15} />{t('settings.add_recharge_notice')}</button>
            </div>
          </div>

          <div className="settings-form-footer">
            <div className="settings-save-hint">{t('settings.save_hint')}</div>
            <button className="primary-button" disabled={saving} type="submit">{saving ? t('settings.saving') : t('settings.save')}</button>
          </div>
        </form>
      </section>
    </section>
  );
}

function CategoryManager({ onChanged, notify }: { onChanged: () => Promise<void>; notify: Notify }) {
  const { t } = useTranslation();
  const [categories, setCategories] = useState<Category[]>([]);
  const [form, setForm] = useState<CategoryForm>(emptyCategory);
  const [editing, setEditing] = useState<Category | null>(null);
  const [editorOpen, setEditorOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [confirmation, setConfirmation] = useState<ConfirmationRequest | null>(null);
  const [confirming, setConfirming] = useState(false);
  const [categoryToggling, setCategoryToggling] = useState<number | null>(null);
  const [pageSize, setPageSize] = useState(defaultPageSize);
  const [search, setSearch] = useState('');
  const filteredCategories = useMemo(
    () => categories.filter((category) => matchesQuery(search, category.name, category.id, category.sort_order, category.enabled ? 'enabled' : 'disabled')),
    [categories, search],
  );
  const { page, setPage, pageCount, pagedItems, from, to, total } = useClientPagination(filteredCategories, pageSize);

  useEffect(() => {
    setPage(1);
  }, [search, setPage]);

  const loadCategories = useCallback(async () => setCategories(await api.adminCategories()), []);

  useEffect(() => {
    void loadCategories().catch((error: unknown) => notify(errorMessage(error, t), 'error'));
  }, [loadCategories, notify, t]);

  const closeEditor = useCallback(() => {
    setEditorOpen(false);
    setEditing(null);
    setForm(emptyCategory);
  }, []);

  useBodyScrollLock(editorOpen || confirmation !== null);

  useEffect(() => {
    if (!editorOpen && !confirmation) return;
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || saving || confirming) return;
      if (confirmation) setConfirmation(null);
      else closeEditor();
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [closeEditor, confirmation, confirming, editorOpen, saving]);

  const openCreate = () => {
    setEditing(null);
    setForm(emptyCategory);
    setEditorOpen(true);
  };

  const openEdit = (category: Category) => {
    setEditing(category);
    setForm({ name: category.name, enabled: category.enabled, sort_order: category.sort_order });
    setEditorOpen(true);
  };

  const save = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);
    try {
      if (editing) await api.updateCategory(editing.id, form);
      else await api.createCategory(form);
      closeEditor();
      await Promise.all([loadCategories(), onChanged()]);
      notify(t('categories.saved'));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setSaving(false);
    }
  };

  const requestDelete = (category: Category) => {
    setConfirmation({
      title: t('categories.delete_title'),
      description: t('categories.delete_confirm', { name: category.name, count: category.product_count }),
      confirmLabel: t('common.delete'),
      tone: 'danger',
      execute: async () => {
        await api.deleteCategory(category.id);
        await Promise.all([loadCategories(), onChanged()]);
        notify(t('categories.deleted'));
      },
    });
  };

  const toggleCategoryEnabled = async (category: Category) => {
    setCategoryToggling(category.id);
    try {
      const updated = await api.updateCategory(category.id, {
        name: category.name,
        enabled: !category.enabled,
        sort_order: category.sort_order,
      });
      setCategories((current) => current.map((item) => (item.id === updated.id ? { ...item, ...updated } : item)));
      await onChanged();
      notify(t(updated.enabled ? 'categories.enable_success' : 'categories.disable_success'));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setCategoryToggling(null);
    }
  };

  const runConfirmation = async () => {
    if (!confirmation) return;
    setConfirming(true);
    try {
      await confirmation.execute();
      setConfirmation(null);
    } catch (error) {
      setConfirmation(null);
      notify(errorMessage(error, t), 'error');
    } finally {
      setConfirming(false);
    }
  };

  return (
    <section className="page-section category-management-page">
      <section className="panel category-list-panel">
        <div className="panel-heading"><span className="panel-heading-total">{t('categories.total', { count: categories.length })}</span><button className="primary-button compact" type="button" onClick={openCreate}><Plus size={16} />{t('categories.create')}</button></div>
        <div className="list-toolbar panel-toolbar">
          <SearchField
            label={t('categories.search_label')}
            placeholder={t('categories.search_placeholder')}
            value={search}
            onChange={setSearch}
          />
        </div>
        {categories.length === 0 ? <p className="aside-empty">{t('categories.empty')}</p> : filteredCategories.length === 0 ? <p className="aside-empty">{t('common.no_search_results')}</p> : <div className="category-admin-list">{pagedItems.map((category) => (
          <article className="category-admin-row" key={category.id}>
            <span className="category-admin-icon"><Tags size={17} /></span>
            <div className="category-admin-copy"><strong>{category.name}</strong><small>{t('categories.product_count', { count: category.product_count })} · {t('categories.sort_value', { value: category.sort_order })}</small></div>
            <label className="product-status-switch category-status-switch">
              <input
                aria-label={t('categories.toggle_status', { name: category.name })}
                checked={category.enabled}
                disabled={categoryToggling === category.id}
                role="switch"
                type="checkbox"
                onChange={() => void toggleCategoryEnabled(category)}
              />
              <span aria-hidden="true" className="product-status-track"><span /></span>
              <span>{category.enabled ? t('categories.enabled') : t('categories.disabled')}</span>
            </label>
            <div className="category-admin-actions"><button type="button" onClick={() => openEdit(category)}>{t('common.edit')}</button><button className="danger-link" type="button" onClick={() => requestDelete(category)}>{t('common.delete')}</button></div>
          </article>
        ))}</div>}
        {total > 0 ? (
          <Pagination
            currentPage={page}
            pageCount={pageCount}
            pageSize={pageSize}
            summary={rangeSummary(t, from, to, total)}
            onPageChange={setPage}
            onPageSizeChange={(size) => {
              setPageSize(size);
              setPage(1);
            }}
          />
        ) : null}
      </section>

      {editorOpen ? <div className="modal-backdrop"><div aria-labelledby="category-editor-title" aria-modal="true" className="modal category-editor-modal" role="dialog">
        <div className="modal-heading"><div className="modal-title-group"><span className="modal-icon"><Tags size={18} /></span><div><h2 id="category-editor-title">{editing ? t('categories.edit_title') : t('categories.create_title')}</h2><p>{t('categories.editor_hint')}</p></div></div><button aria-label={t('common.close')} className="modal-close" disabled={saving} type="button" onClick={closeEditor}><X size={17} /></button></div>
        <form className="admin-form category-form" onSubmit={(event) => void save(event)}>
          <div className="modal-body category-form-body">
            <label>{t('categories.name')}<input autoFocus maxLength={80} required value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} /></label>
            <label>{t('admin.sort_order')}<input type="number" value={form.sort_order} onChange={(event) => setForm({ ...form, sort_order: Number(event.target.value) })} /></label>
            <div className="product-publish-control category-enable-control">
              <span>{t('categories.enable_now')}</span>
              <label className="product-status-switch product-editor-status-switch">
                <input
                  aria-label={t('categories.enable_now')}
                  checked={form.enabled}
                  role="switch"
                  type="checkbox"
                  onChange={(event) => setForm({ ...form, enabled: event.target.checked })}
                />
                <span aria-hidden="true" className="product-status-track"><span /></span>
                <span>{form.enabled ? t('categories.enabled') : t('categories.disabled')}</span>
              </label>
            </div>
          </div>
          <div className="modal-actions editor-actions"><button className="secondary-button" disabled={saving} type="button" onClick={closeEditor}>{t('common.cancel')}</button><button className="primary-button" disabled={saving} type="submit">{saving ? t('categories.saving') : t('categories.save')}</button></div>
        </form>
      </div></div> : null}

      {confirmation ? <ConfirmDialog busy={confirming} request={confirmation} onCancel={() => setConfirmation(null)} onConfirm={runConfirmation} /> : null}
    </section>
  );
}

function Admin({ onChanged, onViewDelivery, onViewInventory, section, notify }: { onChanged: () => Promise<void>; onViewDelivery: (orderId: number) => void; onViewInventory: (productId: number) => void; section: AdminSection; notify: Notify }) {
  const { t, i18n } = useTranslation();
  const [products, setProducts] = useState<Product[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [orderPage, setOrderPage] = useState<AdminOrderPage | null>(null);
  const [orderOffset, setOrderOffset] = useState(0);
  const [orderPageSize, setOrderPageSize] = useState(defaultPageSize);
  const [ordersLoading, setOrdersLoading] = useState(false);
  const [productPageSize, setProductPageSize] = useState(defaultPageSize);
  const [form, setForm] = useState<ProductForm>(emptyProduct);
  const [editing, setEditing] = useState<number | null>(null);
  const [editorOpen, setEditorOpen] = useState(false);
  const [slugAdvancedOpen, setSlugAdvancedOpen] = useState(false);
  const [imageFile, setImageFile] = useState<File | null>(null);
  const [imagePreview, setImagePreview] = useState('');
  const [saving, setSaving] = useState(false);
  const [productToggling, setProductToggling] = useState<number | null>(null);
  const [confirmation, setConfirmation] = useState<ConfirmationRequest | null>(null);
  const [confirming, setConfirming] = useState(false);
  const [productSearch, setProductSearch] = useState('');
  const [orderSearch, setOrderSearch] = useState('');
  const [orderRefunding, setOrderRefunding] = useState<number | null>(null);
  const debouncedOrderSearch = useDebouncedValue(orderSearch);
  const filteredProducts = useMemo(
    () => products.filter((product) => matchesQuery(
      productSearch,
      product.name,
      product.slug,
      product.category,
      product.price,
      product.description,
      product.enabled ? 'published' : 'unpublished',
    )),
    [productSearch, products],
  );
  const productPaging = useClientPagination(filteredProducts, productPageSize);

  useEffect(() => {
    productPaging.setPage(1);
  }, [productSearch, productPaging.setPage]);

  const closeEditor = useCallback(() => {
    setEditorOpen(false);
    setEditing(null);
    setForm(emptyProduct);
    setImageFile(null);
    setSlugAdvancedOpen(false);
  }, []);

  useBodyScrollLock(editorOpen || confirmation !== null);

  useEffect(() => {
    if (!editorOpen && !confirmation) return;
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || confirming || saving) return;
      if (confirmation) setConfirmation(null);
      else closeEditor();
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [closeEditor, confirmation, confirming, editorOpen, saving]);

  useEffect(() => {
    if (!imageFile) {
      setImagePreview('');
      return;
    }
    const preview = URL.createObjectURL(imageFile);
    setImagePreview(preview);
    return () => URL.revokeObjectURL(preview);
  }, [imageFile]);

  const loadAdmin = useCallback(async () => {
    setOrdersLoading(true);
    try {
      const [productList, categoryList, nextOrderPage] = await Promise.all([
        api.adminProducts(),
        api.adminCategories(),
        api.adminOrders(orderPageSize, orderOffset, debouncedOrderSearch),
      ]);
      setProducts(productList);
      setCategories(categoryList);
      setOrderPage(nextOrderPage);
    } finally {
      setOrdersLoading(false);
    }
  }, [debouncedOrderSearch, orderOffset, orderPageSize]);

  useEffect(() => {
    setOrderOffset(0);
  }, [debouncedOrderSearch]);

  useEffect(() => {
    void loadAdmin().catch((error: unknown) => notify(errorMessage(error, t), 'error'));
  }, [loadAdmin, notify, t]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    setSaving(true);
    let uploadedImageURL = '';
    try {
      if (imageFile) {
        const uploaded = await api.uploadProductImage(imageFile);
        uploadedImageURL = uploaded.image_url;
      }
      const payload = { ...form, image_url: uploadedImageURL || form.image_url };
      const previousImageURL = editing ? products.find((product) => product.id === editing)?.image_url ?? '' : '';
      if (editing) await api.updateProduct(editing, payload);
      else await api.createProduct(payload);
      if (previousImageURL && previousImageURL !== payload.image_url) void api.deleteProductImage(previousImageURL).catch(() => undefined);
      await loadAdmin();
      await onChanged();
      closeEditor();
      notify(t('admin.product_saved'));
    } catch (error) {
      if (uploadedImageURL) void api.deleteProductImage(uploadedImageURL).catch(() => undefined);
      notify(errorMessage(error, t), 'error');
    } finally {
      setSaving(false);
    }
  };

  const chooseImage = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0];
    event.target.value = '';
    if (!file) return;
    if (file.type !== 'image/jpeg' && file.type !== 'image/png') {
      notify(t('admin.image_type_error'), 'error');
      return;
    }
    if (file.size > 5 * 1024 * 1024) {
      notify(t('admin.image_size_error'), 'error');
      return;
    }
    setImageFile(file);
  };

  const openCreateEditor = () => {
    setEditing(null);
    setForm(emptyProduct);
    setImageFile(null);
    setSlugAdvancedOpen(false);
    setEditorOpen(true);
  };

  const edit = (product: Product) => {
    setEditing(product.id);
    setForm({ slug: product.slug, name: product.name, category_id: product.category_id ?? null, description: product.description, image_url: product.image_url, price: product.price, enabled: product.enabled, sort_order: product.sort_order });
    setImageFile(null);
    setSlugAdvancedOpen(false);
    setEditorOpen(true);
  };

  const toggleProductEnabled = async (product: Product) => {
    setProductToggling(product.id);
    try {
      const updated = await api.setProductEnabled(product.id, !product.enabled);
      setProducts((current) => current.map((item) => item.id === updated.id ? updated : item));
      await onChanged();
      notify(t(updated.enabled ? 'admin.publish_success' : 'admin.unpublish_success'));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setProductToggling(null);
    }
  };

  const deleteProduct = async (product: Product) => {
    try {
      await api.deleteProduct(product.id);
      await Promise.all([loadAdmin(), onChanged()]);
      notify(t('admin.delete_success'));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    }
  };

  const requestDeleteProduct = (product: Product) => {
    setConfirmation({
      title: t('admin.delete_confirm_title'),
      description: t('admin.confirm_delete', { name: product.name }),
      confirmLabel: t('common.delete'),
      tone: 'danger',
      execute: () => deleteProduct(product),
    });
  };

  const refundOrder = async (order: Order) => {
    setOrderRefunding(order.id);
    try {
      const updated = await api.refundOrder(order.id, t('admin.refund_default_reason'));
      setOrderPage((current) => {
        if (!current) return current;
        return {
          ...current,
          items: current.items.map((item) => (item.id === updated.id ? updated : item)),
        };
      });
      notify(t('admin.refund_success'));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setOrderRefunding(null);
    }
  };

  const requestRefundOrder = (order: Order) => {
    setConfirmation({
      title: t('admin.refund_confirm_title'),
      description: t('admin.refund_confirm', { order: order.order_no, amount: order.amount }),
      confirmLabel: t('admin.refund'),
      tone: 'warning',
      execute: () => refundOrder(order),
    });
  };

  const runConfirmation = async () => {
    if (!confirmation) return;
    setConfirming(true);
    try {
      await confirmation.execute();
      setConfirmation(null);
    } finally {
      setConfirming(false);
    }
  };

  return (
    <section className="page-section">
      <div className="admin-layout">
        <div className="admin-main">
          {section === 'products' ? <section className="panel product-list-panel">
            <div className="panel-heading"><span className="panel-heading-total">{t('admin.product_total', { count: products.length })}</span><button className="primary-button compact" type="button" onClick={openCreateEditor}><Plus size={16} />{t('admin.create_product')}</button></div>
            <div className="list-toolbar panel-toolbar">
              <SearchField
                label={t('admin.search_products_label')}
                placeholder={t('admin.search_products_placeholder')}
                value={productSearch}
                onChange={setProductSearch}
              />
            </div>
            {products.length === 0 ? <p className="aside-empty">{t('admin.no_products')}</p> : filteredProducts.length === 0 ? <p className="aside-empty">{t('common.no_search_results')}</p> : (
              <div className="admin-products">
                {productPaging.pagedItems.map((product) => (
                  <article className="admin-product" key={product.id}>
                    <ProductImage alt={product.name} compact src={product.image_url} />
                    <div className="admin-product-copy"><strong>{product.name}</strong><small>{product.category || t('market.uncategorized')} · {product.slug} · {product.price} · {t('admin.saleable_stock', { count: product.stock })}</small></div>
                    <div className="admin-product-actions">
                      <button type="button" onClick={() => edit(product)}>{t('common.edit')}</button>
                      <a
                        className="admin-action-link"
                        href={adminInventoryPath(product.id)}
                        onClick={(event) => {
                          if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
                          event.preventDefault();
                          onViewInventory(product.id);
                        }}
                      >
                        {t('admin.manage_inventory')}
                      </a>
                      <button className="danger-link" type="button" onClick={() => requestDeleteProduct(product)}>{t('common.delete')}</button>
                      <label className="product-status-switch">
                        <input aria-label={t('admin.toggle_product_status', { name: product.name })} checked={product.enabled} disabled={productToggling === product.id} role="switch" type="checkbox" onChange={() => void toggleProductEnabled(product)} />
                        <span aria-hidden="true" className="product-status-track"><span /></span>
                        <span>{product.enabled ? t('admin.published') : t('admin.unpublished')}</span>
                      </label>
                    </div>
                  </article>
                ))}
              </div>
            )}
            {productPaging.total > 0 ? (
              <Pagination
                currentPage={productPaging.page}
                pageCount={productPaging.pageCount}
                pageSize={productPageSize}
                summary={rangeSummary(t, productPaging.from, productPaging.to, productPaging.total)}
                onPageChange={productPaging.setPage}
                onPageSizeChange={(size) => {
                  setProductPageSize(size);
                  productPaging.setPage(1);
                }}
              />
            ) : null}
          </section> : null}

          {section === 'orders' ? <section className="panel admin-orders-panel">
            <div className="list-toolbar panel-toolbar">
              <SearchField
                label={t('admin.search_orders_label')}
                placeholder={t('admin.search_orders_placeholder')}
                value={orderSearch}
                onChange={setOrderSearch}
              />
              <span className="list-toolbar-meta">{t('admin.order_total', { count: orderPage?.total ?? 0 })}</span>
            </div>
            {ordersLoading && !orderPage ? <div className="admin-orders-loading"><RefreshCw size={17} />{t('admin.loading_orders')}</div> : null}
            {!ordersLoading && orderPage?.items.length === 0 ? <p className="aside-empty">{debouncedOrderSearch.trim() ? t('common.no_search_results') : t('admin.no_orders')}</p> : null}
            {orderPage?.items.length ? (
              <div className={`admin-order-table-wrap${ordersLoading ? ' loading' : ''}`}>
                <table className="admin-order-table">
                  <thead><tr><th>{t('admin.order_no')}</th><th>{t('admin.customer')}</th><th>{t('admin.order_product')}</th><th>{t('admin.order_amount')}</th><th>{t('admin.order_status')}</th><th>{t('admin.order_time')}</th><th>{t('admin.order_actions')}</th></tr></thead>
                  <tbody>
                    {orderPage.items.map((order) => (
                      <tr key={order.id}>
                        <td>
                          {orderHasDelivery(order) ? (
                            <a
                              className="admin-order-link"
                              href={adminDeliveryPath(order.id)}
                              title={t('admin.view_delivery')}
                              onClick={(event) => {
                                if (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
                                event.preventDefault();
                                onViewDelivery(order.id);
                              }}
                            >
                              <strong>{order.order_no}</strong>
                              <ChevronRight aria-hidden="true" size={13} />
                            </a>
                          ) : <strong title={t('admin.delivery_unavailable')}>{order.order_no}</strong>}
                        </td>
                        <td>{order.user_email || t('admin.unknown_customer')}</td>
                        <td>
                          <span className="admin-order-product" title={`${order.product_name} × ${order.quantity}`}>
                            <strong>{order.product_name}</strong>
                            <small>×&nbsp;{order.quantity}</small>
                          </span>
                        </td>
                        <td className="admin-order-amount">{formatBalanceAmount(order.amount)}</td>
                        <td className="admin-order-status"><span className={`order-status-badge ${order.status}`}>{statusText(order.status, t)}</span></td>
                        <td>{formatTime(order.created_at, i18n.resolvedLanguage)}</td>
                        <td className="admin-order-actions">
                          {order.status === 'delivered' || order.status === 'paid' ? (
                            <button
                              className="text-button danger-text"
                              disabled={orderRefunding === order.id || ordersLoading}
                              type="button"
                              onClick={() => requestRefundOrder(order)}
                            >
                              {orderRefunding === order.id ? t('admin.refunding') : t('admin.refund')}
                            </button>
                          ) : (
                            <span className="admin-order-action-empty">—</span>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            ) : null}
            {orderPage && orderPage.total > 0 ? (
              <Pagination
                currentPage={Math.floor(orderOffset / orderPageSize) + 1}
                disabled={ordersLoading}
                pageCount={Math.max(1, Math.ceil(orderPage.total / orderPageSize))}
                pageSize={orderPageSize}
                summary={rangeSummary(t, orderPage.offset + 1, Math.min(orderPage.offset + orderPage.items.length, orderPage.total), orderPage.total)}
                onPageChange={(nextPage) => setOrderOffset((nextPage - 1) * orderPageSize)}
                onPageSizeChange={(size) => {
                  setOrderPageSize(size);
                  setOrderOffset(0);
                }}
              />
            ) : null}
          </section> : null}
        </div>
      </div>

      {editorOpen ? (
        <div className="modal-backdrop product-editor-backdrop">
          <div aria-labelledby="product-editor-title" aria-modal="true" className="modal product-editor-modal" role="dialog">
            <div className="modal-heading"><div className="modal-title-group"><span className="modal-icon"><Boxes size={18} /></span><div><h2 id="product-editor-title">{editing ? t('admin.edit_panel') : t('admin.create_panel')}</h2><p>{t('admin.editor_hint')}</p></div></div><button aria-label={t('common.close')} className="modal-close" disabled={saving} title={t('common.close')} type="button" onClick={closeEditor}><X size={17} /></button></div>
            <form className="admin-form product-editor-form" onSubmit={(event) => void submit(event)}>
              <div className="product-editor-body">
                <div className="product-editor-main">
                  <label>{t('admin.product_name')}<input autoFocus required value={form.name} onChange={(event) => setForm({ ...form, name: event.target.value })} /></label>
                  <CategorySelect
                    categories={categories}
                    label={t('admin.category')}
                    value={form.category_id}
                    onChange={(categoryId) => setForm({ ...form, category_id: categoryId })}
                  />
                  <label className="product-description-field">{t('admin.description')}<textarea rows={12} value={form.description} onChange={(event) => setForm({ ...form, description: event.target.value })} /></label>
                  <div className="product-advanced">
                    <button
                      aria-expanded={slugAdvancedOpen}
                      className="product-advanced-toggle"
                      type="button"
                      onClick={() => setSlugAdvancedOpen((open) => !open)}
                    >
                      <span>{t('admin.advanced_options')}</span>
                      <ChevronRight className={slugAdvancedOpen ? 'expanded' : ''} size={15} />
                    </button>
                    {slugAdvancedOpen ? (
                      <label className="product-slug-field">
                        {t('admin.slug')}
                        <input
                          placeholder={editing ? t('admin.slug_placeholder') : t('admin.slug_auto_placeholder')}
                          value={form.slug}
                          onChange={(event) => setForm({ ...form, slug: event.target.value })}
                        />
                        <small>{t('admin.slug_hint')}</small>
                      </label>
                    ) : null}
                  </div>
                </div>

                <aside className="product-editor-side">
                  <div className="product-cover-editor">
                    <span className="product-editor-label">{t('admin.cover')}</span>
                    <div className="product-cover-preview"><ProductImage alt={form.name || t('admin.image_preview')} src={imagePreview || form.image_url} />{imageFile || form.image_url ? <button aria-label={t('admin.remove_image')} className="image-remove" title={t('admin.remove_image')} type="button" onClick={() => { setImageFile(null); setForm({ ...form, image_url: '' }); }}><X size={14} /></button> : null}</div>
                    <label className="image-upload-control">
                      <input accept="image/jpeg,image/png" type="file" onChange={chooseImage} />
                      <span className="image-upload-icon"><UploadCloud size={18} /></span>
                      <span className="image-upload-copy"><strong>{imageFile ? imageFile.name : form.image_url ? t('admin.replace_cover') : t('admin.upload_cover')}</strong><small>{t('admin.image_hint')}</small></span>
                      <span className="image-upload-action">{t('common.choose_file')}</span>
                    </label>
                  </div>
                  <div className="form-row"><label>{t('admin.price')}<input required value={form.price} onChange={(event) => setForm({ ...form, price: event.target.value })} /></label><label>{t('admin.sort_order')}<input type="number" value={form.sort_order} onChange={(event) => setForm({ ...form, sort_order: Number(event.target.value) })} /></label></div>
                  <div className="product-publish-control">
                    <span>{form.enabled ? t('admin.publish_on') : t('admin.publish_off')}</span>
                    <label className="product-status-switch product-editor-status-switch">
                      <input aria-label={t('admin.publish_status')} checked={form.enabled} role="switch" type="checkbox" onChange={(event) => setForm({ ...form, enabled: event.target.checked })} />
                      <span aria-hidden="true" className="product-status-track"><span /></span>
                    </label>
                  </div>
                </aside>
              </div>
              <div className="form-footer product-editor-footer"><div className="editor-actions"><button className="secondary-button" disabled={saving} type="button" onClick={closeEditor}>{t('common.cancel')}</button><button className="primary-button" disabled={saving} type="submit">{saving ? t('admin.saving') : editing ? t('admin.save_changes') : t('admin.create_product')}</button></div></div>
            </form>
          </div>
        </div>
      ) : null}

      {confirmation ? <ConfirmDialog busy={confirming} request={confirmation} onCancel={() => setConfirmation(null)} onConfirm={runConfirmation} /> : null}
    </section>
  );
}

function ConfirmDialog({ busy, request, onCancel, onConfirm }: { busy: boolean; request: ConfirmationRequest; onCancel: () => void; onConfirm: () => Promise<void> }) {
  const { t } = useTranslation();
  return (
    <div className="modal-backdrop confirmation-backdrop">
      <div aria-modal="true" className="modal confirmation-modal" role="alertdialog">
        <div className="modal-body confirmation-body">
          <div className={`confirmation-icon ${request.tone}`}><TriangleAlert size={20} /></div>
          <h2>{request.title}</h2>
          <p>{request.description}</p>
        </div>
        <div className="modal-actions"><button className="secondary-button" disabled={busy} onClick={onCancel}>{t('common.cancel')}</button><button className={`confirm-button ${request.tone}`} disabled={busy} onClick={() => void onConfirm()}>{request.confirmLabel}</button></div>
      </div>
    </div>
  );
}

function ToastNotice({ notice, onClose }: { notice: ToastRequest; onClose: () => void }) {
  const { t } = useTranslation();

  useEffect(() => {
    const timeout = window.setTimeout(onClose, notice.tone === 'success' ? 3200 : 5200);
    return () => window.clearTimeout(timeout);
  }, [notice, onClose]);

  const Icon = notice.tone === 'success' ? CircleCheck : TriangleAlert;
  return (
    <div aria-live={notice.tone === 'error' ? 'assertive' : 'polite'} className={`toast-notice ${notice.tone}`} role={notice.tone === 'error' ? 'alert' : 'status'}>
      <span className="toast-notice-icon"><Icon size={18} /></span>
      <span className="toast-notice-text">{notice.text}</span>
      <button aria-label={t('common.close')} className="toast-notice-close" type="button" onClick={onClose}><X size={15} /></button>
    </div>
  );
}

function InventoryPage({ productId, notify, onBack, onChanged }: { productId: number; notify: Notify; onBack: () => void; onChanged: () => Promise<void> }) {
  const { t } = useTranslation();
  const [product, setProduct] = useState<Product | null>(null);
  const [productMissing, setProductMissing] = useState(false);
  const [inventoryPage, setInventoryPage] = useState<AdminInventoryPage | null>(null);
  const [inventoryFilter, setInventoryFilter] = useState<InventoryFilter>('all');
  const [inventoryPageSize, setInventoryPageSize] = useState(defaultPageSize);
  const [inventoryLoading, setInventoryLoading] = useState(true);
  const [inventoryMutating, setInventoryMutating] = useState<number | null>(null);
  const [inventorySearch, setInventorySearch] = useState('');
  const [importOpen, setImportOpen] = useState(false);
  const [importText, setImportText] = useState('');
  const [importing, setImporting] = useState(false);
  const [confirmation, setConfirmation] = useState<ConfirmationRequest | null>(null);
  const [confirming, setConfirming] = useState(false);

  const refreshProduct = useCallback(async () => {
    const list = await api.adminProducts();
    const matched = list.find((item) => item.id === productId) ?? null;
    setProduct(matched);
    setProductMissing(matched == null);
    return matched;
  }, [productId]);

  useEffect(() => {
    let cancelled = false;
    setProduct(null);
    setProductMissing(false);
    setImportOpen(false);
    setImportText('');
    void refreshProduct()
      .catch((error: unknown) => {
        if (cancelled) return;
        notify(errorMessage(error, t), 'error');
      });
    return () => {
      cancelled = true;
    };
  }, [notify, refreshProduct, t]);

  const loadInventory = useCallback(async (filter: InventoryFilter, offset: number, limit = inventoryPageSize) => {
    setInventoryLoading(true);
    try {
      const page = await api.adminInventory(productId, filter, limit, offset);
      setInventoryPage(page);
      setInventoryFilter(filter);
      setProductMissing(false);
    } catch (error) {
      setInventoryPage(null);
      if (error instanceof ApiError && (error.status === 404 || error.code === 'not_found')) {
        setProduct(null);
        setProductMissing(true);
      } else {
        notify(errorMessage(error, t), 'error');
      }
    } finally {
      setInventoryLoading(false);
    }
  }, [inventoryPageSize, notify, productId, t]);

  useEffect(() => {
    setInventorySearch('');
    setInventoryPage(null);
    setInventoryFilter('all');
    void loadInventory('all', 0);
    // 仅在切换商品时重置列表；翻页/改 pageSize 走 loadInventory 本身
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [productId]);

  useBodyScrollLock(importOpen || confirmation !== null);

  useEffect(() => {
    if (!importOpen && !confirmation) return;
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || confirming || importing) return;
      if (confirmation) setConfirmation(null);
      else if (importOpen) {
        setImportOpen(false);
        setImportText('');
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [confirmation, confirming, importOpen, importing]);

  const filteredInventoryItems = useMemo(() => {
    const items = inventoryPage?.items ?? [];
    return items.filter((item) => matchesQuery(
      inventorySearch,
      item.id,
      item.status,
      item.order_no,
      item.order_id,
      item.payload,
    ));
  }, [inventoryPage?.items, inventorySearch]);

  const closeImport = () => {
    if (importing) return;
    setImportOpen(false);
    setImportText('');
  };

  const importStock = async () => {
    const items = importText.split('\n').map((line) => line.trim()).filter(Boolean);
    if (items.length === 0) {
      notify(t('inventory.import_empty'), 'error');
      return;
    }
    setImporting(true);
    try {
      const result = await api.importInventory(productId, items);
      setImportText('');
      setImportOpen(false);
      await Promise.all([
        loadInventory(inventoryFilter, 0),
        onChanged(),
        refreshProduct(),
      ]);
      notify(t('inventory.import_success', { count: result.imported }));
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setImporting(false);
    }
  };

  const mutateInventory = async (item: AdminInventoryItem, action: 'delete' | 'write-off' | 'restore') => {
    if (!inventoryPage) return;
    setInventoryMutating(item.id);
    try {
      if (action === 'delete') await api.deleteInventory(productId, item.id);
      else if (action === 'write-off') await api.writeOffInventory(productId, item.id);
      else await api.restoreInventory(productId, item.id);
      const nextOffset = inventoryPage.items.length === 1 && inventoryPage.offset > 0
        ? Math.max(0, inventoryPage.offset - inventoryPage.limit)
        : inventoryPage.offset;
      await Promise.all([
        loadInventory(inventoryFilter, nextOffset),
        onChanged(),
        refreshProduct(),
      ]);
    } catch (error) {
      notify(errorMessage(error, t), 'error');
    } finally {
      setInventoryMutating(null);
    }
  };

  const requestInventoryMutation = (item: AdminInventoryItem, action: 'delete' | 'write-off' | 'restore') => {
    const requests = {
      delete: { title: t('inventory.delete_title'), description: t('inventory.confirm_delete', { id: item.id }), label: t('common.delete'), tone: 'danger' as const },
      'write-off': { title: t('inventory.write_off_title'), description: t('inventory.confirm_write_off', { id: item.id }), label: t('inventory.mark_sold'), tone: 'warning' as const },
      restore: { title: t('inventory.restore_title'), description: t('inventory.confirm_restore', { id: item.id }), label: t('inventory.restore'), tone: 'primary' as const },
    };
    const request = requests[action];
    setConfirmation({ title: request.title, description: request.description, confirmLabel: request.label, tone: request.tone, execute: () => mutateInventory(item, action) });
  };

  const runConfirmation = async () => {
    if (!confirmation) return;
    setConfirming(true);
    try {
      await confirmation.execute();
      setConfirmation(null);
    } finally {
      setConfirming(false);
    }
  };

  const productName = product?.name ?? t('inventory.unknown_product');
  const importLineCount = importText.split('\n').map((line) => line.trim()).filter(Boolean).length;
  const pageBusy = importing || inventoryMutating !== null;

  return (
    <section className="page-section inventory-page">
      <div className="section-heading delivery-page-heading inventory-page-heading">
        <div className="delivery-page-title">
          <button aria-label={t('inventory.back_to_products')} className="secondary-button compact delivery-back-button" type="button" onClick={onBack}>
            <ChevronLeft size={15} />
            <span>{t('inventory.back_to_products')}</span>
          </button>
          <div>
            <h1>{t('inventory.detail_title', { name: productName })}</h1>
            <p>{t('inventory.detail_description')}</p>
          </div>
        </div>
        <div className="inventory-page-heading-actions">
          {product ? (
            <span className={`stock ${product.stock ? 'in' : 'out'}`}>
              {product.stock ? t('market.stock', { count: product.stock }) : t('market.out_of_stock')}
            </span>
          ) : null}
          {!productMissing ? (
            <button
              className="primary-button compact"
              disabled={importing}
              type="button"
              onClick={() => setImportOpen(true)}
            >
              <UploadCloud size={15} />
              {t('inventory.import_action')}
            </button>
          ) : null}
        </div>
      </div>

      {productMissing && !inventoryLoading ? (
        <div className="panel delivery-empty-panel">
          <Empty text={t('inventory.product_not_found')} />
          <button className="secondary-button" type="button" onClick={onBack}>{t('inventory.back_to_products')}</button>
        </div>
      ) : (
        <section className="panel inventory-page-panel">
          <div className="inventory-filters">
            {(['all', 'available', 'reserved', 'sold'] as InventoryFilter[]).map((status) => (
              <button
                className={inventoryFilter === status ? 'active' : ''}
                disabled={pageBusy}
                key={status}
                type="button"
                onClick={() => {
                  setInventorySearch('');
                  void loadInventory(status, 0);
                }}
              >
                <span>{inventoryFilterText(status, t)}</span>
                <strong>{inventoryCount(inventoryPage, status)}</strong>
              </button>
            ))}
          </div>
          <div className="list-toolbar panel-toolbar inventory-search-toolbar">
            <SearchField
              label={t('inventory.search_label')}
              placeholder={t('inventory.search_placeholder')}
              value={inventorySearch}
              onChange={setInventorySearch}
            />
          </div>
          {inventoryLoading ? <div className="inventory-loading"><RefreshCw size={18} />{t('inventory.decrypting')}</div> : null}
          {!inventoryLoading && inventoryPage?.items.length === 0 ? <Empty text={t('inventory.empty')} /> : null}
          {!inventoryLoading && inventoryPage && inventoryPage.items.length > 0 && filteredInventoryItems.length === 0 ? <Empty text={t('common.no_search_results')} /> : null}
          {!inventoryLoading && filteredInventoryItems.length > 0 ? (
            <div className="inventory-detail-list">
              {filteredInventoryItems.map((item) => (
                <InventoryLine busy={pageBusy} item={item} key={item.id} onAction={requestInventoryMutation} />
              ))}
            </div>
          ) : null}
          {inventoryPage && inventoryPage.total > 0 ? (
            <Pagination
              currentPage={Math.floor(inventoryPage.offset / inventoryPageSize) + 1}
              disabled={inventoryLoading || pageBusy}
              pageCount={Math.max(1, Math.ceil(inventoryPage.total / inventoryPageSize))}
              pageSize={inventoryPageSize}
              summary={rangeSummary(t, inventoryPage.offset + 1, Math.min(inventoryPage.offset + inventoryPage.items.length, inventoryPage.total), inventoryPage.total)}
              onPageChange={(nextPage) => void loadInventory(inventoryFilter, (nextPage - 1) * inventoryPageSize)}
              onPageSizeChange={(size) => {
                setInventoryPageSize(size);
                void loadInventory(inventoryFilter, 0, size);
              }}
            />
          ) : null}
        </section>
      )}

      {importOpen ? (
        <div className="modal-backdrop">
          <div aria-labelledby="inventory-import-title" aria-modal="true" className="modal inventory-import-modal" role="dialog">
            <div className="modal-heading">
              <div className="modal-title-group">
                <span className="modal-icon"><UploadCloud size={18} /></span>
                <div>
                  <h2 id="inventory-import-title">{t('inventory.import_title')}</h2>
                  <p>{t('inventory.import_description')}</p>
                </div>
              </div>
              <button aria-label={t('common.close')} className="modal-close" disabled={importing} title={t('common.close')} type="button" onClick={closeImport}>
                <X size={17} />
              </button>
            </div>
            <div className="modal-body inventory-import-body">
              <textarea
                autoFocus
                className="inventory-import-input"
                disabled={importing}
                placeholder={t('inventory.import_placeholder')}
                rows={12}
                value={importText}
                onChange={(event) => setImportText(event.target.value)}
              />
            </div>
            <div className="modal-actions inventory-import-modal-actions">
              <span className="inventory-import-meta">
                {importLineCount > 0 ? t('inventory.import_ready', { count: importLineCount }) : t('inventory.import_hint')}
              </span>
              <div className="editor-actions">
                <button className="secondary-button" disabled={importing} type="button" onClick={closeImport}>{t('common.cancel')}</button>
                <button className="primary-button" disabled={importing || importLineCount === 0} type="button" onClick={() => void importStock()}>
                  {importing ? t('inventory.importing') : t('inventory.encrypt_and_import')}
                </button>
              </div>
            </div>
          </div>
        </div>
      ) : null}

      {confirmation ? <ConfirmDialog busy={confirming} request={confirmation} onCancel={() => setConfirmation(null)} onConfirm={runConfirmation} /> : null}
    </section>
  );
}

function InventoryLine({ busy, item, onAction }: { busy: boolean; item: AdminInventoryItem; onAction: (item: AdminInventoryItem, action: 'delete' | 'write-off' | 'restore') => void }) {
  const { t, i18n } = useTranslation();
  const [copied, setCopied] = useState(false);
  const copy = async () => {
    await navigator.clipboard.writeText(item.payload);
    setCopied(true);
    window.setTimeout(() => setCopied(false), 1500);
  };
  const activity = item.sold_at
    ? t('inventory.sold_at', { type: item.order_id ? t('inventory.sold_by_order') : t('inventory.manual_delivery'), time: formatTime(item.sold_at, i18n.resolvedLanguage) })
    : t('inventory.imported_at', { time: formatTime(item.created_at, i18n.resolvedLanguage) });

  return (
    <article className="inventory-detail-row">
      <div className="inventory-item-meta"><span className={`inventory-status ${item.status}`}>{inventoryStatusText(item.status, t)}</span><small>{t('inventory.item_number', { id: item.id })}</small>{item.order_no ? <small>{item.order_no}</small> : item.order_id ? <small>{t('inventory.order_number', { id: item.order_id })}</small> : null}</div>
      <code>{item.payload}</code>
      <div className="inventory-item-side"><small>{activity}</small><div className="inventory-item-actions"><button disabled={busy} onClick={() => void copy()}><Clipboard size={14} />{copied ? t('common.copied') : t('common.copy')}</button>{item.status === 'available' ? <button className="write-off" disabled={busy} onClick={() => onAction(item, 'write-off')}><PackageCheck size={14} />{t('inventory.mark_sold')}</button> : null}{item.status === 'available' ? <button className="delete" disabled={busy} onClick={() => onAction(item, 'delete')}><Trash2 size={14} />{t('common.delete')}</button> : null}{item.status === 'sold' && !item.order_id ? <button className="restore" disabled={busy} onClick={() => onAction(item, 'restore')}><RotateCcw size={14} />{t('inventory.restore')}</button> : null}</div></div>
    </article>
  );
}

function inventoryCount(page: AdminInventoryPage | null, status: InventoryFilter) {
  if (!page) return 0;
  if (status === 'all') return page.counts.available + page.counts.reserved + page.counts.sold;
  return page.counts[status];
}

function inventoryFilterText(status: InventoryFilter, t: TFunction) {
  return t(`status.inventory.${status}`);
}

function inventoryStatusText(status: InventoryStatus, t: TFunction) {
  return t(`status.inventory.${status}`);
}

function ProductImage({ alt, compact = false, src }: { alt: string; compact?: boolean; src: string }) {
  const [failed, setFailed] = useState(false);
  useEffect(() => setFailed(false), [src]);
  const visible = src.trim() !== '' && !failed;
  return (
    <div className={`product-image${compact ? ' compact' : ''}${visible ? ' loaded' : ''}`}>
      {visible ? <img alt={alt} loading="lazy" referrerPolicy="no-referrer" src={src} onError={() => setFailed(true)} /> : <div className="product-image-fallback"><ImageIcon size={compact ? 18 : 28} /><span>{alt.trim().slice(0, 2) || 'AG'}</span></div>}
    </div>
  );
}

function Empty({ text }: { text: string }) {
  return <div className="empty"><ShoppingBag size={28} /><span>{text}</span></div>;
}

function statusText(status: Order['status'], t: TFunction) {
  return t(`status.order.${status}`);
}

/** 已交付，或曾经成功交付后的退款订单，均可查看历史卡密。 */
function orderHasDelivery(order: Pick<Order, 'status' | 'delivered_at'>) {
  if (order.status === 'delivered') return true;
  // 交付失败后的补偿退款没有 delivered_at，不应显示「查看交付」
  return order.status === 'refunded' && Boolean(order.delivered_at);
}

function formatTime(raw: string, language?: string) {
  const locale = language === 'en' ? 'en-US' : 'zh-CN';
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(raw));
}

function formatPurchaseTotal(price: string, quantity: number) {
  const match = price.trim().match(/^(\d+)(?:\.(\d{1,8}))?$/);
  if (!match) return price;
  const scale = 100_000_000n;
  const fraction = (match[2] ?? '').padEnd(8, '0');
  const totalUnits = (BigInt(match[1]) * scale + BigInt(fraction || '0')) * BigInt(quantity);
  const whole = totalUnits / scale;
  const decimal = (totalUnits % scale).toString().padStart(8, '0').replace(/0+$/, '');
  return decimal ? `${whole}.${decimal}` : whole.toString();
}

function formatDisplayPrice(raw: string) {
  const value = raw.trim();
  const match = value.match(/^(\d+)(?:\.(\d+))?$/);
  if (!match) return value;
  const fraction = match[2] ?? '';
  return fraction.length >= 2 ? value : `${match[1]}.${fraction.padEnd(2, '0')}`;
}

function safeDownloadName(raw: string) {
  const normalized = raw.trim().replace(/[^a-zA-Z0-9_-]+/g, '-').replace(/^-+|-+$/g, '');
  return normalized || 'market-order';
}

function errorMessage(error: unknown, t: TFunction) {
  if (error instanceof ApiError) return t(`errors.${error.code}`, { defaultValue: error.message, status: error.status });
  if (error instanceof TypeError) return t('errors.network');
  return error instanceof Error ? error.message : t('common.operation_failed');
}

function useBodyScrollLock(active: boolean) {
  useEffect(() => {
    if (!active) return;
    const previousOverflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    return () => {
      document.body.style.overflow = previousOverflow;
    };
  }, [active]);
}
