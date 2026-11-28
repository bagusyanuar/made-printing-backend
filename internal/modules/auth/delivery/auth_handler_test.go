package delivery_test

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
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/auth/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/auth/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/auth/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
)

type mockAuthUsecase struct {
	loginFn          func(ctx context.Context, input usecase.LoginInput) (*usecase.AuthOutput, error)
	refreshTokenFn   func(ctx context.Context, refreshToken string) (*authdomain.TokenPair, error)
	meFn             func(ctx context.Context, userID string) (*usecase.UserProfileOutput, error)
	changePasswordFn func(ctx context.Context, input usecase.ChangePasswordInput) error
}

func (m *mockAuthUsecase) Login(ctx context.Context, input usecase.LoginInput) (*usecase.AuthOutput, error) {
	if m.loginFn != nil {
		return m.loginFn(ctx, input)
	}
	return nil, nil
}

func (m *mockAuthUsecase) RefreshToken(ctx context.Context, refreshToken string) (*authdomain.TokenPair, error) {
	if m.refreshTokenFn != nil {
		return m.refreshTokenFn(ctx, refreshToken)
	}
	return nil, nil
}

func (m *mockAuthUsecase) Me(ctx context.Context, userID string) (*usecase.UserProfileOutput, error) {
	if m.meFn != nil {
		return m.meFn(ctx, userID)
	}
	return nil, nil
}

func (m *mockAuthUsecase) ChangePassword(ctx context.Context, input usecase.ChangePasswordInput) error {
	if m.changePasswordFn != nil {
		return m.changePasswordFn(ctx, input)
	}
	return nil
}

func setupAuthTestApp(t *testing.T, uc usecase.AuthUsecase, cookieCfg delivery.CookieConfig) (*fiber.App, string) {
	t.Helper()

	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)

	jwtMgr := jwt.NewRSAManager(priv, pub, "made-printing-test", "made-printing-test")
	token, err := jwtMgr.GenerateToken(jwt.TokenPayload{
		UserID:   uuid.NewString(),
		Name:     "Tester",
		Duration: time.Hour,
	})
	require.NoError(t, err)

	app := fiber.New()
	v1 := app.Group("/api/v1")
	delivery.RegisterAuthRoutes(v1, uc, jwtMgr, cookieCfg, slog.New(slog.DiscardHandler))
	return app, token
}

func TestAuthHandler_LoginAndCookieAttributes(t *testing.T) {
	t.Run("local cookie sets HttpOnly without Secure", func(t *testing.T) {
		uc := &mockAuthUsecase{
			loginFn: func(_ context.Context, input usecase.LoginInput) (*usecase.AuthOutput, error) {
				return &usecase.AuthOutput{
					User: usecase.UserOutput{ID: "u-1", Username: input.Identifier, Status: "ACTIVE"},
					Tokens: authdomain.TokenPair{
						AccessToken:  "access-jwt",
						RefreshToken: "refresh-jwt",
						TokenType:    "Bearer",
						ExpiresIn:    3600,
					},
				}, nil
			},
		}

		app, _ := setupAuthTestApp(t, uc, delivery.CookieConfig{
			Name:     "refresh_token",
			Secure:   false,
			SameSite: "Lax",
			MaxAge:   7 * 24 * time.Hour,
		})

		payload, _ := json.Marshal(delivery.LoginRequest{Identifier: "kasir1", Password: "Password123!"})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		// Verify refresh_token is in Set-Cookie and NOT exposed in JSON response body
		var body map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		data := body["data"].(map[string]any)
		tokens := data["tokens"].(map[string]any)
		assert.Equal(t, "access-jwt", tokens["access_token"])
		assert.Nil(t, tokens["refresh_token"])

		cookies := resp.Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, "refresh_token", cookies[0].Name)
		assert.Equal(t, "refresh-jwt", cookies[0].Value)
		assert.True(t, cookies[0].HttpOnly)
		assert.False(t, cookies[0].Secure)
	})

	t.Run("production cross-site cookie sets Secure, SameSite=None, Partitioned", func(t *testing.T) {
		uc := &mockAuthUsecase{
			loginFn: func(_ context.Context, input usecase.LoginInput) (*usecase.AuthOutput, error) {
				return &usecase.AuthOutput{
					User: usecase.UserOutput{ID: "u-1", Username: input.Identifier, Status: "ACTIVE"},
					Tokens: authdomain.TokenPair{
						AccessToken:  "access-jwt",
						RefreshToken: "refresh-jwt",
						TokenType:    "Bearer",
					},
				}, nil
			},
		}

		app, _ := setupAuthTestApp(t, uc, delivery.CookieConfig{
			Name:        "refresh_token",
			Secure:      true,
			SameSite:    "None",
			Partitioned: true,
			MaxAge:      7 * 24 * time.Hour,
		})

		payload, _ := json.Marshal(delivery.LoginRequest{Identifier: "kasir1", Password: "Password123!"})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		cookies := resp.Cookies()
		require.Len(t, cookies, 1)
		assert.True(t, cookies[0].HttpOnly)
		assert.True(t, cookies[0].Secure)

		setCookie := resp.Header.Get("Set-Cookie")
		assert.Contains(t, setCookie, "SameSite=None")
		assert.Contains(t, setCookie, "Partitioned")
	})

	t.Run("too many attempts returns 429", func(t *testing.T) {
		uc := &mockAuthUsecase{
			loginFn: func(_ context.Context, _ usecase.LoginInput) (*usecase.AuthOutput, error) {
				return nil, authdomain.ErrTooManyAttempts
			},
		}
		app, _ := setupAuthTestApp(t, uc, delivery.CookieConfig{})

		payload, _ := json.Marshal(delivery.LoginRequest{Identifier: "kasir1", Password: "Password123!"})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusTooManyRequests, resp.StatusCode)
	})
}

