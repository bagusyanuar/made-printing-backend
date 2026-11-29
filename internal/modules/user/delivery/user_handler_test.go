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

	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/delivery"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type mockUserUsecase struct {
	listFn           func(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*usecase.UserResponse, int64, error)
	getLookupFn      func(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.UserLookup, int64, error)
	getByIDFn        func(ctx context.Context, id string) (*usecase.UserResponse, error)
	createFn         func(ctx context.Context, input usecase.CreateUserInput) (*usecase.UserResponse, error)
	updateFn         func(ctx context.Context, id string, input usecase.UpdateUserInput) (*usecase.UserResponse, error)
	updateStatusFn   func(ctx context.Context, id string, status string) (*usecase.UserResponse, error)
	changePasswordFn func(ctx context.Context, id string, newPassword string) error
	deleteFn         func(ctx context.Context, id string) error
}

func (m *mockUserUsecase) List(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*usecase.UserResponse, int64, error) {
	if m.listFn != nil {
		return m.listFn(ctx, filter, page)
	}
	return []*usecase.UserResponse{}, 0, nil
}

func (m *mockUserUsecase) GetLookup(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.UserLookup, int64, error) {
	if m.getLookupFn != nil {
		return m.getLookupFn(ctx, filter, page)
	}
	return []*domain.UserLookup{}, 0, nil
}

func (m *mockUserUsecase) GetByID(ctx context.Context, id string) (*usecase.UserResponse, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, domain.ErrUserNotFound
}

func (m *mockUserUsecase) Create(ctx context.Context, input usecase.CreateUserInput) (*usecase.UserResponse, error) {
	if m.createFn != nil {
		return m.createFn(ctx, input)
	}
	return nil, nil
}

func (m *mockUserUsecase) Update(ctx context.Context, id string, input usecase.UpdateUserInput) (*usecase.UserResponse, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, input)
	}
	return nil, nil
}

func (m *mockUserUsecase) UpdateStatus(ctx context.Context, id string, status string) (*usecase.UserResponse, error) {
	if m.updateStatusFn != nil {
		return m.updateStatusFn(ctx, id, status)
	}
	return nil, nil
}

func (m *mockUserUsecase) ChangePassword(ctx context.Context, id string, newPassword string) error {
	if m.changePasswordFn != nil {
		return m.changePasswordFn(ctx, id, newPassword)
	}
	return nil
}

func (m *mockUserUsecase) Delete(ctx context.Context, id string) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func setupHandlerApp(t *testing.T, uc usecase.UserUsecase) (*fiber.App, string) {
	t.Helper()

	priv, pub, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)

	jwtManager := jwt.NewRSAManager(priv, pub, "made-printing-test", "made-printing-test")
	token, err := jwtManager.GenerateToken(jwt.TokenPayload{
		UserID:   uuid.NewString(),
		Name:     "Admin",
		Duration: time.Hour,
	})
	require.NoError(t, err)

	app := fiber.New()
	v1 := app.Group("/api/v1")
	delivery.RegisterUserRoutes(v1, uc, jwtManager, nil, slog.New(slog.DiscardHandler))
	return app, token
}

