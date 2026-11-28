# Legacy HTTP API Endpoints & RBAC (`erp-digital-printing-be`)

Inventori seluruh endpoint API, auth/RBAC, serta inkonsistensi rute pada repository legacy sebagai bahan mapping ke endpoint baru di `made-printing-backend`.

---

## 1. Status Auth & RBAC di Legacy

- **Main API (`cmd/api`)**:
  - Public: `GET /health`, `/api/v1/auth/*` (`login`, `refresh`, `logout`).
  - Protected (`/api/v1/*`): memakai `AuthMiddleware` (validasi Bearer JWT, menaruh `user_id`, `username`, `roles`, `permissions` di `c.Locals`) + `RBACMiddleware`.
  - **Penting:** `RBACMiddleware` di legacy **sedang di-bypass** (`// TODO: Temporary bypass for development`), sehingga Casbin (`configs/rbac_model.conf`) tidak pernah dieksekusi di runtime.
- **Seeded Roles & Permissions (`cmd/seed`)**:
  - Hanya 6 permission yang di-seed: `users:read`, `users:create`, `users:update`, `users:delete`, `products:read`, `products:create`.
  - Roles: `administrator` (`*:*`), `admin` (`users:*`, `products:read`, `products:create`), `designer` (`users:read`, `products:read`).

---

## 2. Daftar Endpoint Legacy

### Health & Auth (Public)
| Method | Full Path | Deskripsi |
|---|---|---|
| `GET` | `/health` | Status service & `APP_VERSION` |
| `POST` | `/api/v1/auth/login` | Login username/password, return `access_token` + set HttpOnly cookie `refresh_token` |
| `POST` | `/api/v1/auth/refresh` | Rotasi `refresh_token` cookie & terbitkan `access_token` baru |
| `POST` | `/api/v1/auth/logout` | Hapus cookie `refresh_token` |

### Profile, Users & RBAC
| Method | Full Path | Deskripsi |
|---|---|---|
| `GET` | `/api/v1/me` | Profil user saat ini |
| `POST` | `/api/v1/users` | Buat user baru (`username`, `password`, `role_ids`) |
| `GET` | `/api/v1/users` | List semua user |
| `GET` | `/api/v1/users/:id` | Detail user by UUID |
| `PUT` | `/api/v1/users/:id` | Update user & role |
| `PUT` | `/api/v1/users/:id/password` | Ganti password user by UUID (tanpa cek password lama di legacy) |
| `DELETE` | `/api/v1/users/:id` | Hapus user |
| `POST` | `/api/v1/rbac/roles` | Buat role (`name`, `description`) |
| `GET` | `/api/v1/rbac/roles` | List role beserta permission |
| `DELETE` | `/api/v1/rbac/roles/:id` | Hapus role & policy Casbin |
| `POST` | `/api/v1/rbac/assign-role` | Assign role ke user |

### Master Data (Resellers, Categories, Attributes, Products, Finishings, Suppliers)
| Method | Full Path | Deskripsi |
|---|---|---|
| `POST` / `GET` | `/api/v1/resellers` | Create & list paginated (`search`) |
| `GET` / `PUT` / `DELETE` | `/api/v1/resellers/:id` | Detail, update, hapus reseller |
| `POST` / `GET` | `/api/v1/categories` | Create & list paginated (`search`, `is_production` default `true` kecuali `"all"`) |
| `PUT` | `/api/v1/categories/reorder` | Bulk reorder urutan kategori |
| `GET` / `PUT` / `DELETE` | `/api/v1/categories/:id` | Detail, update, hapus kategori |
| `PATCH` | `/api/v1/categories/:id/spk-category` | Set/clear parent `spk_category_id` |
| `POST` / `GET` | `/api/v1/attributes` | Create & list paginated (`search`) |
| `GET` / `PUT` / `DELETE` | `/api/v1/attributes/:id` | Detail, update & replace options, hapus attribute |
| `POST` / `GET` | `/api/v1/products` | Create (nested variants/attributes/tiers) & list (`search`, `category_id`, `is_production`) |
| `GET` | `/api/v1/products/check-price` | Cek harga tier (`variant_id`, `customer_level_id`, `qty`) |
| `PUT` | `/api/v1/products/reorder` | Bulk reorder urutan produk |
| `GET` / `PUT` / `DELETE` | `/api/v1/products/:id` | Detail, update nested variants, hapus produk |
| `POST` | `/api/v1/products/:product_id/variants` | Tambah varian ke produk |
| `POST` / `GET` | `/api/v1/finishings` | Create & list opsi finishing |
| `POST` / `GET` | `/api/v1/suppliers` | Create & list paginated (`search`) |
| `PUT` | `/api/v1/suppliers/reorder` | Bulk reorder urutan supplier |
| `GET` / `PUT` / `DELETE` | `/api/v1/suppliers/:id` | Detail, update, hapus supplier |

