ALTER TABLE market_products
    DROP CONSTRAINT IF EXISTS market_products_slug_key;

CREATE UNIQUE INDEX IF NOT EXISTS market_products_active_slug
    ON market_products (slug)
    WHERE deleted_at IS NULL;
