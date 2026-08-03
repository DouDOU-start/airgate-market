ALTER TABLE market_site_settings
    ADD COLUMN IF NOT EXISTS recharge_notices TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[];