func TestAuthHandler_RefreshLogoutMePassword(t *testing.T) {
	t.Run("refresh without cookie returns 401", func(t *testing.T) {
		app, _ := setupAuthTestApp(t, &mockAuthUsecase{}, delivery.CookieConfig{})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("refresh with cookie rotates cookie", func(t *testing.T) {
		uc := &mockAuthUsecase{
			refreshTokenFn: func(_ context.Context, rt string) (*authdomain.TokenPair, error) {
				assert.Equal(t, "old-rt", rt)
				return &authdomain.TokenPair{
					AccessToken:  "new-at",
					RefreshToken: "new-rt",
					TokenType:    "Bearer",
				}, nil
			},
		}
		app, _ := setupAuthTestApp(t, uc, delivery.CookieConfig{Name: "refresh_token"})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", nil)
		req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "old-rt"})

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		cookies := resp.Cookies()
		require.Len(t, cookies, 1)
		assert.Equal(t, "new-rt", cookies[0].Value)
	})

	t.Run("logout clears cookie with matching attributes", func(t *testing.T) {
		app, _ := setupAuthTestApp(t, &mockAuthUsecase{}, delivery.CookieConfig{
			Name:        "refresh_token",
			Secure:      true,
			SameSite:    "None",
			Partitioned: true,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		cookies := resp.Cookies()
		require.Len(t, cookies, 1)
		assert.True(t, cookies[0].HttpOnly)
		assert.True(t, cookies[0].Secure)

		setCookie := resp.Header.Get("Set-Cookie")
		assert.Contains(t, setCookie, "refresh_token=;")
		assert.Contains(t, setCookie, "SameSite=None")
		assert.Contains(t, setCookie, "Partitioned")
	})

	t.Run("me requires auth and returns profile", func(t *testing.T) {
		uc := &mockAuthUsecase{
			meFn: func(_ context.Context, userID string) (*usecase.UserProfileOutput, error) {
				return &usecase.UserProfileOutput{ID: userID, Username: "kasir1", Status: "ACTIVE"}, nil
			},
		}
		app, token := setupAuthTestApp(t, uc, delivery.CookieConfig{})

		unauthReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		unauthResp, err := app.Test(unauthReq)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnauthorized, unauthResp.StatusCode)

		authReq := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		authReq.Header.Set("Authorization", "Bearer "+token)
		authResp, err := app.Test(authReq)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, authResp.StatusCode)
	})

	t.Run("change password returns 200", func(t *testing.T) {
		app, token := setupAuthTestApp(t, &mockAuthUsecase{}, delivery.CookieConfig{})
		payload, _ := json.Marshal(delivery.ChangePasswordRequest{
			CurrentPassword: "OldPassword1!",
			NewPassword:     "NewPassword1!",
		})
		req := httptest.NewRequest(http.MethodPut, "/api/v1/auth/me/password", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}
