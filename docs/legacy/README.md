# Legacy Reference (`erp-digital-printing-be`)

> **Sumber Referensi:** `/Users/dystopia/go/erp-digital-printing-be` (snapshot dianalisis pada `2026-11-28`, net schema 30 migrasi)  
> **Tujuan:** Menjadi referensi **domain, kontrak API lama, skema database production, dan aturan bisnis** saat melakukan rewrite ke `made-printing-backend`.

> [!WARNING]
> **Jangan menyalin pola arsitektur atau implementasi kode dari repository legacy!**  
> Seluruh kode baru di `made-printing-backend` wajib mengikuti [`AGENTS.md`](../../AGENTS.md) dan [`docs/planning/stack.md`](../planning/stack.md):
> - Clean Architecture murni (domain bebas `gorm` & `fiber`), tidak ada god-file.
> - Transaksi lintas repository melalui `trx.Manager`, bukan `*gorm.DB` di usecase.
> - Gunakan `pkg/money` (`money.Money`) untuk seluruh nominal uang (jangan `float64`) dan `shopspring/decimal` untuk dimensi cetak (`m2`, `m_lari`).
> - Gunakan explicit RBAC permission guards (di legacy, `RBACMiddleware` sempat di-bypass).
> - Pastikan entitas transaksional kompatibel dengan PowerSync (client-generated UUID, offline-safe numbering, idempotency).

---

## Daftar Dokumen Legacy

1. [**Database Schema (`database-schema.md`)**](./database-schema.md)  
   Inventori lengkap 31 tabel hasil akhir migrasi `000001`–`000030`, tipe kolom, constraint, index, catatan ketidaksesuaian dengan DBML lama, serta catatan untuk script migrasi data production.
2. [**HTTP API Endpoints & RBAC (`endpoints-rbac.md`)**](./endpoints-rbac.md)  
   Daftar lengkap seluruh endpoint `/api/v1/...` dan `cmd/printer`, mekanisme JWT & Casbin RBAC legacy, serta daftar endpoint duplikat/inkonsisten yang perlu dirapikan di rewrite.
3. [**Business Rules & Domain Logic (`business-rules.md`)**](./business-rules.md)  
   State machine order, format penomoran (`JOB`, `INV`, `EXP`), rumus pricing & dimensi (`m2`, `m_lari`, `pcs`, `box`, finishing), logika pembayaran/kembalian (`overpaid`), refund, credit limit reseller, mutasi kas (`cash_accounts` & `cash_flows`), P&L, serta peran `cmd/printer`.
