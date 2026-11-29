-- Expense categories table

CREATE TABLE IF NOT EXISTS expense_categories (
    id                  UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    name                VARCHAR(255) NOT NULL,
    "group"             VARCHAR(50)  NOT NULL,
    product_category_id UUID         NULL REFERENCES categories(id) ON DELETE SET NULL,
    sequence            INT          NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ  NULL,

    CONSTRAINT chk_expense_categories_group CHECK ("group" IN ('PRODUCTION', 'OPERATIONAL'))
);

CREATE INDEX IF NOT EXISTS idx_expense_categories_group
    ON expense_categories("group")
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_expense_categories_product_category_id
    ON expense_categories(product_category_id)
    WHERE deleted_at IS NULL AND product_category_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_expense_categories_sequence
    ON expense_categories(sequence)
    WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_expense_categories_deleted_at
    ON expense_categories(deleted_at);