### Orders, Job Entry, Payments, SPK & Order Reports
| Method | Full Path | Deskripsi |
|---|---|---|
| `POST` | `/api/v1/orders/draft` | Buat order draft baru (`DesignerID` dari user login) |
| `PUT` | `/api/v1/orders/:id` | Update order draft (`DRAFT` / `PENDING_PAYMENT`) |
| `POST` | `/api/v1/orders/submit` | Buat order & langsung submit ke kasir (`PENDING_PAYMENT`) |
| `PUT` | `/api/v1/orders/:id/submit` | Submit draft yang sudah ada ke kasir |
| `POST` | `/api/v1/orders/:id/pay` | Proses pembayaran awal/split/DP & kirim ke produksi (`IN_PRODUCTION`) |
| `POST` | `/api/v1/orders/:id/repay` | Pelunasan cicilan/piutang order |
| `POST` | `/api/v1/orders/:id/refund` | Proses refund order (`payment_method`, `amount`, `reason`) |
| `POST` | `/api/v1/orders/:id/cancel` | Batalkan order (`reason`) |
| `POST` | `/api/v1/orders/:id/merge` | Gabungkan `source_order_id` ke target `:id` |
| `GET` | `/api/v1/orders` | List paginated order dengan multi-filter |
| `GET` | `/api/v1/orders/:id` | Detail order |
| `GET` | `/api/v1/orders/:id/payments` | List riwayat pembayaran order |
| `PATCH` / `PUT` | `/api/v1/orders/:id/payments/:payment_id` | Ubah metode pembayaran (*duplikat PATCH & PUT*) |
| `GET` | `/api/v1/orders/:id/spk` | Data SPK produksi terkelompok berdasarkan kategori (`IsProduction` saja) |
| `PATCH` | `/api/v1/orders/:id/status` | Ubah status produksi order |
| `GET` | `/api/v1/orders/reports/widgets` | KPI laporan order (omset, piutang, belum lunas) |
| `GET` | `/api/v1/orders/reports/sales-widgets` | KPI laporan penjualan (omset, transaksi, qty, SKU) |
| `GET` | `/api/v1/orders/reports/sales-trend` | Tren penjualan (`type=weekly\|monthly\|yearly`) |
| `GET` | `/api/v1/orders/reports/category-sales` | Penjualan per kategori |
| `GET` | `/api/v1/orders/reports/product-sales` | Penjualan per produk/varian (paginated) |
| `GET` | `/api/v1/orders/reports/payment-sales` | Penjualan per metode pembayaran |

