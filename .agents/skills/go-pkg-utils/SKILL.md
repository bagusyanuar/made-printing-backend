---
name: go-pkg-utils
description: >-
  Reference guide and recipes for using this codebase's shared utilities in pkg/
  (ptr, contextutil, gormscope, trx, strutil, response, validator, jwt, password, money, limiter).
  Use whenever writing handlers, usecases, repositories, or data transformations.
---

# Shared Utilities (`pkg/`) Developer Playbook

Standardized utility packages in `github.com/bagusyanuar/made-printing-backend/pkg/`:

---

## 1. Pointer & Slice Utilities (`pkg/ptr`)
- `ptr.Ptr(val)`: Convert literal to pointer for PATCH/optional DTO fields.
- `ptr.ValOrDefault(p, fallback)`: Safe dereference with fallback.
- `ptr.EmptySlice(slice)`: Ensures JSON `[]` instead of `null`.

## 2. Context & Auth Claim Extractors (`pkg/contextutil`)
Use safe helpers instead of raw `c.Locals("user_id").(string)`:
```go
userID, err := contextutil.GetUserID(c)
if err != nil {
    return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
}
userRole := contextutil.GetUserRole(c)
```

## 3. GORM Dynamic Search & Filter Scopes (`pkg/gormscope`)
```go
baseQuery := r.getDB(ctx).Model(&OrderModel{}).
    Scopes(
        gormscope.FilterLike("job_number", filter.Search),
        gormscope.FilterExact("status", filter.Status),
        gormscope.FilterDateRange("created_at", filter.FromDate, filter.ToDate),
    )
```

## 4. Atomic Transaction Management (`pkg/trx`)
**Usecases depend on `trx.Manager`, never on `*gorm.DB`:**
```go
func (uc *OrderUsecase) ProcessPayment(ctx context.Context, req PayOrderRequest) error {
    return uc.txManager.Execute(ctx, func(txCtx context.Context) error {
        if err := uc.paymentRepo.Create(txCtx, payment); err != nil {
            return err
        }
        return uc.cashFlowRepo.Create(txCtx, cashFlow)
    })
}
```
Repositories obtain `*gorm.DB` via `trx.GetDB(ctx, r.db)`.

## 5. String, Slug & Masking Utilities (`pkg/strutil`)
- `strutil.Slugify(...)`, `strutil.MaskEmail(...)`, `strutil.MaskPhone(...)`, `strutil.RandomAlphanumeric(...)`.

## 6. HTTP Response Envelope & Pagination (`pkg/response`)
- `response.Success(c, statusCode, message, data)`
- `response.SuccessWithMeta(c, statusCode, message, data, meta)`
- `response.Fail(c, statusCode, code, message)`
- `response.FailWithDetails(c, statusCode, code, message, details)`
- `params := response.ParsePagination(c)` & `response.NewMeta(params.Page, params.PerPage, total)`

## 7. Request DTO Validation (`pkg/validator`)
```go
if ok, err := response.ValidateOrFail(c, req); !ok {
    return err
}
```

## 8. Password Hashing (`pkg/password`) & JWT (`pkg/jwt`)
- `password.Hash(...)` / `password.Compare(...)` (Argon2id).
- `jwt.Manager` (RS256) with `UserID`, `Email`, `Role` claims (single-tenant, no org/outlet claims).

## 9. Financial Currency Calculations (`pkg/money`)
Always use `money.Money` (integer IDR/minor unit stored as `BIGINT`) for prices, discounts, totals, and balances. Pair with `shopspring/decimal` when computing fractional printing dimensions (`length_m`, `width_m`, `m2`, `m_lari`).

## 10. Rate Limiting (`pkg/limiter`)
Protect auth endpoints (`/auth/login`, `/auth/refresh`) against brute-force attempts.
