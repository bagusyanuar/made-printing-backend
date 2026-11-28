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
├── docs/planning/            # Dokumen perencanaan arsitektur & stack
├── pkg/                      # Shared utilities (contextutil, gormscope, jwt, limiter, money, password, ptr, response, strutil, trx, validator)
├── AGENTS.md                 # Panduan Clean Architecture & DDD untuk AI agent
├── go.mod
└── go.sum
```

> **Catatan:** Layer aplikasi (`cmd/`, `internal/`, `migrations/`) sedang dibangun bertahap mengikuti arsitektur Clean Architecture + DDD di [`AGENTS.md`](./AGENTS.md) dan [`docs/planning/stack.md`](./docs/planning/stack.md).

---

## Setup Project (Device Baru)

### 1. Prasyarat

- **Go** `1.26.5` atau lebih baru
- **uv** (untuk menjalankan `graphify` CLI dan MCP server)
- **PostgreSQL**, **PowerSync Service**, dan **OpenObserve** (dikelola lokal oleh developer)

### 2. Clone & Install Dependencies

```bash
git clone <repo-url>
cd made-printing-backend
go mod download
```

### 3. Verifikasi Package & Test

```bash
go test -race ./...
go build ./...
go vet ./...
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
