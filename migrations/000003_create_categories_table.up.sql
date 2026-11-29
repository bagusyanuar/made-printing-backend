-- Categories table (product & SPK grouping master data)

CREATE TABLE IF NOT EXISTS categories (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    sequence        INT          NOT NULL DEFAULT 0,
    spk_category_id UUID         NULL REFERENCES categories(id) ON DELETE SET NULL,
    is_production   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ  NULL
);

CREATE INDEX IF NOT EXISTS idx_categories_sequence
    ON categories(sequence, name)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_categories_is_production
    ON categories(is_production)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_categories_spk_category_id
    ON categories(spk_category_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_categories_deleted_at
    ON categories(deleted_at);
