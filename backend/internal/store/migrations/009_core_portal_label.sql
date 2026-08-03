ALTER TABLE market_site_settings
    ADD COLUMN IF NOT EXISTS core_portal_label VARCHAR(80) NOT NULL DEFAULT '';
