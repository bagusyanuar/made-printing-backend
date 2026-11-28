# Structured Logging & OpenTelemetry Guidelines

This project uses standard library **`log/slog`** integrated with **OpenTelemetry** (`otelslog` / OTel Log Bridge) exporting to **OpenObserve** via OTLP.

## 1. Dependency Injection & Context Propagation

*   Pass `*slog.Logger` into Usecase constructors (or inject a configured logger wrapper):
    ```go
    func NewOrderUsecase(repo domain.OrderRepository, tx trx.Manager, log *slog.Logger) *OrderUsecase
    ```
*   **Always use Context-aware logging** (`ErrorContext`, `WarnContext`, `InfoContext`) with `ctx` so the OTel bridge automatically attaches `trace_id` and `span_id` to every log record:
    ```go
    // Good:
    uc.log.ErrorContext(ctx, "failed to create order",
        slog.String("order_id", order.ID),
        slog.Any("error", err),
    )

    // Bad (loses trace_id correlation):
    uc.log.Error("failed to create order: " + err.Error())
    ```
*   Do not use global `log.Println` or `fmt.Println` in application logic.

## 2. Structured Attributes

*   Always use typed `slog` attributes (`slog.String`, `slog.Int64`, `slog.Bool`, `slog.Any`) instead of `fmt.Sprintf`.

## 3. Severity Discipline

*   `ErrorContext`: Unexpected server/DB failures (5xx) or failed sync/external calls. Also record the error on the active OTel span (`span.RecordError(err)`).
*   `WarnContext`: Recoverable anomalies, retries, idempotent duplicate sync hits, or config fallbacks.
*   `InfoContext`: Significant lifecycle/business events (startup, shutdown, order settled, sync batch committed).
*   Do **not** log expected client validation errors (400, 422) or normal 404s as `Error`.

## 4. What NOT to Log

*   **NEVER** log raw passwords, PINs, access/refresh tokens, Basic Auth headers, or sensitive PII.
*   Mask sensitive fields if identifiers must be logged (e.g., `strutil.MaskPhone`).
