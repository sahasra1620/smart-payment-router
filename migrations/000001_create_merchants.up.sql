CREATE TABLE IF NOT EXISTS merchants (
    id                VARCHAR(50)  PRIMARY KEY,
    name              VARCHAR(255) NOT NULL,
    preferred_gateway VARCHAR(50)  NOT NULL DEFAULT '',
    routing_strategy  VARCHAR(50)  NOT NULL DEFAULT 'success_rate',
    retry_count       INT          NOT NULL DEFAULT 1,
    active            BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_merchants_active ON merchants(active);
