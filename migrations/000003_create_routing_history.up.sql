CREATE TABLE IF NOT EXISTS routing_history (
    id               BIGSERIAL    PRIMARY KEY,
    payment_id       VARCHAR(100) NOT NULL,
    merchant_id      VARCHAR(50)  NOT NULL,
    amount           DECIMAL(12,2) NOT NULL,
    payment_method   VARCHAR(20)  NOT NULL,
    selected_gateway VARCHAR(50)  NOT NULL,
    fallback_gateway VARCHAR(50)  NOT NULL DEFAULT '',
    routing_reason   VARCHAR(50)  NOT NULL,
    retry_count      INT          NOT NULL DEFAULT 0,
    latency_ms       DECIMAL(10,2) NOT NULL DEFAULT 0,
    status           VARCHAR(20)  NOT NULL,
    error_message    TEXT         NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_routing_history_payment_id   ON routing_history(payment_id);
CREATE INDEX IF NOT EXISTS idx_routing_history_merchant_id  ON routing_history(merchant_id);
CREATE INDEX IF NOT EXISTS idx_routing_history_created_at   ON routing_history(created_at DESC);

-- Seed a merchant for local development / testing
INSERT INTO merchants (id, name, preferred_gateway, routing_strategy, retry_count, active)
VALUES
    ('merchant_01', 'Acme Corp',    'gw_alpha', 'preferred',    1, TRUE),
    ('merchant_02', 'Beta Retail',  '',         'success_rate', 2, TRUE),
    ('merchant_03', 'Gamma Stores', '',         'lowest_latency', 1, TRUE)
ON CONFLICT (id) DO NOTHING;
