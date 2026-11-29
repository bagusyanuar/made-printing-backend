package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/bagusyanuar/made-printing-backend/pkg/contextutil"
)

const (
	otelInstrumentationScope = "github.com/bagusyanuar/made-printing-backend/internal/middleware"
	maxLoggedPayloadBytes    = 4096
	redactedPlaceholder      = "[REDACTED]"
)

// OTelOptions configures optional behavior for the OpenTelemetry middleware.
type OTelOptions struct {
	// LogAllPayloads logs sanitized JSON request bodies on all mutation requests (dev/staging).
	// When false (production), sanitized JSON request bodies are logged only when status_code >= 400.
	LogAllPayloads bool
}

// OTel instruments incoming HTTP requests with OpenTelemetry tracing, metrics, and correlated request logging.
func OTel(serviceName string, log *slog.Logger) fiber.Handler {
	return OTelWithOptions(serviceName, log, OTelOptions{})
}

// OTelWithOptions instruments incoming HTTP requests with configurable payload logging.
func OTelWithOptions(serviceName string, log *slog.Logger, opts OTelOptions) fiber.Handler {
	tracer := otel.GetTracerProvider().Tracer(otelInstrumentationScope)
	meter := otel.GetMeterProvider().Meter(otelInstrumentationScope)

	requestCounter, err := meter.Int64Counter(
		"http.server.request.count",
		metric.WithDescription("Total number of HTTP requests handled"),
		metric.WithUnit("{request}"),
	)
	if err != nil && log != nil {
		log.Warn("failed to initialize http request counter metric", slog.Any("error", err))
	}

	requestDuration, err := meter.Float64Histogram(
		"http.server.request.duration",
		metric.WithDescription("Duration of HTTP server requests in seconds"),
		metric.WithUnit("s"),
	)
	if err != nil && log != nil {
		log.Warn("failed to initialize http request duration metric", slog.Any("error", err))
	}

	return func(c fiber.Ctx) error {
		start := time.Now()
		method := c.Method()
		path := c.Path()

		parentCtx := otel.GetTextMapPropagator().Extract(
			c.Context(),
			propagation.HeaderCarrier(c.GetReqHeaders()),
		)

		spanCtx, span := tracer.Start(
			parentCtx,
			fmt.Sprintf("%s %s", method, path),
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				attribute.String("service.name", serviceName),
				attribute.String("http.request.method", method),
				attribute.String("url.path", path),
			),
		)

		c.SetContext(spanCtx)

		nextErr := c.Next()

		routePath := path
		if route := c.Route(); route != nil && route.Path != "" {
			routePath = route.Path
		}
		span.SetName(fmt.Sprintf("%s %s", method, routePath))

		statusCode := resolveStatusCode(c.Response().StatusCode(), nextErr)
		attrs := []attribute.KeyValue{
			attribute.String("http.request.method", method),
			attribute.String("http.route", routePath),
			attribute.Int("http.response.status_code", statusCode),
		}

		span.SetAttributes(attrs...)
		if nextErr != nil {
			span.RecordError(nextErr)
		}
		if statusCode >= http.StatusInternalServerError {
			errMsg := http.StatusText(statusCode)
			if nextErr != nil {
				errMsg = nextErr.Error()
			}
			span.SetStatus(codes.Error, errMsg)
		}
		span.End()

		elapsed := time.Since(start).Seconds()
		metricOpts := metric.WithAttributes(attrs...)
		if requestCounter != nil {
			requestCounter.Add(spanCtx, 1, metricOpts)
		}
		if requestDuration != nil {
			requestDuration.Record(spanCtx, elapsed, metricOpts)
		}

		logHTTPRequest(spanCtx, log, c, method, routePath, statusCode, time.Since(start), opts, nextErr)

		return nextErr
	}
}

