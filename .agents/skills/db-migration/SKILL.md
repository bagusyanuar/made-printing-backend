---
name: db-migration
description: >-
  Manage production-grade database schema migrations, SQL up/down scripts,
  zero-downtime schema evolution, safe PostgreSQL indexing, and PowerSync replication setup.
  Use when adding, altering, or dropping database tables, indexes, and columns.
---

# Production Database Migration Playbook

This skill outlines the standard operating procedure for database schema versioning, writing robust SQL up/down migrations, and maintaining PowerSync replication compatibility in PostgreSQL.

---

## 1. GORM AutoMigrate vs. Production Migrations

* **Standard**: **NEVER** use GORM `AutoMigrate` in production.
* All schema changes MUST use versioned SQL files managed by `golang-migrate` in `migrations/`.

---

## 2. Migration File Conventions

```text
migrations/
├── 000001_create_users_table.up.sql
├── 000001_create_users_table.down.sql
├── 000002_create_orders_table.up.sql
└── 000002_create_orders_table.down.sql
```

* Sequential 6-digit prefix: `000001_`, `000002_`, etc.
* Always create matching `.up.sql` and `.down.sql` pairs.
* Every `.down.sql` must cleanly and idempotently invert `.up.sql`.

---

## 3. SQL Migration Recipes & PowerSync Compatibility

### 3.1 Creating a Table (`.up.sql`)
```sql
CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    uom VARCHAR(50) NOT NULL,
    price BIGINT NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ NULL
);

CREATE INDEX IF NOT EXISTS idx_products_is_active ON products(is_active) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_products_deleted_at ON products(deleted_at);
```

### 3.2 PowerSync Replication Considerations
* Tables synced to offline POS clients MUST have a `UUID PRIMARY KEY` (never `SERIAL`).
* Ensure PostgreSQL is configured with `wal_level = logical`.
* When adding a new synced table, include it in the `powersync` publication (in a dedicated migration or publication update):
```sql
ALTER PUBLICATION powersync ADD TABLE products;
```
* For monetary columns, use `BIGINT NOT NULL DEFAULT 0` (minor/Rupiah units) paired with `currency VARCHAR(3) NOT NULL DEFAULT 'IDR'`.

### 3.3 Inverting the Table (`.down.sql`)
```sql
DROP TABLE IF EXISTS products CASCADE;
```

---

## 4. Zero-Downtime Migration Principles

* **Adding NOT NULL columns:** Add nullable or with `DEFAULT` first, backfill, then apply `NOT NULL`.
* **Renaming columns:** Use Expand-and-Contract across releases rather than direct `RENAME COLUMN` while traffic is live.
* **Safe indexing on large tables:** Use `CREATE INDEX CONCURRENTLY IF NOT EXISTS ...` (outside transaction blocks).

---

## 5. Migration Execution via CLI & Makefile

```bash
# Generate new migration files
migrate create -ext sql -dir migrations -seq create_products_table

# Run all pending migrations
migrate -path migrations -database "$DB_URL" up

# Rollback the last migration
migrate -path migrations -database "$DB_URL" down 1

# Check current migration version
migrate -path migrations -database "$DB_URL" version
```

---

## 6. Migration Review Checklist

- [ ] Does every `.up.sql` have a corresponding idempotent `.down.sql`?
- [ ] Are synced tables using `UUID` primary keys (not `SERIAL`)?
- [ ] Are monetary columns stored as `BIGINT` (never `FLOAT`/`DOUBLE`)?
- [ ] Are soft-delete queries protected with partial indexes (`WHERE deleted_at IS NULL`)?
- [ ] Are newly synced tables added to the `powersync` publication?
