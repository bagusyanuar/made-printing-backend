# `made-printing-backend`

Backend **Digital Printing ERP** dan **offline-first POS** (single-tenant) yang dibangun dengan Go, Fiber v3, PostgreSQL + GORM, OpenTelemetry (OpenObserve), dan PowerSync.

---

## Tech Stack

- **Bahasa & Runtime:** Go `1.26.5` (`github.com/bagusyanuar/made-printing-backend`)
- **HTTP Framework:** Fiber v3
- **Database & ORM:** PostgreSQL + GORM (`wal_level = logical` untuk replikasi PowerSync)
- **Offline Sync POS:** PowerSync
- **Observability:** OpenTelemetry (Traces, Metrics, Logs) → OpenObserve + `log/slog`
- **Validasi & Keuangan:** `go-playground/validator/v10`, `shopspring/decimal`, `pkg/money`

---

## Struktur Repository Saat Ini

```text
├── .agents/                  # Rules, skills, workflows, dan workspace plugin Antigravity
├── cmd/api/                  # HTTP server entry point (config, slog, graceful shutdown)
├── docs/
│   ├── legacy/               # Referensi schema, endpoint, dan aturan bisnis legacy
│   └── planning/             # Dokumen perencanaan arsitektur & stack
├── internal/
│   ├── bootstrap/            # Setup Fiber v3, global middlewares, dan base routes
│   └── config/               # Viper .env & environment variable config loader
├── pkg/                      # Shared utilities (contextutil, gormscope, jwt, limiter, money, password, ptr, response, strutil, trx, validator)
├── .air.toml                 # Konfigurasi live reload (Air)
├── .env.example              # Template environment variables
├── AGENTS.md                 # Panduan Clean Architecture & DDD untuk AI agent
├── Makefile                  # Shortcut command (dev, run, test, migrate, swag, graphify)
├── go.mod
└── go.sum
```

> **Catatan:** Modul bisnis (`internal/modules/`), `internal/telemetry/`, dan `migrations/` sedang dibangun bertahap mengikuti arsitektur Clean Architecture + DDD di [`AGENTS.md`](./AGENTS.md) dan [`docs/planning/stack.md`](./docs/planning/stack.md).

---

## Setup Project (Device Baru)

### 1. Prasyarat

- **Go** `1.26.5` atau lebih baru
- **uv** (untuk menjalankan `graphify` CLI dan MCP server)
- **Air** (`github.com/air-verse/air`, opsional untuk live reload saat development)
- **golang-migrate** (`migrate` CLI, untuk menjalankan SQL migrations)
- **PostgreSQL**, **PowerSync Service**, dan **OpenObserve** (dikelola lokal oleh developer)

### 2. Clone, Konfigurasi `.env`, & Install Dependencies

```bash
git clone <repo-url>
cd made-printing-backend
cp .env.example .env
go mod download
```

Sesuaikan nilai di `.env` (port, koneksi PostgreSQL, OTel, CORS) sesuai environment lokal kamu.

### 3. Menjalankan Server

```bash
# Dengan live reload (Air, konfigurasi di .air.toml)
make dev

# Atau jalankan langsung tanpa Air
make run
```

Cek endpoint liveness probe di `http://localhost:8080/health/live` (sesuai `APP_PORT` di `.env`).

### 4. Verifikasi & Shortcut Makefile

```bash
make test     # Jalankan seluruh unit test dengan race detector
make vet      # Jalankan go vet
make build    # Build binary ke bin/server
make help     # Lihat semua shortcut (migrate-*, swag, lint, graph-update, dll)
```

---

## Setup Graphify + Antigravity (Whole-App Context)

Repository ini menggunakan **Graphify** agar agent Antigravity langsung memiliki konteks arsitektur aplikasi di setiap sesi tanpa perlu melakukan scan ulang codebase dari awal.

### 1. Install Graphify CLI (sekali per device)

```bash
uv tool install graphifyy
```

### 2. Pasang Integrasi Antigravity & Git Hooks

Jalankan di root repository:

```bash
graphify antigravity install
graphify hook install
```

Perintah di atas melakukan:
- Menyiapkan rule always-on [`.agents/rules/graphify.md`](./.agents/rules/graphify.md) dan workflow [`.agents/workflows/graphify.md`](./.agents/workflows/graphify.md).
- Memasang git hook `post-commit` & `post-checkout` di `.git/hooks/` (lokal, tidak ikut ter-push ke Git) serta merge driver di [`.gitattributes`](./.gitattributes) agar graph otomatis ter-update saat commit atau pindah branch.

### 3. Build Knowledge Graph

Folder `graphify-out/` di-ignore di [`.gitignore`](./.gitignore) agar artifact graph tidak mengotori repository. Setelah `git clone`, build ulang 1x di awal:

- **Opsi cepat (kode Go saja, tanpa LLM):**
  ```bash
  graphify update .
  ```
- **Opsi lengkap (kode + dokumentasi/rules):**
  Jalankan `/graphify` di chat Antigravity.

### 4. Workspace MCP Server (Khusus Repo Ini)

Agar MCP `graphify` hanya aktif untuk repository ini dan tidak bentrok dengan project lain:

1. Pastikan file konfigurasi global `~/.gemini/antigravity/mcp_config.json` **tidak** menyimpan path `graph.json` yang hardcoded ke repo lain.
2. Salin template config MCP lokal (file `mcp_config.json` sudah di-ignore di `.gitignore` karena berisi path absolut per device):
   ```bash
   cp .agents/plugins/graphify/mcp_config.example.json .agents/plugins/graphify/mcp_config.json
   ```
3. Sesuaikan `command` (misal `/opt/homebrew/bin/uv` di macOS Homebrew jika `uv` tidak ada di PATH GUI) dan ganti `/ABSOLUTE/PATH/TO/made-printing-backend/graphify-out/graph.json` di `.agents/plugins/graphify/mcp_config.json` dengan path absolut repo di device kamu.
4. Reload MCP server di Antigravity (atau buka sesi chat baru) dan pastikan server `graphify_graphify` aktif.

### Perintah Graphify Sehari-hari

```bash
graphify update .            # Update incremental graph (AST-only, tanpa LLM)
graphify hook status         # Cek status git post-commit / post-checkout hook
graphify query "<topik>"     # Query graph langsung dari terminal
```
