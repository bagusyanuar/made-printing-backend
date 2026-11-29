package middleware

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

const otelInstrumentationScope = "github.com/bagusyanuar/made-printing-backend/internal/middleware"

// OTel instruments incoming HTTP requests with OpenTelemetry tracing, metrics, and correlated request logging.
func OTel(serviceName string, log *slog.Logger) fiber.Handler {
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

		logHTTPRequest(spanCtx, log, method, routePath, statusCode, time.Since(start), nextErr)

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

func logHTTPRequest(ctx context.Context, log *slog.Logger, method, path string, statusCode int, duration time.Duration, err error) {
	if log == nil {
		return
	}

	args := []any{
		slog.String("method", method),
		slog.String("path", path),
		slog.Int("status_code", statusCode),
		slog.Int64("duration_ms", duration.Milliseconds()),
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
