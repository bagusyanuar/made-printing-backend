# HTTP Response Guidelines

All Delivery layer HTTP handlers **MUST** use `pkg/response`. Never call `c.JSON(fiber.Map{...})` directly.

## 1. Envelope Structure

```json
{
  "success": true,
  "message": "resource created successfully",
  "data": { ... },
  "meta": {
    "pagination": {
      "page": 1,
      "per_page": 20,
      "total_data": 50,
      "total_pages": 3
    },
    "summary": { ... }
  },
  "error": null
}
```

*   `data`: Always present in the payload (slices serialized as `[]`, never `null`).
*   `message`: Short human-readable summary (omitted if empty).
*   `meta`: Present on paginated list and lookup endpoints. Contains nested `pagination` and optional `summary`.
*   `error`: Present on failure (`{"code": "...", "message": "...", "details": { ... }}`).

## 2. Handler Helpers

*   `response.Success(c, statusCode, message, data)`: For single-item or non-paginated endpoints.
*   `response.SuccessWithMeta(c, statusCode, message, data, meta)`: For paginated list endpoints.
*   `response.Fail(c, statusCode, code, message)`: For mapped errors.
*   `response.FailWithDetails(c, statusCode, code, message, details)`: For validation failures with per-field errors.

## 3. List Endpoint Pattern

```go
func (h *OrderHandler) List(c fiber.Ctx) error {
    params := response.ParsePagination(c)

    orders, total, err := h.usecase.ListOrders(c.Context(), filter, params)
    if err != nil {
        return h.mapError(c, err)
    }

    meta := response.NewMeta(params.Page, params.PerPage, total)
    return response.SuccessWithMeta(c, fiber.StatusOK, "orders retrieved successfully", orders, meta)
}
```

## 4. Standard Message Conventions

Use consistent, lowercase English messages across all modules:

*   **List items (`GET /<resources>`):** `"<resources> retrieved successfully"` (e.g. `"users retrieved successfully"`, `"orders retrieved successfully"`)
*   **Lookup (`GET /<resources>/lookup`):** `"<resource> lookup retrieved successfully"` (e.g. `"user lookup retrieved successfully"`)
*   **Single item (`GET /<resources>/:id`):** `"<resource> retrieved successfully"` (e.g. `"user retrieved successfully"`, `"order retrieved successfully"`)
*   **Create (`POST /<resources>`):** `"<resource> created successfully"`
*   **Update (`PUT /<resources>/:id`):** `"<resource> updated successfully"`
*   **Action / Sub-resource update (`PATCH /<resources>/:id/<action>`):** `"<resource> <action> updated successfully"` (e.g. `"user status updated successfully"`)
*   **Delete (`DELETE /<resources>/:id`):** `"<resource> deleted successfully"`

## 5. OpenAPI / Swagger Schema Helpers

For Swagger annotations (`@Success` / `@Failure`), use the schema helpers in `pkg/response/swagger.go` instead of `response.Envelope` directly so generated examples match runtime `omitempty` output:

*   `response.SuccessResponse` (`success`, `message`, `data`): Single-item or empty success responses.
*   `response.PaginatedResponse` (`success`, `message`, `data`, `meta`): Paginated list and lookup responses.
*   `response.ErrorResponse` (`success`, `error`): Error responses.

Run `make swag` after updating handler annotations or DTOs to regenerate per-domain specs (`docs/api/<module>/`) and auto-bump `internal/modules/<module>/VERSION` on spec changes.
