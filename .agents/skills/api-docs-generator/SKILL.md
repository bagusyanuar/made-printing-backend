---
name: api-docs-generator
description: >-
  Generate and maintain OpenAPI / Swagger documentation for Fiber v3 REST APIs.
  Use when adding swagger annotations to handlers, generating swagger.json/yaml,
  or configuring Swagger/OpenAPI UI.
---

# API Documentation Generator (Swagger / OpenAPI)

This skill guides documenting Fiber v3 handlers with standardized request/response envelopes (`pkg/response`) and serving interactive API docs.

---

## 1. General API Annotations (`cmd/api/main.go`)

```go
// @title           Made Printing ERP & POS API
// @version         1.0
// @description     Digital Printing ERP & Offline-First POS Backend built with Go, Fiber v3, GORM, OpenTelemetry, and PowerSync.
// @license.name    Proprietary

// @host            localhost:8080
// @BasePath        /api/v1

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer" followed by a space and your JWT token.
```

---

## 2. Handler Method Annotations

Every Fiber handler function should be documented consistently with `pkg/response.Envelope`.

### 2.1 Standard GET (Paginated List) Example
```go
// List godoc
// @Summary      List orders
// @Description  Get a paginated list of digital printing orders
// @Tags         orders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "Page number (default 1)"   default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)" default(20)
// @Success      200       {object}  response.Envelope{data=[]usecase.OrderResponse,meta=response.Meta}
// @Failure      401       {object}  response.Envelope
// @Failure      500       {object}  response.Envelope
// @Router       /orders [get]
func (h *OrderHandler) List(c fiber.Ctx) error {
    // ...
}
```

### 2.2 Standard POST (Creation / Mutation) Example
```go
// Create godoc
// @Summary      Create order
// @Description  Create a new digital printing job order
// @Tags         orders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      delivery.CreateOrderRequest  true  "Create Order Payload"
// @Success      201      {object}  response.Envelope{data=usecase.OrderResponse}
// @Failure      400      {object}  response.Envelope  "Invalid request body format"
// @Failure      422      {object}  response.Envelope  "Validation error with field details"
// @Router       /orders [post]
func (h *OrderHandler) Create(c fiber.Ctx) error {
    // ...
}
```

---

## 3. Generating & Serving OpenAPI Docs

```bash
# Install swag CLI (when using swaggo)
go install github.com/swaggo/swag/cmd/swag@latest

# Generate swagger docs into docs/api/
swag init -g cmd/api/main.go -o docs/api --parseDependency --parseInternal
```

---

## 4. Documentation Checklist

- [ ] Does every endpoint specify `@Summary`, `@Tags`, and `@Router`?
- [ ] Are path parameters declared in both `@Router` (e.g. `/orders/{id}`) and `@Param id path string true "Order ID"`?
- [ ] Do response definitions match `pkg/response.Envelope` (`success`, `message`, `data`, `meta`, `error`)?
- [ ] Are protected endpoints marked with `@Security BearerAuth`?
- [ ] Are operational routes cleanly separated from `/reports/...` and `/sync/...`?
