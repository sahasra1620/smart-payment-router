CREATE TABLE IF NOT EXISTS gateways (
    id                   VARCHAR(50)     PRIMARY KEY,
    name                 VARCHAR(255)    NOT NULL,
    status               VARCHAR(20)     NOT NULL DEFAULT 'UP',
    priority             INT             NOT NULL DEFAULT 1,
    success_rate         DECIMAL(5,2)    NOT NULL DEFAULT 100.00,
    failure_rate         DECIMAL(5,2)    NOT NULL DEFAULT 0.00,
    average_latency      DECIMAL(10,2)   NOT NULL DEFAULT 0.00,
    request_count        BIGINT          NOT NULL DEFAULT 0,
    last_failure_at      TIMESTAMPTZ,
    supports_upi         BOOLEAN         NOT NULL DEFAULT TRUE,
    supports_cards       BOOLEAN         NOT NULL DEFAULT TRUE,
    supports_net_banking BOOLEAN         NOT NULL DEFAULT TRUE,
    maximum_amount       DECIMAL(12,2)   NOT NULL DEFAULT 500000.00,
    minimum_amount       DECIMAL(12,2)   NOT NULL DEFAULT 1.00,
    created_at           TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    deleted_at           TIMESTAMPTZ,
    CONSTRAINT uq_gateways_name UNIQUE (name)
);

CREATE INDEX IF NOT EXISTS idx_gateways_status   ON gateways(status);
CREATE INDEX IF NOT EXISTS idx_gateways_priority ON gateways(priority);

-- Seed three gateway simulators
INSERT INTO gateways (id, name, status, priority, success_rate, failure_rate, average_latency, supports_upi, supports_cards, supports_net_banking, maximum_amount, minimum_amount)
VALUES
    ('gw_alpha',   'Gateway Alpha',   'UP', 1, 95.00, 5.00,  120.00, TRUE,  TRUE,  TRUE,  1000000.00, 1.00),
    ('gw_beta',    'Gateway Beta',    'UP', 2, 88.00, 12.00, 200.00, TRUE,  TRUE,  FALSE, 500000.00,  1.00),
    ('gw_gamma',   'Gateway Gamma',   'UP', 3, 78.00, 22.00, 350.00, FALSE, TRUE,  TRUE,  250000.00,  1.00)
ON CONFLICT (id) DO NOTHING;