### Receivables, Payables, Cash Flow, Capital & Expenses
| Method | Full Path | Deskripsi |
|---|---|---|
| `GET` | `/api/v1/customer-receivables` | Daftar piutang customer aktif |
| `GET` | `/api/v1/customer-receivables/settled` | Daftar invoice lunas |
| `GET` | `/api/v1/customer-receivables/summary` | Ringkasan piutang customer |
| `GET` | `/api/v1/vendor-payables` | Daftar hutang ke vendor/supplier |
| `GET` | `/api/v1/vendor-payables/settled` | Daftar hutang lunas |
| `GET` | `/api/v1/vendor-payables/summary` | Ringkasan hutang vendor |
| `GET` | `/api/v1/reports/cash-flow` | Daftar arus kas (`start_date`, `end_date` wajib) |
| `GET` | `/api/v1/reports/cash-flow/export` | Export arus kas `.xlsx` |
| `GET` | `/api/v1/reports/cash-flow/summary` | Ringkasan arus kas |
| `POST` | `/api/v1/reports/cash-flow/adjustment` | Penyesuaian kas manual |
| `GET` | `/api/v1/reports/cash-flow/accounts` | Daftar saldo akun kas |
| `POST` / `GET` | `/api/v1/reports/cash-flow/transfers` | Buat & list transfer antar akun kas |
| `GET` | `/api/v1/reports/cash-flow/transfers/widgets` | KPI transfer dana |
| `DELETE` | `/api/v1/reports/cash-flow/transfers/:id` | Batalkan transfer dana |
| `POST` / `GET` | `/api/v1/expense-categories` | Create & list kategori pengeluaran (`group`) |
| `PUT` | `/api/v1/expense-categories/reorder` | Reorder kategori pengeluaran |
| `GET` / `PUT` / `DELETE` | `/api/v1/expense-categories/:id` | Detail, update, hapus kategori pengeluaran |
| `POST` / `GET` | `/api/v1/expenses` | Buat pengeluaran (items + payment awal) & list paginated |
| `GET` | `/api/v1/expenses/export` | Export pengeluaran `.xlsx` |
| `GET` | `/api/v1/expenses/reports/widgets` | KPI laporan pengeluaran |
| `GET` | `/api/v1/expenses/reports/category-expenses` | Pengeluaran per kategori |
| `GET` / `DELETE` | `/api/v1/expenses/:id` | Detail & hapus pengeluaran |
| `POST` | `/api/v1/expenses/:id/payments` | Bayar cicilan pengeluaran (`ExpenseHandler.PayInstallment`) |
| `POST` | `/api/v1/expenses/:id/pay` | Bayar hutang pengeluaran (`PayableHandler.PayExpense`) |
| `GET` | `/api/v1/expenses/analytics/summary` | Ringkasan analitik pengeluaran |
| `GET` | `/api/v1/expenses/analytics/by-product-category` | Pengeluaran per kategori produk |
| `POST` / `GET` | `/api/v1/capital` | Catat & list transaksi modal (`INJECTION` / `WITHDRAWAL`) |
| `DELETE` | `/api/v1/capital/:id` | Batalkan transaksi modal |

### Reports, Dashboard & Local Printer Agent
| Method | Full Path | Deskripsi |
|---|---|---|
| `GET` | `/api/v1/reports/sales/export` | Export laporan penjualan `.xlsx` |
| `GET` | `/api/v1/reports/expenses/export` | Export pengeluaran `.xlsx` (*duplikat `/expenses/export`*) |
| `GET` | `/api/v1/reports/profit-loss` | Laporan Laba Rugi (P&L) |
| `GET` | `/api/v1/reports/profit-loss/export` | Export P&L `.xlsx` |
| `GET` | `/api/v1/reports/profit-loss/trend` | Tren P&L multi-bulan (`months`, default `6`) |
| `GET` | `/api/v1/dashboard/widgets` | KPI dashboard |
| `GET` | `/api/v1/dashboard/weekly-revenue` | Grafik pendapatan mingguan |
| `GET` / `POST` / `GET` | `127.0.0.1:9876` (`/health`, `/print`, `/print-test`) | Service Windows lokal `cmd/printer` (ESC/POS bridge, tanpa auth, tanpa DB) |

---

## 3. Daftar Masalah Endpoint Legacy yang Harus Dirapikan di Rewrite

1. **RBAC belum aktif:** `RBACMiddleware` di-bypass, matcher path `pathParts[2]` terlalu kasar untuk nested routes, dan seed permission baru mencakup `users` & `products`.
2. **Endpoint duplikat/tumpang tindih:**
   - `PATCH` vs `PUT /orders/:id/payments/:payment_id`
   - `GET /expenses/export` vs `GET /reports/expenses/export`
   - `POST /expenses/:id/payments` vs `POST /expenses/:id/pay`
3. **Mutasi operasional bercampur di `/reports`:** `/api/v1/reports/cash-flow/accounts`, `/adjustment`, `/transfers` seharusnya terpisah ke resource operasional (`/cash-accounts`, `/cash-flows/adjustments`, `/fund-transfers`).
4. **Laporan tersebar:** Sebagian laporan ada di `/orders/reports/*`, `/expenses/reports/*`, `/expenses/analytics/*`, sebagian lagi di `/reports/*`.
5. **Inkonsistensi penamaan & HTTP method:** Singular `/capital` (seharusnya plural `/capitals`), pembatalan memakai `DELETE` di `/transfers/:id` & `/capital/:id` tapi `POST` di `/orders/:id/cancel`, serta `GET /categories` & `GET /products` diam-diam memfilter `is_production=true` jika parameter tidak dikirim.
6. **Endpoint CRUD belum lengkap:** `/finishings` hanya punya `POST`/`GET`, dan `/variants` hanya punya `POST /products/:product_id/variants`.
