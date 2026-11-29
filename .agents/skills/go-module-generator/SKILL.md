---
name: go-module-generator
description: >-
  Generates new Clean Architecture + DDD modules (domain, usecase, infrastructure, delivery, module.go)
  following the strict architectural rules and conventions of made-printing-backend.
  Use whenever adding a new feature, domain entity, CRUD, or module to the Go backend.
---

# Go Clean Architecture & DDD Module Generator

This skill guides generating and registering new single-tenant Clean Architecture + DDD modules in `made-printing-backend`.

## Module Generation Recipe

When generating or scaffolding a module (e.g., `product`, `order`, `reseller`, `cashflow`):

### 1. Layer 1: Domain (`internal/modules/<domain>/domain/`)
Create `<entity>.go` and `errors.go`:
- Define Entity struct with UUID `id` (`string`), domain fields, `money.Money` for monetary fields, and audit timestamps (`created_at`, `updated_at`, `deleted_at`).
- Define constructor `New<Entity>(id string, ...) *<Entity>` that accepts an optional client-generated UUID (falling back to `uuid.NewString()` if empty, for PowerSync compatibility).
- Define `Repository` interface declaring standard methods (`GetByID`, `GetByIDs`, `List`, `GetLookup`, `Create`, `Update`, `Delete`) taking `ctx context.Context`.
- Define sentinel errors in `errors.go`: `var Err<Entity>NotFound = errors.New("<entity> not found")`.
- **FORBIDDEN:** Do NOT import `github.com/gofiber/fiber/v3` or `gorm.io/gorm` in `domain/`.

### 2. Layer 2: Usecase (`internal/modules/<domain>/usecase/`)
Create `<entity>_usecase.go` (split by concern for large domains like `order`):
- Inject repository interfaces, `trx.Manager`, and `*slog.Logger`.
- Always propagate `ctx context.Context` to all repository calls and `slog.*Context(ctx, ...)` logs.
- **Cross-module dependencies:** Inject the foreign domain's repository interface and use batch-fetching (`GetByIDs`). Never cross-module GORM `Preload`.

### 3. Layer 3: Infrastructure (`internal/modules/<domain>/infrastructure/`)
Create `<entity>_model.go` and `<entity>_repository.go`:
- `<Entity>Model` holds GORM tags (`gorm:"column:..."`), `BIGINT` money amounts + `currency`, and `gorm.DeletedAt`.
- Implement `TableName() string`, `ToDomain()`, and `From<Entity>Domain(...)`.
- Repository routes all queries through `trx.GetDB(ctx, r.db)` (`.WithContext(ctx)`).
- Translate `gorm.ErrRecordNotFound` to `domain.Err<Entity>NotFound`.
- In `List()`, run `Count(&total)` then fetch with `.Select(...)` and `.Scopes(params.Paginate())`.

### 4. Layer 4: Delivery (`internal/modules/<domain>/delivery/`)
Create `<entity>_dto.go` and `<entity>_handler.go`:
- Request DTOs with `validate:"..."` tags; Response DTOs omitting internal fields.
- Handler flow:
  1. `c.Bind().Body(&req)` -> `400 INVALID_BODY`
  2. `if ok, err := response.ValidateOrFail(c, req); !ok { return err }` -> `422 VALIDATION_ERROR`
  3. Call usecase with `c.Context()`.
  4. Map domain errors to proper HTTP status codes via `response.Fail`.
  5. Return via `response.Success` or `response.SuccessWithMeta`.
- Add Swagger annotations on each handler (`response.SuccessResponse`, `response.PaginatedResponse`, `response.ErrorResponse`) with `@Tags <domain>` and run `make swag` to generate `docs/api/<domain>/` and initialize/sync `internal/modules/<domain>/VERSION`.
- Register `/lookup` **before** `/:id`, and attach explicit `middleware.RequirePermission(...)` on protected endpoints.

### 5. Module Wiring (`internal/modules/<domain>/module.go`)
Expose a self-contained registration function (e.g., `Register(router fiber.Router, deps ModuleDeps)`) so `internal/bootstrap` stays clean and concise.

### 6. Layer 5: Database Migration (`migrations/`)
Create SQL migration (`make migrate-create name=create_<entities>_table`) matching `<Entity>Model` with `UUID` primary key, indexes, and PowerSync publication update if synced.

### 7. RBAC Permission Registration & Seeder (`cmd/seed/`)
For every new module or sensitive sub-feature (e.g., `orders:cancel`, `orders:refund`):
- Register `<module>:<action>` permissions in the idempotent RBAC permission seeder (`cmd/seed/`).
- Protect the new endpoints with `middleware.RequirePermission(rbacCache, "<module>:<action>")` (leaving `/lookup` on `middleware.Auth` only).
- Run `make seed` to sync the new permissions into the database and `OWNER` role.
