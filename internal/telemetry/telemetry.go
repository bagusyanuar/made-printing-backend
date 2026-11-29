package telemetry

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/log/global"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/bagusyanuar/made-printing-backend/internal/config"
)

const (
	defaultServiceName = "made-printing-backend"
	defaultEndpoint    = "http://localhost:5080"
	defaultOrg         = "default"
	exportTimeout      = 10 * time.Second
)

// Providers holds the initialized OpenTelemetry SDK providers for lifecycle management and graceful shutdown.
type Providers struct {
	TracerProvider *sdktrace.TracerProvider
	MeterProvider  *sdkmetric.MeterProvider
	LoggerProvider *sdklog.LoggerProvider
}

// Init initializes OpenTelemetry TracerProvider, MeterProvider, and LoggerProvider configured
// to export via OTLP/HTTP to OpenObserve, and registers them globally.
// When OTEL_ENABLED is false (or cfg is nil), it returns (nil, nil) cleanly.
func Init(ctx context.Context, cfg *config.Config) (*Providers, error) {
	if cfg == nil || !cfg.OTelEnabled {
		return nil, nil
	}

	serviceName := resolveServiceName(cfg)
	endpoint := resolveEndpoint(cfg)
	org := resolveOrg(cfg)
	headers := buildAuthHeaders(cfg.OTelAuthUser, cfg.OTelAuthPassword)

	res, err := resource.New(ctx,
		resource.WithAttributes(
			attribute.String("service.name", serviceName),
			attribute.String("service.version", cfg.AppVersion),
			attribute.String("deployment.environment", cfg.AppEnv),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("telemetry: failed to build resource: %w", err)
	}

	traceOpts := []otlptracehttp.Option{
		otlptracehttp.WithEndpointURL(fmt.Sprintf("%s/api/%s/v1/traces", endpoint, org)),
		otlptracehttp.WithTimeout(exportTimeout),
	}
	metricOpts := []otlpmetrichttp.Option{
		otlpmetrichttp.WithEndpointURL(fmt.Sprintf("%s/api/%s/v1/metrics", endpoint, org)),
		otlpmetrichttp.WithTimeout(exportTimeout),
	}
	logOpts := []otlploghttp.Option{
		otlploghttp.WithEndpointURL(fmt.Sprintf("%s/api/%s/v1/logs", endpoint, org)),
		otlploghttp.WithTimeout(exportTimeout),
	}
	if len(headers) > 0 {
		traceOpts = append(traceOpts, otlptracehttp.WithHeaders(headers))
		metricOpts = append(metricOpts, otlpmetrichttp.WithHeaders(headers))
		logOpts = append(logOpts, otlploghttp.WithHeaders(headers))
	}

	traceExp, err := otlptracehttp.New(ctx, traceOpts...)
	if err != nil {
		return nil, fmt.Errorf("telemetry: failed to create trace exporter: %w", err)
	}

	sampleRate := clampSampleRate(cfg.OTelTraceSampleRate)
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(traceExp),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(sampleRate))),
	)

	metricExp, err := otlpmetrichttp.New(ctx, metricOpts...)
	if err != nil {
		_ = tp.Shutdown(ctx)
		return nil, fmt.Errorf("telemetry: failed to create metric exporter: %w", err)
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExp)),
		sdkmetric.WithResource(res),
	)

	logExp, err := otlploghttp.New(ctx, logOpts...)
	if err != nil {
		_ = mp.Shutdown(ctx)
		_ = tp.Shutdown(ctx)
		return nil, fmt.Errorf("telemetry: failed to create log exporter: %w", err)
	}

	lp := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewBatchProcessor(logExp)),
		sdklog.WithResource(res),
	)

	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))
	// Route OTel SDK internal errors to stderr directly so they never loop back
	// into slog.Default() -> otelslog -> BatchLogProcessor when exports fail.
	stderrLog := newConsoleLogger(cfg, os.Stderr)
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(otelErr error) {
		if otelErr != nil {
			stderrLog.Error("opentelemetry export error", slog.Any("error", otelErr))
		}
	}))
	global.SetLoggerProvider(lp)

	if err := registerRuntimeMetrics(mp, stderrLog); err != nil {
		stderrLog.Warn("failed to register go runtime metrics", slog.Any("error", err))
	}

	return &Providers{
		TracerProvider: tp,
		MeterProvider:  mp,
		LoggerProvider: lp,
	}, nil
}

