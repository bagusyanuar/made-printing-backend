# Reference Boundaries: Legacy vs. Architecture Adaptation

Dokumen ini menjadi catatan tegas mengenai **sumber referensi** agar tidak tertukar selama proses rewrite `made-printing-backend`.

---

## 1. Peta Sumber Referensi

| Peran | Repository / Path | Dipakai Untuk | Yang TIDAK Diambil |
| :--- | :--- | :--- | :--- |
| **Legacy Domain & Production DB** | `erp-digital-printing-be` (`/Users/dystopia/go/erp-digital-printing-be`) — diringkas di [`docs/legacy/`](../legacy/README.md) | • Aturan bisnis digital printing (`m2`, `m_lari`, SPK, finishing, split payment, refund, cashflow, P&L)<br>• Skema DB production lama (untuk kompatibilitas & migrasi data)<br>• Inventori endpoint lama (untuk mapping API ke frontend/POS) | • God-file per layer<br>• Tag `gorm`/`json` di struct domain<br>• `float64` untuk uang<br>• `RBACMiddleware` bypass & endpoint duplikat |
| **Code & Architecture Template** | `hanjo-backend` (`/Users/dystopia/projects/hanjo-erp/hanjo-backend`) | • Struktur Clean Architecture + DDD (`cmd/`, `internal/bootstrap`, `internal/config`, `internal/middleware`, `internal/modules/<mod>/{domain,usecase,infrastructure,delivery}`)<br>• Pattern `ToDomain`/`FromDomain` mapper, repository interface, handler DTO + validation, unit test (`package <layer>_test`), `Makefile`, `.air.toml` | • Multi-tenancy (`organization_id`, `brand_id`, `outlet_id`, modul `organization`)<br>• `go.uber.org/zap` + lumberjack (diganti `log/slog` + OTel) |
| **Target Standard (Source of Truth)** | `made-printing-backend` ([`AGENTS.md`](../../AGENTS.md), `.agents/rules/`, `.agents/skills/`) | • **Single-tenant** Digital Printing ERP & POS<br>• `pkg/money` (`money.Money`) + `shopspring/decimal`<br>• `trx.Manager` (`pkg/trx`) untuk transaksi lintas modul<br>• `log/slog` + OpenTelemetry (`otelgorm` + OTLP → OpenObserve)<br>• PowerSync offline-first safety (client UUID, offline numbering, idempotent sync) | — |

---

## 2. Aturan Praktis Saat Mengimplementasikan Modul Baru

1. **Untuk logika bisnis, formula, status, & kompatibilitas data lama:** rujuk [`docs/legacy/`](../legacy/README.md) (`business-rules.md`, `database-schema.md`, `endpoints-rbac.md`).
2. **Untuk struktur folder, gaya penulisan handler/usecase/repo/test:** rujuk `.agents/skills/go-module-generator/SKILL.md` dan adaptasi pola dari `hanjo-backend` (tanpa kolom/filter multi-tenant dan tanpa `zap`).
3. **Jika ada perbedaan antara `hanjo-backend` dan `AGENTS.md` / `.agents/`:** **`AGENTS.md` dan `.agents/` di repo ini selalu menang.**
