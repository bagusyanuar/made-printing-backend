# Production Database Migration Plan (Legacy → v2)

Dokumen ini mencatat rencana migrasi data dari database PostgreSQL legacy (`erp-digital-printing-be`) ke database v2 (`made-printing-backend`) agar proses cutover berjalan aman tanpa konflik skema maupun kehilangan data.

---

## 1. Mengapa Tidak Langsung `make migrate-up` ke DB Legacy?

Menjalankan migrasi v2 langsung di atas DB legacy akan menimbulkan konflik karena:
1. **`schema_migrations` berbeda:** DB legacy mencatat versi `1..29`, sedangkan v2 memulai migrasi bersih dari `000001`.
2. **Perubahan tipe data finansial:** Legacy memakai `DECIMAL(15,2)`, sedangkan v2 memakai `BIGINT` + kolom `*_currency` (`VARCHAR(3)`, default `'IDR'`) sesuai standar `pkg/money`.
3. **Standarisasi timestamp:** Beberapa tabel legacy (mis. `suppliers`, `capital_transactions`, `fund_transfers`) memakai `TIMESTAMP` tanpa timezone, sedangkan v2 menstandarkan seluruhnya ke `TIMESTAMPTZ`.
4. **Struktur RBAC baru:** v2 memisahkan `roles`, `permissions`, `role_permissions`, dan `user_roles` (menggantikan kolom tunggal `users.role` di legacy).

---

## 2. Strategi Cutover: Fresh DB v2 + ETL (`cmd/migrate-legacy`)

1. **Siapkan DB baru (`made_printing_v2`):**
   - Jalankan `make migrate-up` untuk membentuk seluruh tabel, constraint, dan index v2.
   - Jalankan `make seed` untuk mengisi `permissions`, default `roles` (`OWNER`, `ADMIN`, `FINANCE`, `CASHIER`, `DESIGNER`, `PRODUCTION`), dan `customer_levels` (`End User`, `Reseller`).
2. **Pengambilan Data Production (`pg_dump` → `pg_restore`, tanpa app cloner/sync live):**
   - Dump DB production legacy secara konsisten menggunakan `pg_dump -Fc` (via SSH tunnel / `docker exec`) lalu restore ke DB staging/clone (`pg_restore --no-owner --no-acl`).
   - Tidak perlu membuat app cloner atau live sync dua arah; jika ada perubahan skema/logic selama development, cukup perbarui migrasi v2 dan mapping di `cmd/migrate-legacy`.
3. **Jalankan Go CLI ETL (`cmd/migrate-legacy`)** yang membaca dari `LEGACY_DB_URL` (DB clone/read-only) dan menulis secara **idempotent** (`ON CONFLICT DO NOTHING`) ke `TARGET_DB_URL`.
4. **Pertahankan seluruh `UUID` primary key** dari DB legacy agar relasi historis transaksi lama tetap 100% utuh.
5. **Cutover Sekali Jalan (Maintenance Window):**
   - Saat hari-H, hentikan sementara transaksi write di app legacy → ambil dump final → jalankan `cmd/migrate-legacy` → verifikasi checklist → arahkan traffic ke backend v2.

---

## 3. Mapping Transformasi Data per Tahap

### Tahap A — Master Data & Auth (Modul yang Sudah Siap)
| Tabel Legacy | Tabel Target v2 | Transformasi / Catatan |
| :--- | :--- | :--- |
| `users` | `users` + `user_roles` | Copy row `users` (UUID tetap); map nilai `users.role` lama ke `user_roles` berdasarkan `roles.code` (`OWNER`, `ADMIN`, `FINANCE`, `CASHIER`, `DESIGNER`, `PRODUCTION`). |
| `categories` | `categories` | Copy langsung (`id`, `name`, `sequence`, `spk_category_id`, `is_production`, timestamps). Normalisasi `sequence` yang `0`/duplikat pada row aktif menjadi `1..N`. |
| `customer_levels` | `customer_levels` | Pertahankan UUID legacy (`End User`: `b3c8f3a3-b26a-4638-b7f2-841a54774844`, `Reseller`: `d2c67ef8-82e4-4d8b-968b-5a1e2f5b6154`). |
| `resellers` | `resellers` | Konversi `ROUND(credit_limit)::BIGINT`, set `credit_limit_currency = 'IDR'`. |
| `suppliers` | `suppliers` | Copy langsung; konversi timestamp ke `TIMESTAMPTZ`; normalisasi `sequence` aktif menjadi `1..N`. |

### Tahap B — Katalog, Transaksi & Keuangan (Diisi Bertahap Saat Modul Selesai)
- **Katalog:** `attributes`, `attribute_options`, `finishings`, `products`, `product_variants`, `product_attribute_values` (best-effort match `attribute_option_id` by `attribute_id` + `value`), `price_tiers`, `bundles` (`DECIMAL` harga → `BIGINT` + `'IDR'`).
- **Keuangan & Transaksi:** `cash_accounts`, `expense_categories`, `orders`, `order_items`, `order_payments`, `cash_flows`, `expenses`, `capitals`, `fund_transfers` (`DECIMAL` nominal → `BIGINT` + `'IDR'`).

---

## 4. Checklist Verifikasi & Cutover

- [ ] **Dry-run di staging** menggunakan dump DB production asli sebelum hari-H.
- [ ] **Verifikasi jumlah baris:** `COUNT(*)` per tabel (termasuk soft-deleted rows) cocok antara legacy dan v2.
- [ ] **Verifikasi finansial:** `SUM(grand_total)`, `SUM(paid_amount)`, dan saldo `cash_accounts` cocok antara legacy dan v2.
- [ ] **Verifikasi sequence aktif:** `categories` & `suppliers` aktif berurutan rapat `1..N` tanpa duplikat.
- [ ] **Rollback plan:** DB legacy tetap utuh dan tidak dimodifikasi selama cutover; jika terjadi kendala, traffic cukup diarahkan kembali ke backend + DB legacy.
