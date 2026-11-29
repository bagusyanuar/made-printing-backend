package telemetry_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/bagusyanuar/made-printing-backend/internal/config"
	"github.com/bagusyanuar/made-printing-backend/internal/telemetry"
)

func TestInit_DisabledReturnsNil(t *testing.T) {
	ctx := context.Background()

	providers, err := telemetry.Init(ctx, &config.Config{OTelEnabled: false})
	require.NoError(t, err)
	assert.Nil(t, providers)

	// Nil shutdown must safely no-op.
	require.NoError(t, providers.Shutdown(ctx))
}

func TestInit_ExportsTracesMetricsAndLogsToOpenObserve(t *testing.T) {
	var (
		mu       sync.Mutex
		paths    = make(map[string]int)
		authSeen = make([]string, 0)
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths[r.URL.Path]++
		authSeen = append(authSeen, r.Header.Get("Authorization"))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := &config.Config{
		AppName:             "made-printing-backend",
		AppVersion:          "0.1.0",
		AppEnv:              config.EnvLocal,
		LogLevel:            "info",
		LogFormat:           "json",
		OTelEnabled:         true,
		OTelServiceName:     "made-printing-backend",
		OTelEndpoint:        server.URL,
		OTelOrg:             "default",
		OTelAuthUser:        "admin@madeprinting.id",
		OTelAuthPassword:    "secret123",
		OTelTraceSampleRate: 1.0,
	}

	ctx := context.Background()
	providers, err := telemetry.Init(ctx, cfg)
	require.NoError(t, err)
	require.NotNil(t, providers)

	var stdoutBuf bytes.Buffer
	logger := telemetry.NewLoggerWithWriter(cfg, providers, &stdoutBuf)

	tracer := otel.GetTracerProvider().Tracer("telemetry-test")
	spanCtx, span := tracer.Start(ctx, "test-operation")
	spanSC := span.SpanContext()

	meter := otel.GetMeterProvider().Meter("telemetry-test")
	counter, err := meter.Int64Counter("test.counter")
	require.NoError(t, err)
	counter.Add(spanCtx, 1)

	logger.InfoContext(spanCtx, "hello openobserve")
	logger.DebugContext(spanCtx, "debug filtered out")
	span.End()

	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	require.NoError(t, providers.Shutdown(shutdownCtx))

	// Verify stdout contains JSON log enriched with trace_id and span_id, and respects LOG_LEVEL=info.
	stdoutStr := stdoutBuf.String()
	assert.Contains(t, stdoutStr, "hello openobserve")
	assert.NotContains(t, stdoutStr, "debug filtered out")

	var logEntry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(stdoutBuf.Bytes()), &logEntry))
	assert.Equal(t, spanSC.TraceID().String(), logEntry["trace_id"])
	assert.Equal(t, spanSC.SpanID().String(), logEntry["span_id"])

	// Verify traces, metrics, and logs all exported to OpenObserve endpoints with Basic Auth.
	mu.Lock()
	defer mu.Unlock()
	assert.GreaterOrEqual(t, paths["/api/default/v1/traces"], 1)
	assert.GreaterOrEqual(t, paths["/api/default/v1/metrics"], 1)
	assert.GreaterOrEqual(t, paths["/api/default/v1/logs"], 1)

	expectedAuth := "Basic " + base64.StdEncoding.EncodeToString([]byte("admin@madeprinting.id:secret123"))
	for _, hdr := range authSeen {
		assert.Equal(t, expectedAuth, hdr)
	}
}

func TestNewLoggerWithWriter_TraceContextWithoutOTelProvider(t *testing.T) {
	tp := sdktrace.NewTracerProvider()
	defer func() { _ = tp.Shutdown(context.Background()) }()

	ctx, span := tp.Tracer("unit").Start(context.Background(), "local-span")
	defer span.End()

	var buf bytes.Buffer
	logger := telemetry.NewLoggerWithWriter(&config.Config{
		LogLevel:  "debug",
		LogFormat: "json",
	}, nil, &buf)

	logger.DebugContext(ctx, "local log with trace", "module", "auth")

	var entry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry))
	assert.Equal(t, "local log with trace", entry["msg"])
	assert.Equal(t, "auth", entry["module"])
	assert.Equal(t, span.SpanContext().TraceID().String(), entry["trace_id"])
	assert.Equal(t, span.SpanContext().SpanID().String(), entry["span_id"])
}

func TestInit_ExportErrorDoesNotLoopIntoSlog(t *testing.T) {
	var logRequests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/default/v1/logs" {
			logRequests.Add(1)
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	cfg := &config.Config{
		AppName:             "made-printing-backend",
		AppVersion:          "0.1.0",
		AppEnv:              config.EnvLocal,
		LogLevel:            "info",
		LogFormat:           "json",
		OTelEnabled:         true,
		OTelServiceName:     "made-printing-backend",
		OTelEndpoint:        server.URL,
		OTelOrg:             "default",
		OTelAuthUser:        "admin@madeprinting.com",
		OTelAuthPassword:    "wrong",
		OTelTraceSampleRate: 1.0,
	}

	ctx := context.Background()
	providers, err := telemetry.Init(ctx, cfg)
	require.NoError(t, err)

	prevDefault := slog.Default()
	var buf bytes.Buffer
	logger := telemetry.NewLoggerWithWriter(cfg, providers, &buf)
	slog.SetDefault(logger)
	t.Cleanup(func() {
		slog.SetDefault(prevDefault)
	})

	logger.Info("single startup log")

	// Flush once; a 401 export error must not re-enter otelslog and amplify log requests.
	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_ = providers.Shutdown(shutdownCtx)

	assert.Equal(t, int32(1), logRequests.Load())
}
