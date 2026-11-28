---
name: observability-health
description: >-
  Implement and audit OpenTelemetry (Traces, Metrics, Logs) exporting to OpenObserve
  and Kubernetes/Docker health check probes for Go Fiber v3 + GORM services.
  Use when setting up telemetry, OTLP exporters, otelgorm, or /health/live and /health/ready endpoints.
---

# Observability (OpenTelemetry → OpenObserve) & Health Probes Playbook

Standards for instrumentation, OTLP export to OpenObserve, SQL tracing with `otelgorm`, and liveness/readiness probes.

---

## 1. Health Probe Architecture

| Endpoint | Probe Type | Purpose | Failure Consequence |
| :--- | :--- | :--- | :--- |
| `/health/live` | **Liveness Probe** | Verifies the Fiber process is responsive (zero DB dependency). | Orchestrator restarts container. |
| `/health/ready` | **Readiness Probe** | Verifies PostgreSQL (`PingContext` with 2s timeout) and critical dependencies are reachable. | Stops routing traffic until ready. |

Return `503 Service Unavailable` (`DEPENDENCY_FAILURE`) when readiness checks fail, without exposing DSNs or credentials.

---

## 2. OpenTelemetry → OpenObserve Architecture

OpenObserve natively accepts **OTLP/HTTP** (default port `5080`) and **OTLP/gRPC** (default port `5081`).

### 2.1 OTLP/HTTP Configuration
* **Paths** (no trailing slash on base host):
  * Traces: `/api/<org>/v1/traces`
  * Metrics: `/api/<org>/v1/metrics`
  * Logs: `/api/<org>/v1/logs`
* **Auth Header:** `Authorization: Basic <base64(email:password)>`

### 2.2 Three Signals Setup (`internal/telemetry/`)
1. **Traces (`sdktrace.TracerProvider`):** Export via `otlptracehttp` (or gRPC). Attach `service.name`, `service.version`, and `deployment.environment` resource attributes.
2. **Metrics (`sdkmetric.MeterProvider`):** Export via `otlpmetrichttp` with `PeriodicReader` (HTTP request counter, latency histogram, Go runtime metrics, DB pool stats).
3. **Logs (`sdklog.LoggerProvider` + `otelslog`):** Bridge `log/slog` so every `slog.*Context(ctx, ...)` log automatically includes `trace_id` and `span_id` and streams to OpenObserve.

### 2.3 Fiber v3 & GORM Instrumentation
* **Fiber v3 HTTP Middleware:** Create a lightweight custom Fiber v3 OTel middleware using `go.opentelemetry.io/otel` + `propagation` + `semconv` (extract incoming trace headers, start server span, inject `ctx`, record status code and error).
* **GORM (`otelgorm`):** Register `gorm.io/plugin/opentelemetry/tracing` on `*gorm.DB` so every `.WithContext(ctx)` query produces a SQL child span under the HTTP trace.
* **Graceful Shutdown:** On SIGINT/SIGTERM, call `Shutdown(ctx)` on `TracerProvider`, `MeterProvider`, and `LoggerProvider` before exiting so buffered telemetry is flushed.

---

## 3. Observability Checklist

- [ ] Is `/health/live` lightweight and independent of PostgreSQL?
- [ ] Does `/health/ready` ping PostgreSQL with a short context timeout (e.g., 2s)?
- [ ] Are `ctx` values propagated from Fiber `c.Context()` through usecases to `trx.GetDB(ctx, r.db)` and `slog.*Context`?
- [ ] Are sensitive headers (`Authorization`), passwords, and tokens excluded from span attributes and logs?
- [ ] Are `TracerProvider`, `MeterProvider`, and `LoggerProvider` cleanly shut down during graceful shutdown?
