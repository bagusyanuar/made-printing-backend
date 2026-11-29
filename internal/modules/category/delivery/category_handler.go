package delivery

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// CategoryHandler handles HTTP transport for product category endpoints.
type CategoryHandler struct {
	uc  usecase.CategoryUsecase
	log *slog.Logger
}

// RegisterCategoryRoutes mounts category endpoints to the Fiber router.
func RegisterCategoryRoutes(
	router fiber.Router,
	uc usecase.CategoryUsecase,
	jwtManager *jwt.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) *CategoryHandler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &CategoryHandler{uc: uc, log: log}

	guard := func(perm string) fiber.Handler {
		if checker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(checker, perm)
	}

	group := router.Group("/categories", middleware.Auth(jwtManager))
	group.Get("", guard("categories:read"), h.List)
	group.Get("/lookup", h.GetLookup)
	group.Put("/reorder", guard("categories:update"), h.Reorder)
	group.Post("", guard("categories:create"), h.Create)
	group.Get("/:id", guard("categories:read"), h.GetByID)
	group.Put("/:id", guard("categories:update"), h.Update)
	group.Patch("/:id/spk-category", guard("categories:update"), h.SetSPKCategory)
	group.Patch("/:id/sequence", guard("categories:update"), h.SetSequence)
	group.Delete("/:id", guard("categories:delete"), h.Delete)

	return h
}

// List godoc
// @Summary      List categories
// @Description  Get a paginated list of product categories ordered by sequence and name
// @Tags         categories
// @Produce      json
// @Security     BearerAuth
// @Param        page           query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page       query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        is_production  query     bool    false  "Filter by production flag (true/false)"
// @Param        search         query     string  false  "Search by category name"
// @Success      200            {object}  response.PaginatedResponse{data=[]usecase.CategoryResponse}
// @Failure      401            {object}  response.ErrorResponse
// @Failure      403            {object}  response.ErrorResponse
// @Router       /categories [get]
func (h *CategoryHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseCategoryFilter(c)

	items, total, err := h.uc.List(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "categories retrieved successfully", items, meta)
}

// GetLookup godoc
// @Summary      Category lookup
// @Description  Get lightweight category references ordered by master sequence and name for UI dropdowns
// @Tags         categories
// @Produce      json
// @Security     BearerAuth
// @Param        page           query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page       query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        is_production  query     bool    false  "Filter by production flag (true/false)"
// @Param        search         query     string  false  "Search by category name"
// @Success      200            {object}  response.PaginatedResponse{data=[]domain.CategoryLookup}
// @Failure      401            {object}  response.ErrorResponse
// @Router       /categories/lookup [get]
func (h *CategoryHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseCategoryFilter(c)

	lookups, total, err := h.uc.GetLookup(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "category lookup retrieved successfully", lookups, meta)
}

// GetByID godoc
// @Summary      Get category by ID
// @Description  Get details of a product category by UUID
// @Tags         categories
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Category UUID"
// @Success      200  {object}  response.SuccessResponse{data=usecase.CategoryResponse}
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /categories/{id} [get]
func (h *CategoryHandler) GetByID(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid category id")
	}

	item, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "category retrieved successfully", item)
}

