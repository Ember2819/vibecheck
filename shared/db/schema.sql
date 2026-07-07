CREATE TABLE IF NOT EXISTS api_keys (
    id          SERIAL PRIMARY KEY,
    key_hash    TEXT NOT NULL UNIQUE,
    tier        TEXT NOT NULL DEFAULT 'free',
    active      BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    customer_id TEXT
);

CREATE INDEX idx_api_keys_key_hash ON api_keys(key_hash);

CREATE TABLE IF NOT EXISTS usage_logs (
    id          SERIAL PRIMARY KEY,
    api_key_id  INTEGER REFERENCES api_keys(id),
    url         TEXT NOT NULL,
    score       INTEGER,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_usage_logs_api_key_id ON usage_logs(api_key_id);
CREATE INDEX idx_usage_logs_created_at ON usage_logs(created_at);

CREATE TABLE IF NOT EXISTS reports_cache (
    id              SERIAL PRIMARY KEY,
    normalized_url  TEXT NOT NULL UNIQUE,
    report_json     JSONB NOT NULL,
    cached_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL DEFAULT NOW() + INTERVAL '1 hour'
);

CREATE INDEX idx_reports_cache_url ON reports_cache(normalized_url);
CREATE INDEX idx_reports_cache_expires ON reports_cache(expires_at);

CREATE TABLE IF NOT EXISTS subscriptions (
    id              SERIAL PRIMARY KEY,
    api_key_id      INTEGER REFERENCES api_keys(id),
    stripe_sub_id   TEXT NOT NULL UNIQUE,
    tier            TEXT NOT NULL,
    status          TEXT NOT NULL,
    current_period_start TIMESTAMPTZ,
    current_period_end   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
