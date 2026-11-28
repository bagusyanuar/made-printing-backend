---
name: go-best-practices
description: >-
  Apply high-performance, robust, and idiomatic Go and GORM best practices.
  Use when writing, refactoring, optimizing database queries, auditing memory allocations,
  or ensuring concurrency safety in Go backend code.
---

# Go & GORM Best Practices Playbook

Actionable guidelines and code patterns for Go, Fiber v3, GORM, PostgreSQL, and OpenTelemetry in `made-printing-backend`.

---

## 1. Database & GORM Optimization

### 1.1 Eliminate N+1 Queries (Batch Fetching)
* **Never** issue database queries inside a loop.
* Collect foreign IDs, query once with `GetByIDs(ctx, ids)`, and map in memory for O(1) lookup.

### 1.2 Bulk Insert with `CreateInBatches`
* Use `r.getDB(ctx).CreateInBatches(items, 100)` instead of `Create` inside loops.

### 1.3 Selective Projection (`SELECT`)
* Avoid `SELECT *`; specify columns with `.Select(...)`.

### 1.4 Database Indexing Conventions
* Index frequently filtered, sorted, or joined columns and `deleted_at` on soft-deleted tables.

### 1.5 Safe Atomic Transactions via `trx.Manager`
* Orchestrate multi-step / cross-module writes inside `uc.txManager.Execute(ctx, func(txCtx context.Context) error { ... })`.
* In repositories, always obtain `*gorm.DB` via `trx.GetDB(ctx, r.db)`.

### 1.6 Mandatory Context Propagation
* Every GORM call **must** propagate `ctx` via `trx.GetDB(ctx, r.db)` (`.WithContext(ctx)`). This enables prompt query cancellation and links SQL child spans in OpenTelemetry (`otelgorm`).

---

## 2. Go Memory & CPU Optimization

* **Slice & Map Pre-allocation:** Initialize with known capacity (`make([]T, 0, len(src))`, `make(map[string]T, len(src))`).
* **String Concatenation:** Use `strings.Builder` in loops.
* **Pointer vs Value Semantics:** Pass small immutable structs by value; use pointers for large structs or mutated state.

---

## 3. Concurrency & Goroutine Safety

* **Panic Recovery:** Every background goroutine MUST have `defer recover()` logging via `slog.ErrorContext`.
* **Context Detachment for Background Work:** Never pass a request-scoped Fiber `c.Context()` directly into a detached background goroutine after the HTTP response returns — copy trace context (`trace.SpanContextFromContext`) onto `context.WithoutCancel(ctx)` or `context.Background()`.
* **Structured Concurrency:** Prefer `golang.org/x/sync/errgroup` with context cancellation.

---

## 4. Defensive Coding & Financial Precision

* **Sentinel Errors & Wrapping:** Wrap with `%w` and translate `gorm.ErrRecordNotFound` to domain sentinel errors.
* **Never Swallow Errors:** Handle, log with `ctx`, or return errors.
* **Financial Precision:** Never use `float32` or `float64` for money. Use `money.Money` (`github.com/bagusyanuar/made-printing-backend/pkg/money`) for monetary totals and `shopspring/decimal` for fractional printing dimensions (`m2`, `m_lari`) prior to rounding into `money.Money`.

---

## 5. Review Checklist

- [ ] Are all GORM calls routed through `trx.GetDB(ctx, r.db)` / `.WithContext(ctx)`?
- [ ] Are all loops free from DB queries (no N+1)?
- [ ] Are slices and maps preallocated where size is known?
- [ ] Do background goroutines recover panics and avoid reusing recycled `fasthttp` context?
- [ ] Are monetary calculations using `money.Money` (and `decimal` for printing dimensions)?
