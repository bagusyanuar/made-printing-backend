---
name: go-test-generator
description: >-
  Generate clean, robust unit and integration tests for Clean Architecture + DDD Go backends.
  Use when writing unit tests for usecases with mocks, HTTP delivery handler tests with Fiber,
  or table-driven tests.
---

# Go Test Generator Playbook

Patterns and recipes for testing `made-printing-backend` across all layers.

---

## 1. Test Pyramid

* **Usecases (Layer 2) — Top Priority:** Fast unit tests with mocked domain repositories and a mock/no-op `trx.Manager` (`Execute` simply calls `fn(ctx)`). Zero DB dependency.
* **Delivery Handlers (Layer 4):** Test HTTP binding, DTO validation (`400` / `422`), and error-to-status mapping via Fiber `app.Test(...)`.
* **Domain (Layer 1):** Pure business logic, constructors, `money.Money` / dimension pricing math.
* **Infrastructure (Layer 3):** Integration tests against PostgreSQL when testing complex SQL/scopes.

---

## 2. Usecase Unit Testing Pattern

Use table-driven tests with lightweight handwritten mocks and `slog.New(slog.DiscardHandler)` for zero-noise test logging:

```go
package usecase_test

import (
    "context"
    "log/slog"
    "testing"

    "github.com/stretchr/testify/assert"
)

type mockTxManager struct{}

func (m *mockTxManager) Execute(ctx context.Context, fn func(txCtx context.Context) error) error {
    return fn(ctx)
}

func newTestLogger() *slog.Logger {
    return slog.New(slog.DiscardHandler)
}
```

Test critical printing ERP & POS flows thoroughly:
- UOM pricing calculations (`m2`, `m_lari`, `pcs`, `box`) and finishing add-ons.
- Order payment, partial payment, refund, and cash flow ledger updates.
- PowerSync `uploadData` idempotency (retrying the same `transaction_id` must not duplicate payments or cash entries).

---

## 3. Delivery / HTTP Handler Testing (Fiber v3)

Use `httptest.NewRequest` + `app.Test(req)` without opening a port:
```go
req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", bytes.NewReader(body))
req.Header.Set("Content-Type", "application/json")
resp, err := app.Test(req)
assert.NoError(t, err)
assert.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
```

---

## 4. Verification Commands

```bash
go test -race ./...
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

---

## 5. Testing Checklist

- [ ] Named `Test<Struct>_<Method>_<Scenario>`?
- [ ] Table-driven with isolated state per subtest?
- [ ] Sentinel errors verified with `assert.ErrorIs`?
- [ ] `slog.New(slog.DiscardHandler)` used in unit tests?
- [ ] `go test -race ./...` passes cleanly?
