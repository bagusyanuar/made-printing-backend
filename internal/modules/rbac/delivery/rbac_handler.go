package delivery

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// RBACHandler handles HTTP transport for RBAC role, permission checklist, and user role assignment endpoints.
type RBACHandler struct {
	uc  usecase.RBACUsecase
	log *slog.Logger
}

// RegisterRBACRoutes mounts RBAC endpoints to the Fiber router.
func RegisterRBACRoutes(
	router fiber.Router,
	uc usecase.RBACUsecase,
	jwtManager *jwt.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) *RBACHandler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &RBACHandler{uc: uc, log: log}

	rbacGroup := router.Group("/rbac", middleware.Auth(jwtManager))
	guard := func(perm string) fiber.Handler {
		if checker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(checker, perm)
	}

	// Permission catalog for UI checklist
	rbacGroup.Get("/permissions", guard("rbac:read"), h.ListPermissions)

	// Roles management + lightweight lookup (registered before /:id)
	rolesGroup := rbacGroup.Group("/roles")
	rolesGroup.Get("", guard("rbac:read"), h.ListRoles)
	rolesGroup.Get("/lookup", h.GetRoleLookup)
	rolesGroup.Post("", guard("rbac:manage"), h.CreateRole)
	rolesGroup.Get("/:id", guard("rbac:read"), h.GetRoleByID)
	rolesGroup.Put("/:id", guard("rbac:manage"), h.UpdateRole)
	rolesGroup.Delete("/:id", guard("rbac:manage"), h.DeleteRole)
	rolesGroup.Put("/:id/permissions", guard("rbac:manage"), h.SyncRolePermissions)

	// User role assignments
	rbacGroup.Get("/users/:userId/roles", guard("rbac:read"), h.GetUserRoles)
	rbacGroup.Put("/users/:userId/roles", guard("rbac:manage"), h.SyncUserRoles)

	return h
}

// ListPermissions godoc
// @Summary      List permission catalog
// @Description  Get all backend-registered permissions grouped by module for rendering the UI role checklist
// @Tags         rbac
// @Produce      json
// @Security     BearerAuth
// @Param        module  query     string  false  "Filter by module name (e.g. users, rbac)"
// @Success      200     {object}  response.SuccessResponse{data=[]usecase.PermissionGroupResponse}
// @Failure      401     {object}  response.ErrorResponse
// @Failure      403     {object}  response.ErrorResponse
// @Router       /rbac/permissions [get]
func (h *RBACHandler) ListPermissions(c fiber.Ctx) error {
	var module *string
	if m := strings.TrimSpace(c.Query("module")); m != "" {
		module = ptr.Ptr(m)
	}

	groups, err := h.uc.ListPermissions(c.Context(), module)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "permissions retrieved successfully", groups)
}

// ListRoles godoc
// @Summary      List roles
// @Description  Get a paginated list of RBAC roles
// @Tags         rbac
// @Produce      json
// @Security     BearerAuth
// @Param        page       query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page   query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        is_active  query     bool    false  "Filter by active status"
// @Param        search     query     string  false  "Search by role code or name"
// @Success      200        {object}  response.PaginatedResponse{data=[]usecase.RoleResponse}
// @Failure      401        {object}  response.ErrorResponse
// @Failure      403        {object}  response.ErrorResponse
// @Router       /rbac/roles [get]
func (h *RBACHandler) ListRoles(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseRoleFilter(c)

	roles, total, err := h.uc.ListRoles(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "roles retrieved successfully", roles, meta)
}

// GetRoleLookup godoc
// @Summary      Role lookup
// @Description  Get lightweight active role references for UI comboboxes and dropdowns
// @Tags         rbac
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        search    query     string  false  "Search by role code or name"
// @Success      200       {object}  response.PaginatedResponse{data=[]domain.RoleLookup}
// @Failure      401       {object}  response.ErrorResponse
// @Router       /rbac/roles/lookup [get]
func (h *RBACHandler) GetRoleLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseRoleFilter(c)

	lookups, total, err := h.uc.GetRoleLookup(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "role lookup retrieved successfully", lookups, meta)
}

// GetRoleByID godoc
// @Summary      Get role detail
// @Description  Get role metadata along with its assigned permissions
// @Tags         rbac
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Role UUID"
// @Success      200  {object}  response.SuccessResponse{data=usecase.RoleDetailResponse}
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /rbac/roles/{id} [get]
func (h *RBACHandler) GetRoleByID(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid role id")
	}

	role, err := h.uc.GetRoleByID(c.Context(), id)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "role retrieved successfully", role)
}