func registerRuntimeMetrics(mp *sdkmetric.MeterProvider, log *slog.Logger) error {
	meter := mp.Meter("github.com/bagusyanuar/made-printing-backend/internal/telemetry/runtime")

	goroutines, err := meter.Int64ObservableGauge(
		"go.goroutines",
		metric.WithDescription("Number of goroutines that currently exist"),
		metric.WithUnit("{goroutine}"),
	)
	if err != nil {
		return err
	}

	heapAlloc, err := meter.Int64ObservableGauge(
		"go.memory.heap_alloc_bytes",
		metric.WithDescription("Bytes of allocated heap objects"),
		metric.WithUnit("By"),
	)
	if err != nil {
		return err
	}

	heapInuse, err := meter.Int64ObservableGauge(
		"go.memory.heap_inuse_bytes",
		metric.WithDescription("Bytes in in-use spans"),
		metric.WithUnit("By"),
	)
	if err != nil {
		return err
	}

	gcCount, err := meter.Int64ObservableCounter(
		"go.gc.count",
		metric.WithDescription("Number of completed GC cycles"),
		metric.WithUnit("{cycle}"),
	)
	if err != nil {
		return err
	}

	_, err = meter.RegisterCallback(func(_ context.Context, o metric.Observer) error {
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		o.ObserveInt64(goroutines, int64(runtime.NumGoroutine()))
		o.ObserveInt64(heapAlloc, int64(ms.HeapAlloc))
		o.ObserveInt64(heapInuse, int64(ms.HeapInuse))
		o.ObserveInt64(gcCount, int64(ms.NumGC))
		return nil
	}, goroutines, heapAlloc, heapInuse, gcCount)
	if err != nil && log != nil {
		return err
	}
	return nil
}

// Shutdown flushes buffered telemetry spans, metrics, and logs, then closes each provider.
func (p *Providers) Shutdown(ctx context.Context) error {
	if p == nil {
		return nil
	}

	var errs []error
	if p.LoggerProvider != nil {
		if err := p.LoggerProvider.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("logger provider shutdown: %w", err))
		}
	}
	if p.MeterProvider != nil {
		if err := p.MeterProvider.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("meter provider shutdown: %w", err))
		}
	}
	if p.TracerProvider != nil {
		if err := p.TracerProvider.Shutdown(ctx); err != nil {
			errs = append(errs, fmt.Errorf("tracer provider shutdown: %w", err))
		}
	}

	return errors.Join(errs...)
}

// NewLogger builds the application slog.Logger targeting stdout, and bridges records
// to OpenTelemetry when providers.LoggerProvider is configured.
func NewLogger(cfg *config.Config, providers *Providers) *slog.Logger {
	return NewLoggerWithWriter(cfg, providers, os.Stdout)
}

// NewLoggerWithWriter builds a slog.Logger writing console output to w and optionally bridging to OpenTelemetry.
func NewLoggerWithWriter(cfg *config.Config, providers *Providers, w io.Writer) *slog.Logger {
	if w == nil {
		w = os.Stdout
	}

	level := parseLevel(cfg)
	consoleHandler := newConsoleHandler(cfg, w, level)

	if providers == nil || providers.LoggerProvider == nil {
		return slog.New(consoleHandler)
	}

	otelHandler := otelslog.NewHandler(
		resolveServiceName(cfg),
		otelslog.WithLoggerProvider(providers.LoggerProvider),
	)

	return slog.New(&multiHandler{
		minLevel: level,
		handlers: []slog.Handler{consoleHandler, otelHandler},
	})
}

