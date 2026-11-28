# Legacy Database Schema (`erp-digital-printing-be`)

Ringkasan skema database bersih setelah menelusuri seluruh 30 file migrasi (`000001`–`000030`) serta mencocokkan dengan `docs/databases/*.schema.dbml` dan model GORM di `internal/*/domain/*.go`.

- **PostgreSQL Extension:** `pgcrypto` (diaktifkan di `000001` untuk `gen_random_uuid()`)
- **Total Tabel:** **31** (27 tabel domain/entitas + 3 tabel pivot + 1 tabel Casbin)

---

## Catatan Penting untuk Migrasi Data Production

1. **Primary Keys:** 30 tabel memakai `UUID PRIMARY KEY DEFAULT gen_random_uuid()`. Hanya `casbin_rule` yang memakai `BIGSERIAL PRIMARY KEY`.
2. **Tipe Uang & Dimensi:** Seluruh kolom nominal, persentase, dan dimensi memakai `DECIMAL(15,2)` (atau `DECIMAL(5,2)` pada `discount_percentage`, `DECIMAL(10,2)` pada `length_m`/`width_m`) di SQL dan `float64` di GORM. Saat migrasi ke `made-printing-backend`, konversikan kolom uang ke `money.Money` (minor units) atau tipe presisi yang disepakati tanpa kehilangan pecahan.
3. **Soft Deletes:** Mayoritas tabel memiliki `deleted_at` (`TIMESTAMP WITH TIME ZONE` atau `TIMESTAMP`). **Pengecualian tanpa `deleted_at`:** `permissions`, `cash_accounts`, `casbin_rule`, serta tabel pivot (`user_roles`, `role_permissions`, `order_item_finishings`).
4. **Campuran Tipe Timestamp:** Migrasi `000001`–`000015`, `000017`, `000026`–`000029` memakai `TIMESTAMP WITH TIME ZONE`, sedangkan `000016`, `000019`, `000020` (`suppliers`, `capital_transactions`, `fund_transfers`) memakai `TIMESTAMP` tanpa timezone.
5. **Kolom Sequence:** `categories`, `products` (`000022`), `suppliers` (`000024`), dan `expense_categories` (`000025`) memiliki `sequence INT DEFAULT 0`.
6. **Status / Enum:** Tidak ada `ENUM` atau `CHECK` constraint di PostgreSQL; seluruh status disimpan sebagai `VARCHAR(10)`/`VARCHAR(50)` dan divalidasi di aplikasi.
7. **Hardcoded Seed UUIDs yang direferensikan kode:**
   - Customer level `"End User"`: `b3c8f3a3-b26a-4638-b7f2-841a54774844`
   - Customer level `"Reseller"`: `d2c67ef8-82e4-4d8b-968b-5a1e2f5b6154`
   - Expense category `"Potongan Pembelian"`: `00000000-0000-0000-0000-000000000000` (dipakai untuk item diskon sintetis pada `expenses`)
   - Cash accounts default: `'cash'`, `'transfer'`, `'qris'`
8. **Drift antara DBML vs Migrasi/Kode:** DBML lama belum mencantumkan `orders.cashier_id`, `orders.cancel_reason`, `orders.cancelled_at`, `orders.invoiced_at`, `categories.is_production`, `categories.spk_category_id`, `suppliers.sequence`, `expense_categories.sequence`. Selain itu DBML menulis komentar `DOWN_PAYMENT` pada `orders.payment_status`, padahal kode Go memakai `PARTIAL_PAID`.

---

## 1. User & RBAC

