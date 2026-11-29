---
name: rbac-lookup
description: >-
  Architectural patterns and implementation recipes for Role-Based Access Control (RBAC)
  and lightweight Lookup endpoints for UI comboboxes and dropdowns in made-printing-backend.
  Use when adding permission guards, role checks, or UI reference/combobox endpoints.
---

# Digital Printing RBAC & Lookup Endpoints Skill

This skill guides implementing Role-Based Access Control (RBAC) authorization checks and building lightweight, secure Lookup endpoints for UI dropdowns/comboboxes in `made-printing-backend`.

---

## 1. Core Principle: Decoupling Management from Lookup

In `made-printing-backend`, operational roles (e.g., `CASHIER`, `DESIGNER`, `PRODUCTION`) must not require full administrative access to `GET /users`, `GET /suppliers`, or `GET /products` (which may expose PII, password/PIN hashes, or internal cost/margin fields).

Every domain referenced in UI dropdowns/comboboxes SHOULD provide a lightweight lookup endpoint: `GET /api/v1/<resources>/lookup`.

---

## 2. Digital Printing Roles & Permission Enforcement

*   **Roles:** `OWNER`, `ADMIN`, `FINANCE`, `CASHIER`, `DESIGNER`, `PRODUCTION`.
*   **Route-Level Permission Guards:** Always attach explicit permission middleware on protected routes instead of guessing resource names from URL paths:
    ```go
    orderGroup := router.Group("/orders", middleware.Auth(jwtManager))
    orderGroup.Post("/:id/pay", middleware.RequirePermission(rbacCache, "orders:pay"), h.ProcessPayment)
    orderGroup.Post("/:id/refund", middleware.RequirePermission(rbacCache, "orders:refund"), h.Refund)
    ```

---

## 3. Implementation Recipe: Adding a Lookup Endpoint

### Step 1: Domain Layer (`internal/modules/<domain>/domain/`)
Define a minimal lookup struct, filter, and `GetLookup` interface method:
```go
type UserLookup struct {
    ID   string
    Name string
    Role string
}

type UserLookupFilter struct {
    Search *string
    Role   *string
}

type UserRepository interface {
    GetLookup(ctx context.Context, filter UserLookupFilter, params response.PaginationParams) ([]*UserLookup, int64, error)
}
```

### Step 2: Infrastructure Layer (`internal/modules/<domain>/infrastructure/`)
Execute selective projection, active status filtering, and pagination:
```go
func (r *userRepository) GetLookup(ctx context.Context, filter domain.UserLookupFilter, params response.PaginationParams) ([]*domain.UserLookup, int64, error) {
    query := r.getDB(ctx).Model(&UserModel{}).Where("status = ?", "ACTIVE")
    if filter.Role != nil {
        query = query.Where("role = ?", *filter.Role)
    }
    if filter.Search != nil {
        query = query.Scopes(gormscope.FilterLike("name", filter.Search))
    }

    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    var models []UserModel
    if err := query.Select("id", "name", "role").
        Order("name ASC").
        Scopes(params.Paginate()).
        Find(&models).Error; err != nil {
        return nil, 0, err
    }

    results := make([]*domain.UserLookup, len(models))
    for i, m := range models {
        results[i] = &domain.UserLookup{ID: m.ID, Name: m.Name, Role: m.Role}
    }
    return results, total, nil
}
```

### Step 3: Delivery Layer (`internal/modules/<domain>/delivery/`)
**CRITICAL FIBER ROUTING RULE:** Always register `/lookup` **BEFORE** `/:id`:
```go
userGroup := router.Group("/users", middleware.Auth(jwtManager))
userGroup.Get("", middleware.RequirePermission(rbacCache, "users:read"), h.List)
userGroup.Get("/lookup", h.GetLookup) // MUST BE BEFORE /:id
userGroup.Get("/:id", middleware.RequirePermission(rbacCache, "users:read"), h.GetByID)
```

---

## 4. Registering Permissions on New Features or Enhancements

Whenever a new module or sensitive sub-feature is added (e.g., `orders:cancel`, `orders:refund`, `orders:approve_discount`):
1. Add the `<module>:<action>` permission entry (with module/group, label, and description) to the idempotent RBAC seeder in `cmd/seed/`.
2. Protect the route with `middleware.RequirePermission(rbacCache, "<module>:<action>")`.
3. Run `make seed` so the permission catalog in DB and `OWNER` role are updated without duplicating existing rows.

Do **not** register permissions for `/lookup` routes or self-service `/auth/me*` routes.

---

## 5. RBAC & Lookup Checklist

- [ ] Is the endpoint purely for UI selection? Use `GET /<resources>/lookup`.
- [ ] Is the response free from sensitive fields (passwords, PINs, emails, phone, cost/margin)?
- [ ] Does the query filter active records (`status = 'ACTIVE'` / `is_active = true`) by default?
- [ ] Is `/lookup` registered **before** `/:id` in Fiber?
- [ ] Are sensitive CRUD/action endpoints protected with explicit `RequirePermission(...)` checks?
- [ ] Are all new feature/sub-feature permissions registered in the idempotent RBAC seeder (`cmd/seed/`) and synced via `make seed`?