func newConsoleLogger(cfg *config.Config, w io.Writer) *slog.Logger {
	return slog.New(newConsoleHandler(cfg, w, parseLevel(cfg)))
}

func newConsoleHandler(cfg *config.Config, w io.Writer, level slog.Level) slog.Handler {
	opts := &slog.HandlerOptions{Level: level}
	var handler slog.Handler
	if cfg != nil && strings.EqualFold(strings.TrimSpace(cfg.LogFormat), "text") {
		handler = slog.NewTextHandler(w, opts)
	} else {
		handler = slog.NewJSONHandler(w, opts)
	}
	return &traceContextHandler{next: handler}
}

func resolveServiceName(cfg *config.Config) string {
	if cfg != nil {
		if s := strings.TrimSpace(cfg.OTelServiceName); s != "" {
			return s
		}
		if s := strings.TrimSpace(cfg.AppName); s != "" {
			return s
		}
	}
	return defaultServiceName
}

func resolveEndpoint(cfg *config.Config) string {
	if cfg != nil {
		if e := strings.TrimRight(strings.TrimSpace(cfg.OTelEndpoint), "/"); e != "" {
			return e
		}
	}
	return defaultEndpoint
}

func resolveOrg(cfg *config.Config) string {
	if cfg != nil {
		if o := strings.Trim(strings.TrimSpace(cfg.OTelOrg), "/"); o != "" {
			return o
		}
	}
	return defaultOrg
}

func buildAuthHeaders(user, password string) map[string]string {
	user = strings.TrimSpace(user)
	if user == "" && password == "" {
		return nil
	}
	token := base64.StdEncoding.EncodeToString([]byte(user + ":" + password))
	return map[string]string{
		"Authorization": "Basic " + token,
	}
}

func clampSampleRate(rate float64) float64 {
	if rate < 0 {
		return 0
	}
	if rate > 1 {
		return 1
	}
	return rate
}

func parseLevel(cfg *config.Config) slog.Level {
	if cfg == nil {
		return slog.LevelInfo
	}
	switch strings.ToLower(strings.TrimSpace(cfg.LogLevel)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// traceContextHandler enriches console logs with trace_id and span_id when a valid span exists in ctx.
type traceContextHandler struct {
	next slog.Handler
}

func (h *traceContextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h *traceContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if ctx != nil {
		sc := trace.SpanFromContext(ctx).SpanContext()
		if sc.IsValid() {
			r = r.Clone()
			r.AddAttrs(
				slog.String("trace_id", sc.TraceID().String()),
				slog.String("span_id", sc.SpanID().String()),
			)
		}
	}
	return h.next.Handle(ctx, r)
}

func (h *traceContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &traceContextHandler{next: h.next.WithAttrs(attrs)}
}

func (h *traceContextHandler) WithGroup(name string) slog.Handler {
	return &traceContextHandler{next: h.next.WithGroup(name)}
}

// multiHandler fans out log records to multiple slog handlers while enforcing minLevel.
type multiHandler struct {
	minLevel slog.Level
	handlers []slog.Handler
}

func (h *multiHandler) Enabled(ctx context.Context, level slog.Level) bool {
	if level < h.minLevel {
		return false
	}
	for _, sub := range h.handlers {
		if sub.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (h *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level < h.minLevel {
		return nil
	}
	var errs []error
	for _, sub := range h.handlers {
		if sub.Enabled(ctx, r.Level) {
			if err := sub.Handle(ctx, r.Clone()); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func (h *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	cloned := make([]slog.Handler, len(h.handlers))
	for i, sub := range h.handlers {
		cloned[i] = sub.WithAttrs(attrs)
	}
	return &multiHandler{minLevel: h.minLevel, handlers: cloned}
}

func (h *multiHandler) WithGroup(name string) slog.Handler {
	cloned := make([]slog.Handler, len(h.handlers))
	for i, sub := range h.handlers {
		cloned[i] = sub.WithGroup(name)
	}
	return &multiHandler{minLevel: h.minLevel, handlers: cloned}
}
