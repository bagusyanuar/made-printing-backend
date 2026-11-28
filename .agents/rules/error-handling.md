# Error Handling Guidelines

Proper error handling is critical for security, observability (OpenTelemetry traces/logs), and client reliability.

## 1. Domain & Usecase Layers (Business Logic)

*   **Custom Sentinel Errors**: Define sentinel errors in `domain/errors.go`:
    ```go
    var (
        ErrOrderNotFound      = errors.New("order not found")
        ErrInvalidOrderStatus = errors.New("invalid order status transition")
        ErrInsufficientPayment = errors.New("payment amount is insufficient")
    )
    ```
*   **Zero HTTP Coupling**: The Domain and Usecase layers must **never** reference HTTP status codes or Fiber packages. Return plain Go `error`.
*   **Wrapping**: Use `fmt.Errorf("context message: %w", err)` to wrap underlying technical errors while preserving `errors.Is` / `errors.As`.

## 2. Infrastructure Layer (Database)

*   Translate database technical errors (e.g. `gorm.ErrRecordNotFound`) into domain sentinel errors:
    ```go
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, domain.ErrOrderNotFound
    }
    ```
*   Do not leak raw SQL syntax or internal database details to HTTP responses.

## 3. Delivery Layer (Fiber Handlers & Global Error Handler)

*   **Map Explicitly to Proper Status Codes**: Never return `500 Internal Server Error` for validation, not-found, or business conflict errors.
    *   `400 Bad Request` (`INVALID_BODY` / `BAD_REQUEST`)
    *   `401 Unauthorized` (`UNAUTHORIZED`)
    *   `403 Forbidden` (`FORBIDDEN`)
    *   `404 Not Found` (`<ENTITY>_NOT_FOUND`)
    *   `409 Conflict` (`<RESOURCE>_CONFLICT` / `ALREADY_EXISTS`)
    *   `422 Unprocessable Entity` (`VALIDATION_ERROR`)
    *   `500 Internal Server Error` (`INTERNAL_SERVER_ERROR`) — log with `ctx` and record on active OTel span.
*   **Standard Envelope**: Always use `pkg/response.Fail` or `pkg/response.FailWithDetails` (directly or via `GlobalErrorHandler` for centralized `AppError` mapping).

## 4. Panics

*   Do not use `panic()` for control flow.
*   Ensure Fiber's `recover.New()` middleware is active to prevent unhandled runtime panics from crashing the server.
