# RBAC & Lookup Endpoints Guidelines

This document governs Role-Based Access Control (RBAC) and UI Reference/Lookup endpoints in `made-printing-backend` (single-tenant Digital Printing ERP & POS).

---

## 1. The RBAC & Combobox Problem

In a Digital Printing ERP & POS:
- **Administrative CRUD Endpoints** (`GET /users`, `GET /products`, `GET /suppliers`, `GET /resellers`) manage full entities with sensitive data (passwords/PIN hashes, emails, phones, cost/margin data, audit timestamps). These endpoints are restricted to authorized roles (e.g., `OWNER`, `ADMIN`, `FINANCE`).
- **Operational Frontend Needs**: Frontline staff (`CASHIER`, `DESIGNER`, `PRODUCTION`) need reference data in UI dropdowns/comboboxes:
  - Designer or cashier selecting active products, finishings, categories, or resellers when creating an order.
  - Cashier selecting active payment/cash accounts or designers.
- **The Pitfall**: Granting frontline roles access to full administrative `GET /users` or `GET /products` risks leaking sensitive data or getting blocked with `403 Forbidden`.

**The Solution**: Strict architectural decoupling between **Administrative Management Endpoints** and **Lightweight Lookup Endpoints**.

---

## 2. Digital Printing Roles & Permission Enforcement

Typical operational roles in `made-printing-backend`:
*   `OWNER` — Full access across operations, finance, reports, and RBAC management.
*   `ADMIN` — Master data (products, categories, attributes, finishings, suppliers, resellers, users).
*   `FINANCE` — Cash flows, expenses, payables, receivables, capitals, profit & loss reports.
*   `CASHIER` — POS checkout, order payments, repayment, daily cash operations.
*   `DESIGNER` — Draft/job entry orders, customer/reseller selection, SPK notes.
*   `PRODUCTION` — Production queue, SPK viewing, updating production status (`IN_PRODUCTION`, `READY_FOR_PICKUP`).

**Explicit Permission Middleware:**
*   Protect sensitive endpoints using explicit permission checks per route (e.g., `middleware.RequirePermission(rbacCache, "orders:pay")`, `middleware.RequirePermission(rbacCache, "orders:refund")`) rather than guessing permissions from URL path segments.

**Permission Registration & Seeder Sync (Mandatory on New Features / Enhancements):**
*   Whenever adding a new module, endpoint, or sensitive sub-feature (e.g., `orders:cancel`, `orders:refund`, `orders:discount`, `cashflows:export`):
    1. Register the permission (`<module>:<action>`, module group, human-readable label, and description) in the RBAC permission catalog/seeder (`cmd/seed/`).
    2. Attach `middleware.RequirePermission(rbacCache, "<module>:<action>")` to the corresponding Fiber route.
    3. Keep the RBAC seeder **idempotent** (`ON CONFLICT` / upsert) and run `make seed` so new permissions appear in the UI role checklist and are automatically granted to `OWNER`.
*   **Do NOT** register separate permissions for lightweight `/lookup` endpoints (protected by `middleware.Auth` only) or self-service `/auth/me*` endpoints.

---

## 3. Lookup Endpoint Contract & Security Rules

All lookup endpoints MUST adhere to the following rules:

### A. Endpoint URI Convention
- Nested under the plural resource: `GET /api/v1/<resources>/lookup` (e.g., `GET /api/v1/users/lookup`, `GET /api/v1/products/lookup`, `GET /api/v1/resellers/lookup`).

### B. Minimal, Safe Payload (Zero Data Leakage)
- **ALLOW**: Primary identifier (`id`), human-readable display label (`name` or `title`), and necessary operational UI attributes (e.g., `role`, `uom`, `customer_level_id`).
- **STRICTLY FORBIDDEN**:
  - Passwords and PIN hashes.
  - Sensitive PII (`email`, `phone`, `address`) unless operationally required by a dedicated customer endpoint.
  - Internal cost prices, supplier margins, or audit metadata (`created_at`, `updated_at`, `deleted_at`).

### C. Active Status Filtering by Default
- Lookup queries MUST default to filtering only active records (`status = 'ACTIVE'` or `is_active = true`).

### D. Pagination & Performance Guardrails
- Lookup endpoints MUST support pagination (`page`, `per_page`) and search (`search`).
- Never return unbounded queries without `LIMIT`.
- Standard response uses `response.SuccessWithMeta`.

---

## 4. Fiber v3 Routing Order (Critical Guardrail)

In Fiber v3, routes are matched sequentially in registration order. Parameterized routes (`/:id`) will greedily match static sub-paths if registered first:

```go
// ✅ CORRECT: Specific static routes registered BEFORE parameterized routes
userGroup.Get("", h.List)
userGroup.Get("/lookup", h.GetLookup) // Matches /users/lookup
userGroup.Get("/:id", h.GetByID)      // Matches /users/<uuid>

// ❌ FATAL BUG: Parameterized route registered first
userGroup.Get("/:id", h.GetByID)      // Greedily captures "lookup" as :id!
userGroup.Get("/lookup", h.GetLookup) // Dead route, never reached
```

---

## 5. Layer Separation for Lookups

1. **Domain Layer**: Minimal `<Entity>Lookup` struct, `<Entity>LookupFilter`, and `GetLookup(ctx, filter, params)` on repository interface.
2. **Infrastructure Layer**: Selective column projection (`.Select(...)`), active status filter, pagination. No unnecessary preloads.
3. **Usecase Layer**: Apply filter defaults and return clean lookup results + total count.
4. **Delivery Layer**: Protected by `middleware.Auth(jwtManager)` (accessible to authenticated operational staff without leaking admin data).
