ALTER TABLE market_products
    ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS market_products_active_sort
    ON market_products (enabled, sort_order, id)
    WHERE deleted_at IS NULL;
