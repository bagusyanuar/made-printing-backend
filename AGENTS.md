# Made Printing Backend: Clean Architecture & DDD Guidelines

`made-printing-backend` is a single-tenant Digital Printing ERP and offline-first POS backend built with Go, Fiber v3, GORM (PostgreSQL), OpenTelemetry (OpenObserve), and PowerSync.

## Architecture Overview

```text
├── cmd
│   ├── api
│   │   └── main.go                 # Entry point: signals, graceful shutdown, OTel flush
│   └── seed
│       └── main.go                 # Database seeding entry point
├── internal
│   ├── bootstrap                   # App setup, global middlewares, OpenAPI docs, module registration
│   ├── config                      # Application configuration (.env, Viper, PostgreSQL + otelgorm)
│   ├── telemetry                   # OpenTelemetry providers (Traces, Metrics, Logs -> OpenObserve)
│   ├── middleware                  # Fiber middlewares (OTel, Auth, RBAC, CORS, Recovery, Limiter)
│   └── modules                     # Domain/Context separation (DDD)
│       └── [module_name]           # e.g., auth, user, rbac, product, reseller, order, cashflow, sync
│           ├── module.go           # Self-contained DI wiring & route registration
│           ├── domain              # Layer 1: Pure Entities, Repo Interfaces, Sentinel Errors
│           ├── usecase             # Layer 2: Business Rules, TxManager orchestration, DTOs
│           ├── infrastructure      # Layer 3: GORM Models, Repositories, External Adapters
│           └── delivery            # Layer 4: Fiber HTTP Handlers, Request/Response DTOs, Routes
├── pkg                             # Shared utilities (trx, money, response, validator, jwt, contextutil, etc.)
└── migrations                      # Raw SQL up/down migrations (PostgreSQL + PowerSync publication)
```

## Critical Agent Instructions

Whenever writing, refactoring, or generating code in this repository:
1. **Follow the Rules in `.agents/rules/`**: Read and strictly adhere to all guidelines.
2. **Domain Layer Independence**: `domain/` must NEVER import `github.com/gofiber/fiber/v3` or `gorm.io/gorm`. It must only contain pure Go models, repository interfaces, and sentinel errors.
3. **Cross-Module Boundaries**: NEVER use cross-module GORM relations or `Preload()` across modules. Usecases depend on foreign repository interfaces and use minimal summary structs with batch fetching (`GetByIDs`).
4. **Use Skill for New Modules**: Follow `.agents/skills/go-module-generator/SKILL.md` when adding a new entity or module.
5. **Use Skill for Commits**: Follow `.agents/skills/conventional-commit/SKILL.md` when creating commits.
6. **Use Skill for Best Practices & Optimization**: Follow `.agents/skills/go-best-practices/SKILL.md` for GORM, memory, and concurrency patterns.
7. **Use Skill for Tests**: Follow `.agents/skills/go-test-generator/SKILL.md` for unit and HTTP delivery tests.
8. **Use Skill for Database Migrations**: Follow `.agents/skills/db-migration/SKILL.md` for SQL migrations and PowerSync publication updates.
9. **Use Skill for API Docs**: Follow `.agents/skills/api-docs-generator/SKILL.md` for OpenAPI / Swagger documentation.
10. **Use Skill for Security**: Follow `.agents/skills/go-security-audit/SKILL.md` for OWASP hardening and log sanitization.
11. **Use Skill for Observability**: Follow `.agents/skills/observability-health/SKILL.md` for OpenTelemetry (OpenObserve) and `/health/live` + `/health/ready` probes.
12. **Use Skill for Shared Utilities (`pkg/`)**: Follow `.agents/skills/go-pkg-utils/SKILL.md` when consuming `pkg/` utilities.
13. **Financial Precision**: All monetary amounts MUST use `money.Money` (`pkg/money`) — never `float32`/`float64`. Use `shopspring/decimal` for fractional printing dimensions (`m2`, `m_lari`).
14. **Single-Tenant Design**: Do NOT introduce `organization_id`, `brand_id`, or `outlet_id` multi-tenancy columns or filters.
15. **RBAC & Lookup Endpoints**: Follow `.agents/rules/rbac-lookup.md` and `.agents/skills/rbac-lookup/SKILL.md` to separate admin CRUD from `/lookup` endpoints and apply explicit permission guards.
16. **PowerSync Offline Safety**: Follow `.agents/rules/powersync.md` for client-generated UUIDs, offline-safe numbering, atomic sync usecases, and idempotency.
17. **No Automatic Docker Commands**: NEVER autonomously run Docker or Docker Compose commands (`docker ps`, `docker-compose up/down`, etc.).

## Skills Index

- [go-module-generator](.agents/skills/go-module-generator/SKILL.md): Scaffolding Clean Architecture + DDD modules.
- [go-pkg-utils](.agents/skills/go-pkg-utils/SKILL.md): Cookbook for shared utilities in `pkg/`.
- [rbac-lookup](.agents/skills/rbac-lookup/SKILL.md): Digital Printing RBAC permissions and lightweight `/lookup` endpoints.
- [conventional-commit](.agents/skills/conventional-commit/SKILL.md): Standardized git commit messages split by domain.
- [go-best-practices](.agents/skills/go-best-practices/SKILL.md): GORM optimization, memory preallocation, and concurrency safety.
- [go-test-generator](.agents/skills/go-test-generator/SKILL.md): Table-driven unit tests, mocks, and Fiber handler tests.
- [db-migration](.agents/skills/db-migration/SKILL.md): SQL up/down migrations, zero-downtime DDL, and PowerSync replication.
- [api-docs-generator](.agents/skills/api-docs-generator/SKILL.md): OpenAPI / Swagger annotations and generation.
- [go-security-audit](.agents/skills/go-security-audit/SKILL.md): OWASP API security checklist and log sanitization.
- [observability-health](.agents/skills/observability-health/SKILL.md): OpenTelemetry (OpenObserve) and liveness/readiness probes.
- [concurrency-locking](.agents/skills/concurrency-locking/SKILL.md): PostgreSQL advisory locks, `FOR UPDATE` row locking, and deadlock prevention for race-prone mutations.

## Rules Index

- [architecture.md](.agents/rules/architecture.md): Directory structure, Clean Architecture layers, and cross-module composition.
- [authentication.md](.agents/rules/authentication.md): JWT dual-token strategy and middleware protection.
- [data-modeling.md](.agents/rules/data-modeling.md): Pure domain entities, client-friendly UUIDs, `money.Money`, and GORM mappers.
- [error-handling.md](.agents/rules/error-handling.md): Sentinel errors, wrapping, and HTTP status mapping.
- [logging.md](.agents/rules/logging.md): `log/slog` + OpenTelemetry Log Bridge (`trace_id`/`span_id` correlation).
- [naming-convention.md](.agents/rules/naming-convention.md): File, struct, method, error, and URI naming rules.
- [powersync.md](.agents/rules/powersync.md): Offline-first POS failover rules, idempotency, and sync boundaries.
- [query-optimization.md](.agents/rules/query-optimization.md): N+1 prevention, pagination, selective projection, and context propagation.
- [rbac-lookup.md](.agents/rules/rbac-lookup.md): Digital printing roles, explicit permissions, and `/lookup` contract.
- [response.md](.agents/rules/response.md): Standardized JSON envelope (`pkg/response`).
- [tooling.md](.agents/rules/tooling.md): Docker prohibition and safe Go verification commands.
- [validation.md](.agents/rules/validation.md): DTO validation conventions using `pkg/validator` + `response.ValidateOrFail`.
