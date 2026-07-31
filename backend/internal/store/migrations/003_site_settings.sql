CREATE TABLE IF NOT EXISTS market_site_settings (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    site_name VARCHAR(80) NOT NULL DEFAULT 'AirGate',
    site_subtitle VARCHAR(80) NOT NULL DEFAULT 'MARKET',
    site_logo TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO market_site_settings (id)
VALUES (1)
ON CONFLICT (id) DO NOTHING;
