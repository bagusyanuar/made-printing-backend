package middleware_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/pkg/contextutil"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

func setupTestJWT(t *testing.T, ttl time.Duration) (*jwt.Manager, string) {
	t.Helper()

	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)

	mgr := jwt.NewRSAManager(priv, pub, "made-printing-test", "made-printing-test")
	token, err := mgr.GenerateToken(jwt.TokenPayload{
		UserID:   "user-123",
		Email:    "kasir@madeprinting.id",
		Name:     "Kasir Satu",
		Role:     "CASHIER",
		RoleID:   "role-1",
		Duration: ttl,
	})
	require.NoError(t, err)

	return mgr, token
}

func TestAuthMiddleware(t *testing.T) {
	t.Run("missing header returns 401", func(t *testing.T) {
		mgr, _ := setupTestJWT(t, time.Hour)
		app := fiber.New()
		app.Get("/protected", middleware.Auth(mgr), func(c fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("invalid bearer format returns 401", func(t *testing.T) {
		mgr, _ := setupTestJWT(t, time.Hour)
		app := fiber.New()
		app.Get("/protected", middleware.Auth(mgr), func(c fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Basic abc")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("expired token returns 401", func(t *testing.T) {
		mgr, token := setupTestJWT(t, -time.Minute)
		app := fiber.New()
		app.Get("/protected", middleware.Auth(mgr), func(c fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("valid token populates contextutil claims", func(t *testing.T) {
		mgr, token := setupTestJWT(t, time.Hour)
		app := fiber.New()
		app.Get("/protected", middleware.Auth(mgr), func(c fiber.Ctx) error {
			userID, err := contextutil.GetUserID(c)
			if err != nil || userID != "user-123" {
				return c.SendStatus(http.StatusInternalServerError)
			}
			if contextutil.GetUserEmail(c) != "kasir@madeprinting.id" {
				return c.SendStatus(http.StatusInternalServerError)
			}
			if contextutil.GetUserRole(c) != "CASHIER" || contextutil.GetUserRoleID(c) != "role-1" {
				return c.SendStatus(http.StatusInternalServerError)
			}
			return c.SendStatus(http.StatusOK)
		})

		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}

func TestCORS(t *testing.T) {
	app := fiber.New()
	app.Use(middleware.CORS([]string{"http://localhost:5173"}))
	app.Get("/ping", func(c fiber.Ctx) error {
		return c.SendString("pong")
	})

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "http://localhost:5173", resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(t, "true", resp.Header.Get("Access-Control-Allow-Credentials"))
}

func TestOTelMiddleware(t *testing.T) {
	spanRecorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spanRecorder))
	metricReader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(metricReader))

	prevTP := otel.GetTracerProvider()
	prevMP := otel.GetMeterProvider()
	otel.SetTracerProvider(tp)
	otel.SetMeterProvider(mp)
	t.Cleanup(func() {
		otel.SetTracerProvider(prevTP)
		otel.SetMeterProvider(prevMP)
		_ = tp.Shutdown(context.Background())
		_ = mp.Shutdown(context.Background())
	})

	var logBuf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	app := fiber.New()
	app.Use(middleware.OTel("made-printing-test", log))
	app.Get("/orders/:id", func(c fiber.Ctx) error {
		sc := trace.SpanFromContext(c.Context()).SpanContext()
		require.True(t, sc.IsValid(), "expected active span context propagated via c.Context()")
		return c.SendStatus(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/orders/123", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	endedSpans := spanRecorder.Ended()
	require.Len(t, endedSpans, 1)
	assert.Equal(t, "GET /orders/:id", endedSpans[0].Name())

	var rm metricdata.ResourceMetrics
	require.NoError(t, metricReader.Collect(context.Background(), &rm))
	require.NotEmpty(t, rm.ScopeMetrics)

	metricNames := make([]string, 0)
	for _, sm := range rm.ScopeMetrics {
		for _, m := range sm.Metrics {
			metricNames = append(metricNames, m.Name)
		}
	}
	assert.Contains(t, metricNames, "http.server.request.count")
	assert.Contains(t, metricNames, "http.server.request.duration")

	var logEntry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(logBuf.Bytes()), &logEntry))
	assert.Equal(t, "http request completed", logEntry["msg"])
	assert.Equal(t, "/orders/:id", logEntry["path"])
	assert.Equal(t, float64(http.StatusOK), logEntry["status_code"])
}

func TestOTelPayloadLogging_SanitizationAndModes(t *testing.T) {
	var logBuf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	// 1. Production mode (LogAllPayloads: false) -> 200 OK omits body, 422 logs sanitized body
	prodApp := fiber.New()
	prodApp.Use(middleware.OTelWithOptions("made-printing-prod", log, middleware.OTelOptions{LogAllPayloads: false}))
	prodApp.Post("/login", func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})
	prodApp.Post("/orders", func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusUnprocessableEntity)
	})

	req := httptest.NewRequest(http.MethodPost, "/login?token=secret-123&mode=pos", bytes.NewBufferString(`{"email":"a@b.com","password":"my-password"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := prodApp.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var okEntry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(logBuf.Bytes()), &okEntry))
	assert.NotContains(t, okEntry, "request_body")
	assert.Contains(t, okEntry["query"], "mode=pos")
	assert.Contains(t, okEntry["query"], "%5BREDACTED%5D")
	assert.NotContains(t, okEntry["query"], "secret-123")

	logBuf.Reset()
	req = httptest.NewRequest(http.MethodPost, "/orders", bytes.NewBufferString(`{"name":"Banner","pin":"9999"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = prodApp.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

	var errEntry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(logBuf.Bytes()), &errEntry))
	assert.Contains(t, errEntry["request_body"], `"name":"Banner"`)
	assert.Contains(t, errEntry["request_body"], `"pin":"[REDACTED]"`)
	assert.NotContains(t, errEntry["request_body"], "9999")

	// 2. Dev/staging mode (LogAllPayloads: true) -> 200 OK logs sanitized body
	logBuf.Reset()
	devApp := fiber.New()
	devApp.Use(middleware.OTelWithOptions("made-printing-dev", log, middleware.OTelOptions{LogAllPayloads: true}))
	devApp.Post("/users", func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusCreated)
	})

	req = httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(`{"name":"Budi","password":"123"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = devApp.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var devEntry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(logBuf.Bytes()), &devEntry))
	assert.Contains(t, devEntry["request_body"], `"name":"Budi"`)
	assert.Contains(t, devEntry["request_body"], `"password":"[REDACTED]"`)
}

func TestOTelAuthSpanEnrichment(t *testing.T) {
	spanRecorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spanRecorder))
	prevTP := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	defer otel.SetTracerProvider(prevTP)

	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr := jwt.NewRSAManager(priv, pub, "test", "test")
	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{
		UserID:   "user-123",
		Role:     "CASHIER",
		Duration: time.Hour,
	})
	require.NoError(t, err)

	var logBuf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelInfo}))

	app := fiber.New()
	app.Use(middleware.OTel("made-printing-test", log))
	app.Get("/me", middleware.Auth(jwtMgr), func(c fiber.Ctx) error {
		return c.SendStatus(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	endedSpans := spanRecorder.Ended()
	require.Len(t, endedSpans, 1)

	attrMap := make(map[string]string)
	for _, attr := range endedSpans[0].Attributes() {
		attrMap[string(attr.Key)] = attr.Value.AsString()
	}
	assert.Equal(t, "user-123", attrMap["enduser.id"])
	assert.Equal(t, "CASHIER", attrMap["enduser.role"])

	var logEntry map[string]any
	require.NoError(t, json.Unmarshal(bytes.TrimSpace(logBuf.Bytes()), &logEntry))
	assert.Equal(t, "user-123", logEntry["user_id"])
	assert.Equal(t, "CASHIER", logEntry["user_role"])
}
