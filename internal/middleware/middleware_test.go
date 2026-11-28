package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