### `users` (`000001`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `username` | `VARCHAR(50)` | `NOT NULL` | — | `UNIQUE` |
| `password` | `VARCHAR(255)` | `NOT NULL` | — | Bcrypt hash |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `roles` (`000002`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `name` | `VARCHAR(50)` | `NOT NULL` | — | `UNIQUE` |
| `description` | `TEXT` | nullable | `NULL` | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `permissions` (`000002`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `name` | `VARCHAR(100)` | `NOT NULL` | — | `UNIQUE` |
| `resource` | `VARCHAR(50)` | `NOT NULL` | — | — |
| `action` | `VARCHAR(20)` | `NOT NULL` | — | — |
| `description` | `TEXT` | nullable | `NULL` | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | Tanpa `deleted_at` |

### `user_roles` (`000002`) — Pivot
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `user_id` | `UUID` | `NOT NULL` | — | `PK`, `FK -> users(id) ON DELETE CASCADE` |
| `role_id` | `UUID` | `NOT NULL` | — | `PK`, `FK -> roles(id) ON DELETE CASCADE` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |

### `role_permissions` (`000002`) — Pivot
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `role_id` | `UUID` | `NOT NULL` | — | `PK`, `FK -> roles(id) ON DELETE CASCADE` |
| `permission_id` | `UUID` | `NOT NULL` | — | `PK`, `FK -> permissions(id) ON DELETE CASCADE` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |

### `casbin_rule` (`000002`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `BIGSERIAL` | `NOT NULL` | sequence | `PRIMARY KEY` |
| `ptype` | `VARCHAR(100)` | nullable | `NULL` | Index `idx_casbin_rule_ptype` |
| `v0` | `VARCHAR(100)` | nullable | `NULL` | Index `idx_casbin_rule_v0` |
| `v1` | `VARCHAR(100)` | nullable | `NULL` | Index `idx_casbin_rule_v1` |
| `v2`–`v5` | `VARCHAR(100)` | nullable | `NULL` | — |

---

## 2. Reseller

### `resellers` (`000003`, `000006`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `customer_level_id` | `UUID` | nullable | `NULL` | `FK fk_resellers_customer_level -> customer_levels(id) ON DELETE RESTRICT` |
| `name` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `email` | `VARCHAR(255)` | nullable | `NULL` | `UNIQUE` |
| `phone` | `VARCHAR(20)` | nullable | `NULL` | — |
| `address` | `TEXT` | nullable | `NULL` | — |
| `credit_limit` | `DECIMAL(15,2)` | nullable | `0` | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Index `idx_resellers_deleted_at` |

---

## 3. Category & Product (EAV, Pricing & Bundling)

### `categories` (`000004`, `000022`, `000023`, `000028`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `name` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `sequence` | `INT` | nullable | `0` | Ditambahkan di `000022` |
| `spk_category_id` | `UUID` | nullable | `NULL` | `FK -> categories(id) ON DELETE SET NULL`; Index `idx_categories_spk_category_id` |
| `is_production` | `BOOLEAN` | `NOT NULL` | `true` | Ditambahkan di `000028` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Index `idx_categories_deleted_at` |

### `customer_levels` (`000005`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `name` | `VARCHAR(100)` | `NOT NULL` | — | — |
| `discount_percentage` | `DECIMAL(5,2)` | `NOT NULL` | `0` | Tidak dipakai di perhitungan harga Go |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `products` (`000005`, `000022`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `category_id` | `UUID` | `NOT NULL` | — | `FK -> categories(id) ON DELETE RESTRICT` |
| `name` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `sku` | `VARCHAR(100)` | `NOT NULL` | — | `UNIQUE` |
| `uom` | `VARCHAR(50)` | `NOT NULL` | — | `pcs`, `m2`, `m_lari`, `box` |
| `base_price` | `DECIMAL(15,2)` | `NOT NULL` | `0` | Tidak dipakai di `CheckPrice` |
| `sequence` | `INT` | nullable | `0` | Ditambahkan di `000022` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `attributes` (`000005`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `name` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `code` | `VARCHAR(100)` | `NOT NULL` | — | `UNIQUE` |
| `value_type` | `VARCHAR(50)` | `NOT NULL` | — | `text`, `number`, `boolean`, `options` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `attribute_options` (`000007`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `attribute_id` | `UUID` | `NOT NULL` | — | `FK -> attributes(id) ON DELETE CASCADE` |
| `value` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `product_variants` (`000005`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `product_id` | `UUID` | `NOT NULL` | — | `FK -> products(id) ON DELETE CASCADE` |
| `variant_name` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `additional_cost` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `is_default` | `BOOLEAN` | `NOT NULL` | `FALSE` | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `product_attribute_values` (`000005`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `product_variant_id` | `UUID` | `NOT NULL` | — | `FK -> product_variants(id) ON DELETE CASCADE` |
| `attribute_id` | `UUID` | `NOT NULL` | — | `FK -> attributes(id) ON DELETE RESTRICT` |
| `value` | `TEXT` | `NOT NULL` | — | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `price_tiers` (`000005`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `product_variant_id` | `UUID` | `NOT NULL` | — | `FK -> product_variants(id) ON DELETE CASCADE` |
| `customer_level_id` | `UUID` | `NOT NULL` | — | `FK -> customer_levels(id) ON DELETE RESTRICT` |
| `min_qty` | `INT` | `NOT NULL` | — | `UNIQUE (product_variant_id, customer_level_id, min_qty)` |
| `max_qty` | `INT` | nullable | `NULL` | — |
| `price_per_unit` | `DECIMAL(15,2)` | `NOT NULL` | — | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `bundles` (`000005`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `name` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `sku` | `VARCHAR(100)` | `NOT NULL` | — | `UNIQUE` |
| `base_price` | `DECIMAL(15,2)` | `NOT NULL` | — | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `bundle_items` (`000005`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `bundle_id` | `UUID` | `NOT NULL` | — | `FK -> bundles(id) ON DELETE CASCADE` |
| `product_variant_id` | `UUID` | `NOT NULL` | — | `FK -> product_variants(id) ON DELETE RESTRICT` |
| `qty` | `INT` | `NOT NULL` | — | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

---

## 4. Order & Transaction

### `finishings` (`000008`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `name` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `price` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `orders` (`000008`, `000026`, `000027`, `000029`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `job_number` | `VARCHAR(100)` | `NOT NULL` | — | `UNIQUE` |
| `invoice_number` | `VARCHAR(100)` | nullable | `NULL` | `UNIQUE` |
| `reseller_id` | `UUID` | nullable | `NULL` | `FK -> resellers(id) ON DELETE RESTRICT` |
| `designer_id` | `UUID` | `NOT NULL` | — | `FK -> users(id) ON DELETE RESTRICT` |
| `cashier_id` | `UUID` | nullable | `NULL` | `FK -> users(id) ON DELETE RESTRICT` |
| `customer_name` | `VARCHAR(255)` | nullable | `NULL` | — |
| `customer_phone` | `VARCHAR(20)` | nullable | `NULL` | — |
| `status` | `VARCHAR(50)` | `NOT NULL` | `'DRAFT'` | `DRAFT`, `PENDING_PAYMENT`, `IN_PRODUCTION`, `READY_FOR_PICKUP`, `COMPLETED`, `CANCELLED`, `REFUND` |
| `payment_status` | `VARCHAR(50)` | `NOT NULL` | `'UNPAID'` | `UNPAID`, `PARTIAL_PAID`, `PAID` |
| `notes` | `TEXT` | nullable | `NULL` | — |
| `total_additional_cost` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `total_product_price` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `grand_total` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `amount_paid` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `cancel_reason` | `TEXT` | nullable | `NULL` | Ditambahkan di `000026` |
| `cancelled_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Ditambahkan di `000026` |
| `invoiced_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Ditambahkan di `000027` |
| `deadline` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Ditambahkan di `000029` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `order_items` (`000008`, `000021`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `order_id` | `UUID` | `NOT NULL` | — | `FK -> orders(id) ON DELETE CASCADE` |
| `product_variant_id` | `UUID` | `NOT NULL` | — | `FK -> product_variants(id) ON DELETE RESTRICT` |
| `uom` | `VARCHAR(50)` | `NOT NULL` | — | — |
| `length_m` | `DECIMAL(10,2)` | nullable | `NULL` | Di-rename dari `length_cm` di `000021` |
| `width_m` | `DECIMAL(10,2)` | nullable | `NULL` | Di-rename dari `width_cm` di `000021` |
| `quantity` | `INT` | `NOT NULL` | — | — |
| `design_file_url` | `TEXT` | nullable | `NULL` | — |
| `production_notes` | `TEXT` | nullable | `NULL` | — |
| `price_per_unit` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `additional_cost` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `subtotal` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `order_item_finishings` (`000008`) — Pivot
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `order_item_id` | `UUID` | `NOT NULL` | — | `PK`, `FK -> order_items(id) ON DELETE CASCADE` |
| `finishing_id` | `UUID` | `NOT NULL` | — | `PK`, `FK -> finishings(id) ON DELETE RESTRICT` |

### `order_payments` (`000009`, `000010`, `000030`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `order_id` | `UUID` | `NOT NULL` | — | `FK -> orders(id) ON DELETE CASCADE` |
| `cashier_id` | `UUID` | `NOT NULL` | — | `FK -> users(id) ON DELETE RESTRICT` |
| `amount` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `payment_method` | `VARCHAR(50)` | `NOT NULL` | — | — |
| `payment_type` | `VARCHAR(50)` | `NOT NULL` | `'UNKNOWN'` | `FULL_PAYMENT`, `DOWN_PAYMENT`, `REPAYMENT`, `REFUND` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Partial indexes di `000030` (`idx_order_payments_order_id`, `idx_order_payments_refund`) |

---

## 5. Cash Flow, Accounts & Capital

### `cash_flows` (`000011`, `000013`, `000014`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `transaction_date` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `reference_type` | `VARCHAR(50)` | `NOT NULL` | — | `ORDER_PAYMENT`, `REFUND`, `CAPITAL_INJECTION`, `CAPITAL_WITHDRAWAL`, `ADJUSTMENT`, `FUND_TRANSFER`, `EXPENSE_PAYMENT` |
| `reference_id` | `UUID` | nullable | `NULL` | Polymorphic ID (tanpa FK DB) |
| `type` | `VARCHAR(10)` | `NOT NULL` | — | `DEBIT`, `CREDIT` |
| `amount` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `payment_method` | `VARCHAR(50)` | `NOT NULL` | — | — |
| `description` | `TEXT` | nullable | `NULL` | — |
| `customer_name` | `VARCHAR(255)` | nullable | `NULL` | Ditambahkan di `000013` |
| `invoice_number` | `VARCHAR(100)` | nullable | `NULL` | Index `idx_cash_flows_invoice_number` |
| `cashier_id` | `UUID` | `NOT NULL` | — | `FK -> users(id) ON DELETE RESTRICT` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `cash_accounts` (`000012`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `name` | `VARCHAR(50)` | `NOT NULL` | — | `UNIQUE`; seeded: `'cash'`, `'transfer'`, `'qris'` |
| `balance` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | Tanpa `deleted_at` |

### `fund_transfers` (`000020`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `transfer_date` | `TIMESTAMP` | `NOT NULL` | `NOW()` | — |
| `from_account_id` | `UUID` | `NOT NULL` | — | `FK -> cash_accounts(id) ON DELETE RESTRICT` |
| `to_account_id` | `UUID` | `NOT NULL` | — | `FK -> cash_accounts(id) ON DELETE RESTRICT` |
| `amount` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `notes` | `TEXT` | nullable | `NULL` | — |
| `cashier_id` | `UUID` | `NOT NULL` | — | `FK -> users(id) ON DELETE RESTRICT` |
| `created_at` | `TIMESTAMP` | `NOT NULL` | `NOW()` | — |
| `updated_at` | `TIMESTAMP` | `NOT NULL` | `NOW()` | — |
| `deleted_at` | `TIMESTAMP` | nullable | `NULL` | Index `idx_fund_transfers_deleted_at` |

### `capital_transactions` (`000019`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `transaction_date` | `TIMESTAMP` | `NOT NULL` | `NOW()` | — |
| `type` | `VARCHAR(50)` | `NOT NULL` | — | `INJECTION`, `WITHDRAWAL` |
| `amount` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `payment_method` | `VARCHAR(50)` | `NOT NULL` | — | — |
| `description` | `TEXT` | nullable | `NULL` | — |
| `created_by` | `UUID` | `NOT NULL` | — | `FK -> users(id) ON DELETE RESTRICT` |
| `created_at` | `TIMESTAMP` | `NOT NULL` | `NOW()` | — |
| `updated_at` | `TIMESTAMP` | `NOT NULL` | `NOW()` | — |
| `deleted_at` | `TIMESTAMP` | nullable | `NULL` | Index `idx_capital_transactions_deleted_at` |

---

## 6. Supplier & Expense

### `suppliers` (`000016`, `000024`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `name` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `contact_name` | `VARCHAR(255)` | nullable | `NULL` | — |
| `phone` | `VARCHAR(50)` | nullable | `NULL` | — |
| `email` | `VARCHAR(100)` | nullable | `NULL` | — |
| `address` | `TEXT` | nullable | `NULL` | — |
| `sequence` | `INT` | nullable | `0` | Ditambahkan di `000024` |
| `created_at` | `TIMESTAMP` | `NOT NULL` | `NOW()` | — |
| `updated_at` | `TIMESTAMP` | `NOT NULL` | `NOW()` | — |
| `deleted_at` | `TIMESTAMP` | nullable | `NULL` | Index `idx_suppliers_deleted_at` |

### `expense_categories` (`000015`, `000017`, `000025`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY`; seeded UUID `00000000-0000-0000-0000-000000000000` untuk potongan pembelian |
| `name` | `VARCHAR(255)` | `NOT NULL` | — | — |
| `group` | `VARCHAR(50)` | `NOT NULL` | — | `PRODUCTION`, `OPERATIONAL` |
| `product_category_id` | `UUID` | nullable | `NULL` | `FK -> categories(id) ON DELETE SET NULL` |
| `sequence` | `INT` | nullable | `0` | Ditambahkan di `000025` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `expenses` (`000015`, direfaktor di `000017`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `expense_number` | `VARCHAR(100)` | nullable di SQL | `NULL` | `UNIQUE` |
| `invoice_number` | `VARCHAR(100)` | nullable | `NULL` | — |
| `supplier_id` | `UUID` | nullable | `NULL` | `FK -> suppliers(id) ON DELETE SET NULL` |
| `vendor_name` | `VARCHAR(255)` | `NOT NULL` | `'Umum'` | — |
| `amount` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `status` | `VARCHAR(50)` | `NOT NULL` | `'PAID'` | `PAID`, `PARTIAL`, `UNPAID` |
| `expense_date` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `description` | `TEXT` | nullable | `NULL` | — |
| `cashier_id` | `UUID` | `NOT NULL` | — | `FK -> users(id) ON DELETE RESTRICT` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Soft delete |

### `expense_items` (`000017`, `000018`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `expense_id` | `UUID` | `NOT NULL` | — | `FK -> expenses(id) ON DELETE CASCADE` |
| `expense_category_id` | `UUID` | `NOT NULL` | — | `FK -> expense_categories(id) ON DELETE RESTRICT` |
| `description` | `VARCHAR(255)` | nullable | `NULL` | — |
| `amount` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Index `idx_expense_items_deleted_at` |

### `expense_payments` (`000017`)
| Column | SQL Type | Nullability | Default | Constraints / Notes |
|---|---|---|---|---|
| `id` | `UUID` | `NOT NULL` | `gen_random_uuid()` | `PRIMARY KEY` |
| `expense_id` | `UUID` | `NOT NULL` | — | `FK -> expenses(id) ON DELETE CASCADE` |
| `amount` | `DECIMAL(15,2)` | `NOT NULL` | `0` | — |
| `payment_date` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `payment_method` | `VARCHAR(50)` | `NOT NULL` | — | — |
| `cashier_id` | `UUID` | `NOT NULL` | — | `FK -> users(id) ON DELETE RESTRICT` |
| `created_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `updated_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `CURRENT_TIMESTAMP` | — |
| `deleted_at` | `TIMESTAMP WITH TIME ZONE` | nullable | `NULL` | Index `idx_expense_payments_deleted_at` |
