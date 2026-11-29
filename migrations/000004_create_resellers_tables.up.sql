-- Customer levels and resellers tables

CREATE TABLE IF NOT EXISTS customer_levels (
    id                  UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    name                VARCHAR(100)  NOT NULL,
    discount_percentage DECIMAL(5,2)  NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ   NULL
);

CREATE INDEX IF NOT EXISTS idx_customer_levels_deleted_at
    ON customer_levels(deleted_at);

CREATE TABLE IF NOT EXISTS resellers (
    id                    UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    customer_level_id     UUID         NULL REFERENCES customer_levels(id) ON DELETE RESTRICT,
    name                  VARCHAR(255) NOT NULL,
    email                 VARCHAR(255) NULL,
    phone                 VARCHAR(20)  NULL,
    address               TEXT         NULL,
    credit_limit          BIGINT       NOT NULL DEFAULT 0,
    credit_limit_currency VARCHAR(3)   NOT NULL DEFAULT 'IDR',
    created_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at            TIMESTAMPTZ  NULL,

    CONSTRAINT chk_resellers_credit_limit CHECK (credit_limit >= 0)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_resellers_email
    ON resellers(email)
    WHERE email IS NOT NULL AND deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_resellers_customer_level_id
    ON resellers(customer_level_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_resellers_deleted_at
    ON resellers(deleted_at);
