-- Products, product_variants, product_attribute_values, and price_tiers tables

CREATE TABLE IF NOT EXISTS products (
    id                  UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id         UUID         NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    name                VARCHAR(255) NOT NULL,
    sku                 VARCHAR(100) NOT NULL,
    uom                 VARCHAR(50)  NOT NULL,
    base_price          BIGINT       NOT NULL DEFAULT 0,
    base_price_currency VARCHAR(3)   NOT NULL DEFAULT 'IDR',
    sequence            INT          NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ  NULL,

    CONSTRAINT chk_products_uom CHECK (uom IN ('pcs', 'm2', 'm_lari', 'box'))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_products_sku
    ON products(sku)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_products_category_id
    ON products(category_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_products_sequence
    ON products(sequence)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_products_deleted_at
    ON products(deleted_at);

CREATE TABLE IF NOT EXISTS product_variants (
    id                       UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    product_id               UUID         NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    variant_name             VARCHAR(255) NOT NULL,
    additional_cost          BIGINT       NOT NULL DEFAULT 0,
    additional_cost_currency VARCHAR(3)   NOT NULL DEFAULT 'IDR',
    is_default               BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at               TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at               TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at               TIMESTAMPTZ  NULL
);

CREATE INDEX IF NOT EXISTS idx_product_variants_product_id
    ON product_variants(product_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_product_variants_deleted_at
    ON product_variants(deleted_at);

CREATE TABLE IF NOT EXISTS product_attribute_values (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    product_variant_id  UUID        NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    attribute_id        UUID        NOT NULL REFERENCES attributes(id) ON DELETE RESTRICT,
    attribute_option_id UUID        NULL REFERENCES attribute_options(id) ON DELETE RESTRICT,
    value               TEXT        NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_product_attribute_values_variant_id
    ON product_attribute_values(product_variant_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_product_attribute_values_attribute_id
    ON product_attribute_values(attribute_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_product_attribute_values_option_id
    ON product_attribute_values(attribute_option_id)
    WHERE deleted_at IS NULL AND attribute_option_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_product_attribute_values_deleted_at
    ON product_attribute_values(deleted_at);

CREATE TABLE IF NOT EXISTS price_tiers (
    id                      UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    product_variant_id      UUID        NOT NULL REFERENCES product_variants(id) ON DELETE CASCADE,
    customer_level_id       UUID        NOT NULL REFERENCES customer_levels(id) ON DELETE RESTRICT,
    min_qty                 INT         NOT NULL,
    max_qty                 INT         NULL,
    price_per_unit          BIGINT      NOT NULL DEFAULT 0,
    price_per_unit_currency VARCHAR(3)  NOT NULL DEFAULT 'IDR',
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at              TIMESTAMPTZ NULL,

    CONSTRAINT chk_price_tiers_min_qty CHECK (min_qty >= 1),
    CONSTRAINT chk_price_tiers_max_qty CHECK (max_qty IS NULL OR max_qty >= min_qty)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_price_tiers_variant_level_min_qty
    ON price_tiers(product_variant_id, customer_level_id, min_qty)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_price_tiers_variant_level
    ON price_tiers(product_variant_id, customer_level_id)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_price_tiers_deleted_at
    ON price_tiers(deleted_at);
