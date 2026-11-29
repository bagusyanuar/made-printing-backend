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
func RegisterUserRoutes(
	router fiber.Router,
	uc usecase.UserUsecase,
	jwtManager *jwt.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) *UserHandler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &UserHandler{uc: uc, log: log}

	guard := func(perm string) fiber.Handler {
		if checker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(checker, perm)
	}

	userGroup := router.Group("/users", middleware.Auth(jwtManager))
	userGroup.Get("", guard("users:read"), h.List)
	userGroup.Get("/lookup", h.GetLookup)
	userGroup.Post("", guard("users:create"), h.Create)
	userGroup.Get("/:id", guard("users:read"), h.GetByID)
	userGroup.Put("/:id", guard("users:update"), h.Update)
	userGroup.Patch("/:id/status", guard("users:update"), h.UpdateStatus)
	userGroup.Put("/:id/password", guard("users:update"), h.ChangePassword)
	userGroup.Delete("/:id", guard("users:delete"), h.Delete)

	return h
}

// List godoc
// @Summary      List users
// @Description  Get a paginated list of users filtered by optional status and search query
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "Page number (default 1)"                  default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)"     default(20)
// @Param        status    query     string  false  "Filter by status (ACTIVE, INACTIVE, SUSPENDED)"
// @Param        search    query     string  false  "Search by username, name, or email"
// @Success      200       {object}  response.PaginatedResponse{data=[]usecase.UserResponse}
// @Failure      401       {object}  response.ErrorResponse
// @Failure      500       {object}  response.ErrorResponse
// @Router       /users [get]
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

// GetLookup godoc
// @Summary      User lookup
// @Description  Get lightweight active user references for UI comboboxes and dropdowns
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "Page number (default 1)"                  default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)"     default(20)
// @Param        search    query     string  false  "Search by username or name"
// @Success      200       {object}  response.PaginatedResponse{data=[]domain.UserLookup}
// @Failure      401       {object}  response.ErrorResponse
// @Failure      500       {object}  response.ErrorResponse
// @Router       /users/lookup [get]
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

// GetByID godoc
// @Summary      Get user by ID
// @Description  Get details of a user by UUID
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "User UUID"
// @Success      200  {object}  response.SuccessResponse{data=usecase.UserResponse}
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /users/{id} [get]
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

// Create godoc
// @Summary      Create user
// @Description  Create a new user account
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateUserRequest  true  "Create User Payload"
// @Success      201      {object}  response.SuccessResponse{data=usecase.UserResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /users [post]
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

// Update godoc
// @Summary      Update user
// @Description  Modify profile attributes of an existing user
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string             true  "User UUID"
// @Param        request  body      UpdateUserRequest  true  "Update User Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.UserResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /users/{id} [put]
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

// UpdateStatus godoc
// @Summary      Update user status
// @Description  Update a user's active status (ACTIVE, INACTIVE, SUSPENDED)
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                   true  "User UUID"
// @Param        request  body      UpdateUserStatusRequest  true  "Update Status Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.UserResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /users/{id}/status [patch]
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

// ChangePassword godoc
// @Summary      Reset user password
// @Description  Update a user's password by UUID
// @Tags         users
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                 true  "User UUID"
// @Param        request  body      ChangePasswordRequest  true  "Change Password Payload"
// @Success      200      {object}  response.SuccessResponse
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /users/{id}/password [put]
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

// Delete godoc
// @Summary      Delete user
// @Description  Soft-delete a user by UUID
// @Tags         users
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "User UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /users/{id} [delete]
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