// CreateRole godoc
// @Summary      Create role
// @Description  Create a new custom RBAC role
// @Tags         rbac
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateRoleRequest  true  "Create Role Payload"
// @Success      201      {object}  response.SuccessResponse{data=usecase.RoleResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /rbac/roles [post]
func (h *RBACHandler) CreateRole(c fiber.Ctx) error {
	var req CreateRoleRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	role, err := h.uc.CreateRole(c.Context(), usecase.CreateRoleInput{
		ID:          req.ID,
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		IsActive:    req.IsActive,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "role created successfully", role)
}

// UpdateRole godoc
// @Summary      Update role
// @Description  Modify an existing RBAC role
// @Tags         rbac
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string             true  "Role UUID"
// @Param        request  body      UpdateRoleRequest  true  "Update Role Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.RoleResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /rbac/roles/{id} [put]
func (h *RBACHandler) UpdateRole(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid role id")
	}

	var req UpdateRoleRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	role, err := h.uc.UpdateRole(c.Context(), id, usecase.UpdateRoleInput{
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
		IsActive:    req.IsActive,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "role updated successfully", role)
}

// DeleteRole godoc
// @Summary      Delete role
// @Description  Soft-delete a custom RBAC role
// @Tags         rbac
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Role UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /rbac/roles/{id} [delete]
func (h *RBACHandler) DeleteRole(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid role id")
	}

	if err := h.uc.DeleteRole(c.Context(), id); err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "role deleted successfully", nil)
}

// SyncRolePermissions godoc
// @Summary      Sync role permissions
// @Description  Replace the checked permissions of a role in a single atomic transaction
// @Tags         rbac
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                      true  "Role UUID"
// @Param        request  body      SyncRolePermissionsRequest  true  "Permission IDs Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.RoleDetailResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /rbac/roles/{id}/permissions [put]
func (h *RBACHandler) SyncRolePermissions(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid role id")
	}

	var req SyncRolePermissionsRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	role, err := h.uc.SyncRolePermissions(c.Context(), id, req.PermissionIDs)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "role permissions updated successfully", role)
}

// GetUserRoles godoc
// @Summary      Get user roles and permissions
// @Description  Get assigned roles and effective permission codes for a user
// @Tags         rbac
// @Produce      json
// @Security     BearerAuth
// @Param        userId  path      string  true  "User UUID"
// @Success      200     {object}  response.SuccessResponse{data=usecase.UserRolesResponse}
// @Failure      400     {object}  response.ErrorResponse
// @Failure      401     {object}  response.ErrorResponse
// @Failure      403     {object}  response.ErrorResponse
// @Router       /rbac/users/{userId}/roles [get]
func (h *RBACHandler) GetUserRoles(c fiber.Ctx) error {
	userID, ok := parseUUIDParam(c, "userId")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}

	res, err := h.uc.GetUserRoles(c.Context(), userID)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user roles retrieved successfully", res)
}

// SyncUserRoles godoc
// @Summary      Assign roles to user
// @Description  Replace the assigned roles of a user in a single atomic transaction
// @Tags         rbac
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        userId   path      string                true  "User UUID"
// @Param        request  body      SyncUserRolesRequest  true  "Role IDs Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.UserRolesResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /rbac/users/{userId}/roles [put]
func (h *RBACHandler) SyncUserRoles(c fiber.Ctx) error {
	userID, ok := parseUUIDParam(c, "userId")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user id")
	}

	var req SyncUserRolesRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	res, err := h.uc.SyncUserRoles(c.Context(), userID, req.RoleIDs)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "user roles updated successfully", res)
}

func (h *RBACHandler) mapError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrRoleNotFound):
		return response.Fail(c, fiber.StatusNotFound, "ROLE_NOT_FOUND", "role not found")
	case errors.Is(err, domain.ErrRoleCodeAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "ROLE_CODE_ALREADY_EXISTS", "role code already exists")
	case errors.Is(err, domain.ErrSystemRoleProtected):
		return response.Fail(c, fiber.StatusForbidden, "SYSTEM_ROLE_PROTECTED", "system role cannot be modified or deleted")
	case errors.Is(err, domain.ErrCannotRemoveCriticalPermissions):
		return response.Fail(c, fiber.StatusForbidden, "CRITICAL_PERMISSIONS_PROTECTED", "cannot remove critical rbac permissions from OWNER role")
	case errors.Is(err, domain.ErrInvalidPermissions):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_PERMISSIONS", "one or more permissions are invalid")
	case errors.Is(err, domain.ErrInvalidRoles):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ROLES", "one or more roles are invalid or inactive")
	default:
		h.log.ErrorContext(c.Context(), "unexpected error in rbac handler", slog.Any("error", err))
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

func parseRoleFilter(c fiber.Ctx) domain.RoleFilter {
	var isActive *bool
	if raw := strings.TrimSpace(c.Query("is_active")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			isActive = ptr.Ptr(parsed)
		}
	}

	var search *string
	if q := strings.TrimSpace(c.Query("search")); q != "" {
		search = ptr.Ptr(q)
	}

	return domain.RoleFilter{
		IsActive: isActive,
		Search:   search,
	}
}

func toPageQuery(params response.PaginationParams) domain.PageQuery {
	return domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	}
}
