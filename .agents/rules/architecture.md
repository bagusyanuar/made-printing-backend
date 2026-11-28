# Clean Architecture & DDD Guidelines

This project implements Clean Architecture and Domain-Driven Design (DDD) in Golang using Fiber v3, GORM (PostgreSQL), OpenTelemetry (OpenObserve), and PowerSync for offline POS failover.

`made-printing-backend` is a **single-tenant** Digital Printing ERP & POS backend (no `organization_id`, `brand_id`, or `outlet_id` scoping).

## 1. Core Principles

*   **Dependency Rule**: Dependencies point inward. Inner layers know nothing about outer layers.
*   **Domain (Center)** has zero external dependencies (no Fiber, no GORM, no OTel SDK).
*   **Usecase/Application** layer only knows about the Domain layer, `pkg/trx`, `pkg/money`, and `log/slog` (via `ctx`). It must not import Fiber or GORM directly.
*   **Infrastructure & Delivery** are the outermost layers that connect the outside world (HTTP, DB, PowerSync, OTLP) into the system.

## 2. Directory Structure

Use a *Domain/Feature* based structure to keep the codebase modular:

```text
├── cmd
│   ├── api
│   │   └── main.go                 # HTTP server entry point (signals, graceful shutdown, OTel flush)
│   └── seed
│       └── main.go                 # Database seeding entry point
├── internal
│   ├── bootstrap                   # App setup, global middlewares, OpenAPI docs, and module registration
│   ├── config                      # Application configuration (.env, Viper, PostgreSQL + otelgorm setup)
│   ├── telemetry                   # OpenTelemetry setup (Tracer, Meter, Logger providers -> OpenObserve)
│   ├── middleware                  # Fiber middlewares (OTel, Auth, RBAC, CORS, Recovery, Rate Limit)
│   └── modules                     # Domain/Context separation (DDD)
│       └── [domain_name]           # e.g., auth, user, rbac, product, reseller, order, cashflow, sync
│           ├── module.go           # Self-contained DI wiring & route registration for this module
│           ├── domain              # Layer 1: Core Business (Entities, Repo Interfaces, Sentinel Errors)
│           ├── usecase             # Layer 2: Application Business Rules & Usecase DTOs
│           ├── infrastructure      # Layer 3: GORM Models, Repositories, External Adapters
│           └── delivery            # Layer 4: Fiber HTTP Handlers, Request/Response DTOs, Routes
├── pkg                             # Shared utilities (trx, money, response, validator, jwt, contextutil, etc.)
└── migrations                      # Raw SQL up/down migrations (PostgreSQL + PowerSync publication)
```

Not every module needs all four layers — skip a layer that has nothing to do rather than scaffolding an empty one. Every module with HTTP routes should expose a `module.go` (or `RegisterRoutes`) so `internal/bootstrap` stays concise as the number of modules grows.

## 3. Layer 1: Domain

Path: `internal/modules/[domain_name]/domain/`

The heart of the application. Contains pure business entities, value objects, and contracts (interfaces).

**Rules:**
*   **FORBIDDEN** to import `github.com/gofiber/fiber/v3` or `gorm.io/gorm` in this layer.
*   Must only contain pure Golang `struct`s (Entities), standard data types (or `pkg/money`), and domain-level sentinel errors (`errors.go`).
*   Declare **Repository Interfaces** (DB Contracts) here.

## 4. Layer 2: Usecase / Application

Path: `internal/modules/[domain_name]/usecase/`

Contains application business logic flow. Connects the Delivery layer to the Repository layer.

**Rules:**
*   **FORBIDDEN** to import `github.com/gofiber/fiber/v3` or `gorm.io/gorm`.
*   Use `trx.Manager` (`pkg/trx`) for atomic multi-step or cross-module transactions; never hold `*gorm.DB`.
*   Accept inputs as DTOs or domain entities and return domain entities or DTO responses.
*   Depend on **Interfaces** (from Domain layer), not concrete implementations.
*   Always accept `context.Context` as the first argument in every method and propagate it to every repository and logger call.
*   Keep usecases focused by business concern (split large modules such as `order` into separate usecase files/structs like draft, payment, status, reporting instead of one giant file).

## 5. Layer 3: Infrastructure / Repository

Path: `internal/modules/[domain_name]/infrastructure/`

Technical implementations for database persistence and external integrations.

**Rules:**
*   This is the place for **GORM** (`*gorm.DB`), `trx.GetDB(ctx, r.db)`, and database-specific logic.
*   Implements the interfaces declared in `domain/`.
*   Always propagate `ctx` via `.WithContext(ctx)` (or `trx.GetDB(ctx, r.db)`) so OTel SQL spans (`otelgorm`) and request cancellation work automatically.

## 6. Layer 4: Delivery / Handler

Path: `internal/modules/[domain_name]/delivery/`

The outermost layer that interacts directly with clients via HTTP.

**Rules:**
*   This is the place for **Fiber** (`fiber.Ctx`).
*   Primary tasks:
    1. Parse JSON body/params/query into Request DTOs.
    2. Validate input using `response.ValidateOrFail(c, req)`.
    3. Call the Usecase passing `c.Context()` and DTOs.
    4. Map Domain/Usecase errors to HTTP status codes (or delegate to centralized error mapping).
    5. Return JSON using `pkg/response`.
*   **FORBIDDEN** to place business logic or database queries here.
*   Keep handlers split by sub-feature in large modules (avoid 1000+ line god-files).

## 7. Cross-Module Composition (No Cross-Module GORM Associations)

When one module's entity references another's by foreign key (e.g. `order.reseller_id` -> `resellers.id`), **never** use GORM `Preload()` across module boundaries.

**Established Pattern:**
1. **Depend on the foreign Repository interface in the Usecase:**
   Inject `resellerdomain.ResellerRepository` into `OrderUsecase`.
2. **Define a minimal summary type in the owning module's Domain layer:**
   `order/domain` defines `ResellerSummary{ID, Name, CustomerLevelID}`.
3. **Wrap in a `With`-suffixed composite type:**
   `OrderWithDetails{*Order, Reseller *ResellerSummary, Designer *UserSummary}`.
4. **Batch-fetch for list endpoints (`GetByIDs`):**
   Collect unique foreign IDs, call `repo.GetByIDs(ctx, ids)` in a single query, map in-memory, and attach.
