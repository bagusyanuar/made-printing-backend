package delivery

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// UserHandler handles HTTP transport for user management endpoints.
type UserHandler struct {
	uc  usecase.UserUsecase
	log *slog.Logger
}

// RegisterUserRoutes mounts protected user endpoints to the Fiber router.
func RegisterUserRoutes(router fiber.Router, uc usecase.UserUsecase, jwtManager *jwt.Manager, log *slog.Logger) *UserHandler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &UserHandler{uc: uc, log: log}

	userGroup := router.Group("/users", middleware.Auth(jwtManager))
	userGroup.Get("", h.List)
	userGroup.Get("/lookup", h.GetLookup)
	userGroup.Post("", h.Create)
	userGroup.Get("/:id", h.GetByID)
	userGroup.Put("/:id", h.Update)
	userGroup.Patch("/:id/status", h.UpdateStatus)
	userGroup.Put("/:id/password", h.ChangePassword)
	userGroup.Delete("/:id", h.Delete)

	return h
}

// List returns paginated users filtered by optional status and search query.
func (h *UserHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseUserFilter(c)

	users, total, err := h.uc.List(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "users retrieved successfully", users, meta)
}

// GetLookup returns lightweight active user references for UI comboboxes and dropdowns.
func (h *UserHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseUserFilter(c)

	lookups, total, err := h.uc.GetLookup(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "user lookup retrieved successfully", lookups, meta)
}

// GetByID returns details of a user by UUID.
func (h *UserHandler) GetByID(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}

	user, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user retrieved successfully", user)
}

// Create inserts a new user account.
func (h *UserHandler) Create(c fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	user, err := h.uc.Create(c.Context(), usecase.CreateUserInput{
		ID:       req.ID,
		Username: req.Username,
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		PIN:      req.PIN,
		Status:   req.Status,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "user created successfully", user)
}

// Update modifies profile attributes of an existing user.
func (h *UserHandler) Update(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}

	var req UpdateUserRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	user, err := h.uc.Update(c.Context(), id, usecase.UpdateUserInput{
		Username: req.Username,
		Name:     req.Name,
		Email:    req.Email,
		PIN:      req.PIN,
		Status:   req.Status,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user updated successfully", user)
}

// UpdateStatus updates a user's active status.
func (h *UserHandler) UpdateStatus(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}

	var req UpdateUserStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	user, err := h.uc.UpdateStatus(c.Context(), id, req.Status)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user status updated successfully", user)
}

// ChangePassword updates a user's password.
func (h *UserHandler) ChangePassword(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}

	var req ChangePasswordRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	if err := h.uc.ChangePassword(c.Context(), id, req.NewPassword); err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user password updated successfully", nil)
}

// Delete soft-deletes a user by UUID.
func (h *UserHandler) Delete(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}

	if err := h.uc.Delete(c.Context(), id); err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user deleted successfully", nil)
}

func (h *UserHandler) mapError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		return response.Fail(c, fiber.StatusNotFound, "USER_NOT_FOUND", "user not found")
	case errors.Is(err, domain.ErrUsernameAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "USERNAME_ALREADY_EXISTS", "username is already taken")
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "EMAIL_ALREADY_EXISTS", "email is already registered")
	case errors.Is(err, domain.ErrInvalidStatus):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_STATUS", "invalid user status")
	case errors.Is(err, domain.ErrPasswordTooLong):
		return response.Fail(c, fiber.StatusBadRequest, "PASSWORD_TOO_LONG", "password exceeds maximum allowed length of 72 bytes")
	default:
		h.log.ErrorContext(c.Context(), "unexpected error in user handler", slog.Any("error", err))
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}
}

func parseUUIDParam(c fiber.Ctx, key string) (string, bool) {
	id := strings.TrimSpace(c.Params(key))
	if err := uuid.Validate(id); err != nil {
		return "", false
	}
	return id, true
}

func parseUserFilter(c fiber.Ctx) domain.UserFilter {
	var status *string
	if s := strings.TrimSpace(c.Query("status")); s != "" {
		status = ptr.Ptr(strings.ToUpper(s))
	}

	var search *string
	if q := strings.TrimSpace(c.Query("search")); q != "" {
		search = ptr.Ptr(q)
	}

	return domain.UserFilter{
		Status: status,
		Search: search,
	}
}

func toPageQuery(params response.PaginationParams) domain.PageQuery {
	return domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	}
}
