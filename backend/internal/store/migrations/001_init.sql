CREATE TABLE IF NOT EXISTS market_sessions (
    id BIGSERIAL PRIMARY KEY,
    token_hash CHAR(64) NOT NULL UNIQUE,
    user_sub VARCHAR(64) NOT NULL,
    email VARCHAR(320) NOT NULL,
    name VARCHAR(160) NOT NULL DEFAULT '',
    role VARCHAR(32) NOT NULL DEFAULT 'user',
    access_token_enc TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS market_sessions_expires_at
    ON market_sessions (expires_at);

CREATE TABLE IF NOT EXISTS market_products (
    id BIGSERIAL PRIMARY KEY,
    slug VARCHAR(120) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    price_units BIGINT NOT NULL CHECK (price_units > 0),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS market_products_enabled_sort
    ON market_products (enabled, sort_order, id);

CREATE TABLE IF NOT EXISTS market_orders (
    id BIGSERIAL PRIMARY KEY,
    order_no VARCHAR(64) NOT NULL UNIQUE,
    user_sub VARCHAR(64) NOT NULL,
    user_email VARCHAR(320) NOT NULL,
    product_id BIGINT NOT NULL REFERENCES market_products(id) ON DELETE RESTRICT,
    product_name VARCHAR(200) NOT NULL,
    unit_price_units BIGINT NOT NULL CHECK (unit_price_units > 0),
    quantity INTEGER NOT NULL CHECK (quantity > 0 AND quantity <= 100),
    amount_units BIGINT NOT NULL CHECK (amount_units > 0),
    status VARCHAR(32) NOT NULL,
    core_debit_id VARCHAR(96) NOT NULL DEFAULT '',
    core_refund_id VARCHAR(96) NOT NULL DEFAULT '',
    failure_reason VARCHAR(500) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    paid_at TIMESTAMPTZ,
    delivered_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,
    refunded_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS market_orders_user_created
    ON market_orders (user_sub, created_at DESC);
CREATE INDEX IF NOT EXISTS market_orders_status_created
    ON market_orders (status, created_at);

CREATE TABLE IF NOT EXISTS market_inventory_items (
    id BIGSERIAL PRIMARY KEY,
    product_id BIGINT NOT NULL REFERENCES market_products(id) ON DELETE RESTRICT,
    payload_enc TEXT NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'available',
    order_id BIGINT REFERENCES market_orders(id) ON DELETE SET NULL,
    reserved_until TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sold_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS market_inventory_product_status
    ON market_inventory_items (product_id, status, id);
CREATE INDEX IF NOT EXISTS market_inventory_order
    ON market_inventory_items (order_id);

