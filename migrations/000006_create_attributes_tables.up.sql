-- Attributes and attribute_options tables

CREATE TABLE IF NOT EXISTS attributes (
    id         UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name       VARCHAR(255) NOT NULL,
    code       VARCHAR(100) NOT NULL,
    value_type VARCHAR(50)  NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ  NULL,

    CONSTRAINT chk_attributes_value_type CHECK (value_type IN ('text', 'number', 'boolean', 'options'))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_attributes_code
    ON attributes(code)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_attributes_value_type
    ON attributes(value_type)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_attributes_deleted_at
    ON attributes(deleted_at);

CREATE TABLE IF NOT EXISTS attribute_options (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    attribute_id UUID         NOT NULL REFERENCES attributes(id) ON DELETE CASCADE,
    value        VARCHAR(255) NOT NULL,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ  NULL
);

CREATE INDEX IF NOT EXISTS idx_attribute_options_attribute_id
    ON attribute_options(attribute_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_attribute_options_deleted_at
    ON attribute_options(deleted_at);
