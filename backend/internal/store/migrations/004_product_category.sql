ALTER TABLE market_products
    ADD COLUMN IF NOT EXISTS category VARCHAR(80) NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS market_categories (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(80) NOT NULL UNIQUE,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = current_schema()
          AND table_name = 'market_products'
          AND column_name = 'category_id'
    ) THEN
        INSERT INTO market_categories (name)
        SELECT DISTINCT BTRIM(category)
        FROM market_products
        WHERE BTRIM(category) <> ''
        ON CONFLICT (name) DO NOTHING;

        ALTER TABLE market_products
            ADD COLUMN category_id BIGINT REFERENCES market_categories(id) ON DELETE SET NULL;

        UPDATE market_products p
        SET category_id = c.id
        FROM market_categories c
        WHERE BTRIM(p.category) = c.name;
    END IF;
END $$;

-- 分类关系统一由 category_id 维护，清空旧字段可避免删除分类后被再次迁移。
UPDATE market_products SET category = '' WHERE category <> '';

CREATE INDEX IF NOT EXISTS market_categories_enabled_sort
    ON market_categories (enabled, sort_order, id);

CREATE INDEX IF NOT EXISTS market_products_category_id
    ON market_products (category_id, sort_order, id);
