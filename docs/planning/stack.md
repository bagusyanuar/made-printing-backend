# Stack & Architecture Planning — `made-printing-backend`

> **Status:** Draft / Brainstorming  
> **Tanggal:** 2026-11-28  
> **Repository:** `github.com/bagusyanuar/made-printing-backend`  
> **Referensi Legacy:** `dystopia/go/erp-digital-printing-be`

Dokumen ini merangkum hasil brainstorming awal untuk rewrite backend ERP & POS Digital Printing (`made-printing-backend`), mencakup pemilihan tech stack, perbaikan arsitektur dari versi sebelumnya, perapihan endpoint, observability dengan OpenTelemetry + OpenObserve, serta dukungan offline failover POS dengan PowerSync.

---

## 1. Tech Stack Utama

| Komponen | Pilihan | Catatan |
| :--- | :--- | :--- |
| **Bahasa & Runtime** | Go `1.26.5` | Module `github.com/bagusyanuar/made-printing-backend` |
| **Web Framework** | Fiber v3 | Ringan, cepat, support `StructValidator` & global error handler |
| **Database & ORM** | PostgreSQL + GORM | `wal_level = logical` wajib aktif untuk replikasi PowerSync |
| **Offline-First / POS Failover** | PowerSync | SQLite lokal di POS ↔ PowerSync Service ↔ PostgreSQL + Go Upload API |
| **Observability** | OpenTelemetry → OpenObserve | Traces, Logs, dan Metrics via OTLP (`5080` HTTP / `5081` gRPC) |
| **DB Tracing** | `otelgorm` (`gorm.io/plugin/opentelemetry`) | Menghubungkan query SQL GORM ke trace request HTTP |
| **Logging** | `log/slog` + OTel Log Bridge | Structured log dengan korelasi `trace_id` dan `span_id` |
| **Migrasi DB** | `golang-migrate` (SQL files) | Eksplisit up/down SQL, menghindari `AutoMigrate` di production |
| **Auth & RBAC** | JWT + RBAC (Casbin / Permission-based) | Evaluasi explicit permission per route |
| **Quality & Docs** | `golangci-lint`, Go test, OpenAPI | Linting & unit/integration test sejak awal |

---

## 2. Perbaikan Arsitektur dari Codebase Lama

Dari review terhadap `erp-digital-printing-be`, ada beberapa bottleneck struktur yang akan diperbaiki di rewrite ini:

1. **Pecah God-File per Modul:**
   - Pada versi lama, modul besar seperti `order` menumpuk ribuan baris di satu file per layer (`order_handler.go`, `order_usecase.go`, `order_repository.go`).
   - **Perbaikan:** Pecah berdasarkan sub-concern / fitur (misal: `draft`, `payment`, `status`, `finishing`, `spk`, `report`).
2. **Pisahkan Domain, DB Model, dan HTTP DTO:**
   - Pada versi lama, struct domain langsung membawa tag `gorm:"..."`, `json:"..."`, dan hook `BeforeCreate`, serta `order_usecase.go` memegang `*gorm.DB` secara langsung dan masih memiliki hardcoded UUID.
   - **Perbaikan:** Domain entity bersih dari tag ORM/transport; transaksi lintas repository dibungkus dengan **`TxManager` (Unit of Work)** berbasis `context.Context`.
3. **Self-Contained Module Registration:**
   - Menghindari penumpukan ratusan baris wiring DI di `internal/shared/container/` dan seluruh route di `internal/shared/bootstrap/app.go`.
   - **Perbaikan:** Setiap modul menyediakan registrasi route dan dependency-nya sendiri (`module.go` / `routes.go`).
4. **Typed Error Handling & HTTP Status Code Akurat:**
   - Menghindari handler yang mengembalikan `500 Internal Server Error` untuk semua error usecase.
   - **Perbaikan:** Gunakan sentinel/typed `AppError` di domain (`Validation`, `NotFound`, `Conflict`, `Unauthorized`, `Forbidden`) yang dipetakan otomatis di `GlobalErrorHandler` Fiber.
5. **Presisi Finansial:**
   - Mengganti `float64` pada field nominal uang (harga, subtotal, pembayaran, kas, piutang/hutang) dengan tipe presisi tinggi (`shopspring/decimal` atau minor unit `int64`) untuk mencegah *floating-point rounding bug*.
6. **Explicit RBAC Permission:**
   - Menghindari penebakan resource dari segmen ke-3 path URL (`/api/v1/{resource}`).
   - **Perbaikan:** Gunakan middleware permission eksplisit per route (misal `RequirePerm("orders:pay")`).
7. **Test Coverage:**
   - Menambahkan unit test untuk logika bisnis kritis (perhitungan harga `m2` / `m_lari` / `pcs`, split payment, refund, mutasi kas, serta idempotency sync).

---

## 3. Rencana Perapihan Endpoint

Masalah yang ditemukan di routing lama:
- Resource transaksi operasional tercampur di bawah `/reports/...` (contoh: `/reports/cash-flow/adjustment`, `/reports/cash-flow/accounts`, `/reports/cash-flow/transfers`).
- Endpoint report dan export tersebar di beberapa grup (`/orders/reports/...`, `/expenses/reports/...`, `/expenses/analytics/...`, `/reports/...`).
- Adanya endpoint tumpang tindih/duplikat (contoh: `POST /expenses/:id/payments` vs `POST /expenses/:id/pay`, serta `PATCH` dan `PUT /orders/:id/payments/:payment_id`).
- Penamaan singular vs plural tidak konsisten (`/capital` vs `/users`, `/orders`, `/expenses`).