func resolveStatusCode(respStatus int, err error) int {
	if err != nil {
		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			return fiberErr.Code
		}
		if respStatus < http.StatusBadRequest {
			return http.StatusInternalServerError
		}
	}
	return respStatus
}

func logHTTPRequest(
	ctx context.Context,
	log *slog.Logger,
	c fiber.Ctx,
	method, path string,
	statusCode int,
	duration time.Duration,
	opts OTelOptions,
	err error,
) {
	if log == nil {
		return
	}

	args := []any{
		slog.String("method", method),
		slog.String("path", path),
		slog.Int("status_code", statusCode),
		slog.Int64("duration_ms", duration.Milliseconds()),
	}

	if uid, err := contextutil.GetUserID(c); err == nil && uid != "" {
		args = append(args, slog.String("user_id", uid))
	}
	if role := contextutil.GetUserRole(c); role != "" {
		args = append(args, slog.String("user_role", role))
	}

	if q := sanitizeQueryString(c.Request().URI().QueryString()); q != "" {
		args = append(args, slog.String("query", q))
	}

	if shouldLogPayload(method, statusCode, opts) {
		if body := extractSanitizedBody(c); body != "" {
			args = append(args, slog.String("request_body", body))
		}
	}

	if err != nil {
		args = append(args, slog.Any("error", err))
	}

	switch {
	case statusCode >= http.StatusInternalServerError:
		log.ErrorContext(ctx, "http request failed", args...)
	case path == "/health/live" || path == "/health/ready":
		log.DebugContext(ctx, "http request completed", args...)
	case statusCode >= http.StatusBadRequest:
		log.WarnContext(ctx, "http request completed with client error", args...)
	default:
		log.InfoContext(ctx, "http request completed", args...)
	}
}

func shouldLogPayload(method string, statusCode int, opts OTelOptions) bool {
	if statusCode >= http.StatusBadRequest {
		return true
	}
	if !opts.LogAllPayloads {
		return false
	}
	return method == http.MethodPost || method == http.MethodPut || method == http.MethodPatch || method == http.MethodDelete
}

func sanitizeQueryString(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	values, err := url.ParseQuery(string(raw))
	if err != nil {
		return truncateString(string(raw), maxLoggedPayloadBytes)
	}
	for key, vals := range values {
		if isSensitiveKey(key) {
			for i := range vals {
				vals[i] = redactedPlaceholder
			}
			values[key] = vals
		}
	}
	return truncateString(values.Encode(), maxLoggedPayloadBytes)
}

func extractSanitizedBody(c fiber.Ctx) string {
	raw := c.Body()
	if len(raw) == 0 {
		return ""
	}
	ct := strings.ToLower(c.Get(fiber.HeaderContentType))
	if !strings.Contains(ct, "application/json") {
		return ""
	}

	var parsed any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		// Invalid JSON is still useful for debugging 400 INVALID_BODY, bounded safely.
		return truncateString(string(raw), maxLoggedPayloadBytes)
	}

	sanitized := redactSensitiveJSON(parsed)
	encoded, err := json.Marshal(sanitized)
	if err != nil {
		return ""
	}
	return truncateString(string(encoded), maxLoggedPayloadBytes)
}

func redactSensitiveJSON(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		for k, child := range val {
			if isSensitiveKey(k) {
				out[k] = redactedPlaceholder
				continue
			}
			out[k] = redactSensitiveJSON(child)
		}
		return out
	case []any:
		out := make([]any, len(val))
		for i, child := range val {
			out[i] = redactSensitiveJSON(child)
		}
		return out
	default:
		return val
	}
}

func isSensitiveKey(key string) bool {
	k := strings.ToLower(strings.TrimSpace(key))
	for _, needle := range []string{"password", "pin", "token", "secret", "authorization", "api_key", "private_key"} {
		if strings.Contains(k, needle) {
			return true
		}
	}
	return false
}

func truncateString(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	return s[:maxBytes] + "...(truncated)"
}