func TestUserHandler_RequiresAuth(t *testing.T) {
	app, _ := setupHandlerApp(t, &mockUserUsecase{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
}

func TestUserHandler_ListAndLookup(t *testing.T) {
	userID := uuid.NewString()

	t.Run("list users", func(t *testing.T) {
		uc := &mockUserUsecase{
			listFn: func(_ context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*usecase.UserResponse, int64, error) {
				assert.Equal(t, 1, page.Page)
				assert.Equal(t, 10, page.PerPage)
				return []*usecase.UserResponse{
					{ID: userID, Username: "kasir1", Name: ptr.Ptr("Kasir Satu"), Status: domain.StatusActive},
				}, 1, nil
			},
		}
		app, token := setupHandlerApp(t, uc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users?page=1&per_page=10", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var body map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.True(t, body["success"].(bool))
		assert.Equal(t, "users retrieved successfully", body["message"])
		assert.NotNil(t, body["meta"])
	})

	t.Run("get lookup", func(t *testing.T) {
		uc := &mockUserUsecase{
			getLookupFn: func(_ context.Context, _ domain.UserFilter, _ domain.PageQuery) ([]*domain.UserLookup, int64, error) {
				return []*domain.UserLookup{
					{ID: userID, Name: "Kasir Satu", Username: "kasir1"},
				}, 1, nil
			},
		}
		app, token := setupHandlerApp(t, uc)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/lookup", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var body map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.Equal(t, "user lookup retrieved successfully", body["message"])
	})
}

func TestUserHandler_GetByID(t *testing.T) {
	validID := uuid.NewString()

	t.Run("invalid uuid", func(t *testing.T) {
		app, token := setupHandlerApp(t, &mockUserUsecase{})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/not-a-uuid", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})

	t.Run("not found", func(t *testing.T) {
		app, token := setupHandlerApp(t, &mockUserUsecase{})
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/"+validID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("found", func(t *testing.T) {
		uc := &mockUserUsecase{
			getByIDFn: func(_ context.Context, id string) (*usecase.UserResponse, error) {
				return &usecase.UserResponse{ID: id, Username: "designer1", Status: domain.StatusActive}, nil
			},
		}
		app, token := setupHandlerApp(t, uc)
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users/"+validID, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var body map[string]any
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
		assert.Equal(t, "user retrieved successfully", body["message"])
	})
}

func TestUserHandler_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		uc := &mockUserUsecase{
			createFn: func(_ context.Context, input usecase.CreateUserInput) (*usecase.UserResponse, error) {
				return &usecase.UserResponse{
					ID:       uuid.NewString(),
					Username: input.Username,
					Status:   domain.StatusActive,
				}, nil
			},
		}
		app, token := setupHandlerApp(t, uc)

		payload, _ := json.Marshal(delivery.CreateUserRequest{
			Username: "kasir1",
			Password: "Password123!",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
	})

	t.Run("validation error returns 422", func(t *testing.T) {
		app, token := setupHandlerApp(t, &mockUserUsecase{})

		payload, _ := json.Marshal(map[string]any{
			"username": "ab",
			"password": "123",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)
	})

	t.Run("duplicate username returns 409", func(t *testing.T) {
		uc := &mockUserUsecase{
			createFn: func(_ context.Context, _ usecase.CreateUserInput) (*usecase.UserResponse, error) {
				return nil, domain.ErrUsernameAlreadyExists
			},
		}
		app, token := setupHandlerApp(t, uc)

		payload, _ := json.Marshal(delivery.CreateUserRequest{
			Username: "kasir1",
			Password: "Password123!",
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusConflict, resp.StatusCode)
	})
}

func TestUserHandler_UpdateStatusPasswordDelete(t *testing.T) {
	validID := uuid.NewString()

	t.Run("update user", func(t *testing.T) {
		uc := &mockUserUsecase{
			updateFn: func(_ context.Context, id string, input usecase.UpdateUserInput) (*usecase.UserResponse, error) {
				return &usecase.UserResponse{ID: id, Username: *input.Username, Status: domain.StatusActive}, nil
			},
		}
		app, token := setupHandlerApp(t, uc)

		payload, _ := json.Marshal(map[string]any{"username": "kasir_baru"})
		req := httptest.NewRequest(http.MethodPut, "/api/v1/users/"+validID, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("update status", func(t *testing.T) {
		uc := &mockUserUsecase{
			updateStatusFn: func(_ context.Context, id string, status string) (*usecase.UserResponse, error) {
				return &usecase.UserResponse{ID: id, Username: "kasir1", Status: status}, nil
			},
		}
		app, token := setupHandlerApp(t, uc)

		payload, _ := json.Marshal(delivery.UpdateUserStatusRequest{Status: "INACTIVE"})
		req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/"+validID+"/status", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("change password", func(t *testing.T) {
		app, token := setupHandlerApp(t, &mockUserUsecase{})

		payload, _ := json.Marshal(delivery.ChangePasswordRequest{NewPassword: "NewPassword123!"})
		req := httptest.NewRequest(http.MethodPut, "/api/v1/users/"+validID+"/password", bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("delete user", func(t *testing.T) {
		app, token := setupHandlerApp(t, &mockUserUsecase{})
		req := httptest.NewRequest(http.MethodDelete, "/api/v1/users/"+validID, nil)
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})
}