**Arah Perapihan di Rewrite:**
- Gunakan **plural nouns** secara konsisten untuk resource (`/capitals`, `/cash-accounts`, `/fund-transfers`, `/cash-flows`, `/finishings`, dll).
- Pisahkan tegas antara **Operasional/Transaksi** dengan **Reporting/Analytics** (semua report & export dipusatkan di `/api/v1/reports/...` atau `/analytics/...` secara konsisten).
- Pastikan **satu aksi bisnis = satu endpoint yang jelas** (menghilangkan duplikasi handler/method).
- Definisikan kontrak endpoint di **OpenAPI** agar sinkron dengan tim Frontend/POS.

---

## 4. Observability: OpenTelemetry + OpenObserve

OpenObserve dipilih karena ringan (single-service Rust-based) dan native mendukung protokol **OTLP** untuk Logs, Traces, dan Metrics.

### Rancangan Implementasi
- **Protocol & Endpoint:** Push langsung dari Go OpenTelemetry SDK ke OpenObserve via OTLP/HTTP (`/api/<org>/v1/traces`, `/v1/metrics`, `/v1/logs` dengan `Authorization: Basic ...`, tanpa trailing slash pada base URL) atau OTLP/gRPC (`5081`).
- **Fiber v3 Middleware:** Buat middleware OTel tipis khusus Fiber v3 menggunakan `go.opentelemetry.io/otel` (menghindari inkompatibilitas middleware v2).
- **Propagasi `context.Context`:** Seluruh method handler → usecase → repository wajib meneruskan `ctx` (termasuk `db.WithContext(ctx)` pada GORM) agar span HTTP, span bisnis, dan span SQL (`otelgorm`) tersambung utuh.
- **Log Correlation:** Gunakan `log/slog` + OTel Log Bridge sehingga setiap log membawa `trace_id` dan `span_id`.
- **Graceful Shutdown:** Pastikan `TracerProvider`, `MeterProvider`, dan `LoggerProvider` memanggil `Shutdown(ctx)` saat aplikasi berhenti agar telemetry batch terakhir terkirim.

---

## 5. Offline Failover POS: PowerSync

### Alur Kerja
1. **Downstream (Postgres → POS SQLite):** PostgreSQL menggunakan `wal_level = logical` dan publication `powersync`. PowerSync Service membaca WAL dan mengirim subset data ke SQLite lokal di client POS sesuai **Sync Rules (YAML)** (data katalog, varian, harga customer level, reseller, finishing, transaksi).
2. **Upstream (POS SQLite → Go Backend → Postgres):** Saat offline, POS mencatat transaksi ke SQLite lokal. Saat kembali online, PowerSync SDK memanggil `uploadData()` dan mengirim batch mutasi (`PUT`/`PATCH`/`DELETE`) ke endpoint upload khusus di Go Backend. Go Backend memprosesnya dalam **1 transaksi atomik PostgreSQL** sebelum membalas `200 OK`.

### 4 Aturan Wajib di Go Backend untuk PowerSync
1. **Client-Generated UUID:** Primary key entitas transaksional (`orders`, `order_items`, `order_payments`, `cash_flows`, dll) wajib UUID yang dibuat di client (bukan auto-increment server).
2. **Penomoran Nota/Invoice Offline-Safe:** `JobNumber` / `InvoiceNumber` saat offline harus unik per device/terminal (misal pola prefix kode kasir/terminal + tanggal + short ID) agar nomor pada struk cetak offline tetap konsisten setelah sync ke server.
3. **Sync Handler Harus Lewat Usecase & Idempotent:**
   - Mutasi dari payload sync tidak boleh langsung di-insert mentah tanpa validasi/efek samping bisnis (misal: pembayaran order tetap harus memicu pencatatan `cash_flows` & update status pembayaran secara atomik).
   - Karena PowerSync SDK akan me-retry batch jika jaringan putus sebelum `transaction.complete()`, endpoint sync **wajib idempotent** (deduplikasi berdasarkan `transaction_id` / UUID record) agar tidak terjadi double-entry pada kas atau pembayaran.
4. **Pemisahan Aksi Offline-Safe vs Online-Only:**
   - *Aman offline:* Read katalog/harga, buat order baru, terima pembayaran kasir.
   - *Sebaiknya online-only / butuh conflict rule ketat:* Refund, cancel order yang sedang diproduksi, mutasi transfer antar akun kas, serta concurrent edit order yang sama antara Desainer & Kasir.

---

## 6. Topik Diskusi Lanjutan (Besok)

Berikut poin-poin yang perlu diputuskan pada sesi brainstorming berikutnya:
1. **Platform Client POS:** Web (React/Vite), Mobile/Desktop (Flutter), atau Electron? (Menentukan SDK PowerSync & strategi penyimpanan lokal).
2. **Skala Outlet:** Single-branch vs multi-branch/cabang? (Menentukan desain `branch_id` di schema DB & parameter Sync Rules PowerSync).
3. **Struktur Folder & Modul Final:** Menentukan layout `cmd/`, `internal/` (modul bisnis + `sync` module + `platform/telemetry`), `pkg/`, dan `migrations/`.
4. **Mapping Endpoint Baru:** Daftar lengkap perubahan endpoint dari `erp-digital-printing-be` ke `made-printing-backend`.
5. **Keputusan Teknis Detail:**
   - Tipe data uang (`shopspring/decimal` vs `int64`).
   - Strategi `cmd/printer` (tetap di repo ini atau dipisah).
   - Konfigurasi Docker Compose lokal untuk dev (PostgreSQL logical replication + PowerSync Service + OpenObserve).