// Create godoc
// @Summary      Create category
// @Description  Create a new product category
// @Tags         categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateCategoryRequest  true  "Create Category Payload"
// @Success      201      {object}  response.SuccessResponse{data=usecase.CategoryResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /categories [post]
func (h *CategoryHandler) Create(c fiber.Ctx) error {
	var req CreateCategoryRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Create(c.Context(), usecase.CreateCategoryInput{
		ID:            req.ID,
		Name:          req.Name,
		Sequence:      req.Sequence,
		SPKCategoryID: req.SPKCategoryID,
		IsProduction:  req.IsProduction,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "category created successfully", item)
}

// Update godoc
// @Summary      Update category
// @Description  Modify an existing product category
// @Tags         categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                 true  "Category UUID"
// @Param        request  body      UpdateCategoryRequest  true  "Update Category Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.CategoryResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /categories/{id} [put]
func (h *CategoryHandler) Update(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid category id")
	}

	var req UpdateCategoryRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Update(c.Context(), id, usecase.UpdateCategoryInput{
		Name:          req.Name,
		Sequence:      req.Sequence,
		SPKCategoryID: req.SPKCategoryID,
		IsProduction:  req.IsProduction,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "category updated successfully", item)
}

// SetSPKCategory godoc
// @Summary      Set SPK parent category
// @Description  Set or clear spk_category_id for SPK grouping
// @Tags         categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                 true  "Category UUID"
// @Param        request  body      SetSPKCategoryRequest  true  "SPK Category Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.CategoryResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /categories/{id}/spk-category [patch]
func (h *CategoryHandler) SetSPKCategory(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid category id")
	}

	var req SetSPKCategoryRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.SetSPKCategory(c.Context(), id, req.SPKCategoryID)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "category spk parent updated successfully", item)
}

// SetSequence godoc
// @Summary      Move category sequence
// @Description  Move a category to a target sequence and auto-shift surrounding categories atomically
// @Tags         categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                      true  "Category UUID"
// @Param        request  body      SetCategorySequenceRequest  true  "Target Sequence Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.CategoryResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /categories/{id}/sequence [patch]
func (h *CategoryHandler) SetSequence(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid category id")
	}

	var req SetCategorySequenceRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.SetSequence(c.Context(), id, req.Sequence)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "category sequence updated successfully", item)
}

// Reorder godoc
// @Summary      Reorder categories
// @Description  Bulk update sequence order of categories in a single atomic transaction
// @Tags         categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      ReorderCategoriesRequest  true  "Reorder Payload"
// @Success      200      {object}  response.SuccessResponse
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /categories/reorder [put]
func (h *CategoryHandler) Reorder(c fiber.Ctx) error {
	var req ReorderCategoriesRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	items := make([]domain.ReorderItem, len(req.Items))
	for i, it := range req.Items {
		items[i] = domain.ReorderItem{
			ID:       it.ID,
			Sequence: it.Sequence,
		}
	}

	if err := h.uc.Reorder(c.Context(), items); err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "categories reordered successfully", nil)
}

// Delete godoc
// @Summary      Delete category
// @Description  Soft-delete a product category by UUID
// @Tags         categories
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Category UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /categories/{id} [delete]
func (h *CategoryHandler) Delete(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid category id")
	}

	if err := h.uc.Delete(c.Context(), id); err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "category deleted successfully", nil)
}

func (h *CategoryHandler) mapError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrCategoryNotFound):
		return response.Fail(c, fiber.StatusNotFound, "CATEGORY_NOT_FOUND", "category not found")
	case errors.Is(err, domain.ErrInvalidSPKCategory):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_SPK_CATEGORY", "referenced spk category does not exist")
	case errors.Is(err, domain.ErrSelfSPKCategory):
		return response.Fail(c, fiber.StatusBadRequest, "SELF_SPK_CATEGORY", "category cannot reference itself as spk category")
	case errors.Is(err, domain.ErrInvalidSequence):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_SEQUENCE", "sequence must be at least 1")
	case errors.Is(err, domain.ErrSequenceOutOfBounds):
		return response.Fail(c, fiber.StatusBadRequest, "SEQUENCE_OUT_OF_BOUNDS", "target sequence exceeds maximum active sequence")
	default:
		h.log.ErrorContext(c.Context(), "unexpected error in category handler", slog.Any("error", err))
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

func parseCategoryFilter(c fiber.Ctx) domain.CategoryFilter {
	var isProduction *bool
	if raw := strings.TrimSpace(c.Query("is_production")); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			isProduction = ptr.Ptr(parsed)
		}
	}

	var search *string
	if q := strings.TrimSpace(c.Query("search")); q != "" {
		search = ptr.Ptr(q)
	}

	return domain.CategoryFilter{
		IsProduction: isProduction,
		Search:       search,
	}
}

func toPageQuery(params response.PaginationParams) domain.PageQuery {
	return domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	}
}
