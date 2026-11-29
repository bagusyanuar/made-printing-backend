-- Suppliers table (standardized with TIMESTAMPTZ and sequence index)

CREATE TABLE IF NOT EXISTS suppliers (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name         VARCHAR(255) NOT NULL,
    contact_name VARCHAR(255) NULL,
    phone        VARCHAR(50)  NULL,
    email        VARCHAR(100) NULL,
    address      TEXT         NULL,
    sequence     INT          NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ  NULL
);

CREATE INDEX IF NOT EXISTS idx_suppliers_sequence
    ON suppliers(sequence, name)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_suppliers_deleted_at
    ON suppliers(deleted_at);
