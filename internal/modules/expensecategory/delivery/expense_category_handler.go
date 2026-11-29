package delivery

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// ExpenseCategoryHandler handles HTTP transport for expense category endpoints.
type ExpenseCategoryHandler struct {
	uc  usecase.ExpenseCategoryUsecase
	log *slog.Logger
}

// RegisterExpenseCategoryRoutes mounts expense category endpoints to the Fiber router.
func RegisterExpenseCategoryRoutes(
	router fiber.Router,
	uc usecase.ExpenseCategoryUsecase,
	jwtManager *jwt.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) *ExpenseCategoryHandler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &ExpenseCategoryHandler{uc: uc, log: log}

	guard := func(perm string) fiber.Handler {
		if checker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(checker, perm)
	}

	group := router.Group("/expense-categories", middleware.Auth(jwtManager))
	group.Get("", guard("expense_categories:read"), h.List)
	group.Get("/lookup", h.GetLookup)
	group.Put("/reorder", guard("expense_categories:update"), h.Reorder)
	group.Post("", guard("expense_categories:create"), h.Create)
	group.Get("/:id", guard("expense_categories:read"), h.GetByID)
	group.Put("/:id", guard("expense_categories:update"), h.Update)
	group.Patch("/:id/sequence", guard("expense_categories:update"), h.SetSequence)
	group.Delete("/:id", guard("expense_categories:delete"), h.Delete)

	return h
}

// List godoc
// @Summary      List expense categories
// @Description  Get a paginated list of expense categories
// @Tags         expense-categories
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        group     query     string  false  "Filter by group (PRODUCTION, OPERATIONAL)"
// @Param        search    query     string  false  "Search by name"
// @Success      200       {object}  response.PaginatedResponse
// @Failure      401       {object}  response.ErrorResponse
// @Failure      403       {object}  response.ErrorResponse
// @Router       /api/v1/expense-categories [get]
func (h *ExpenseCategoryHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseExpenseCategoryFilter(c)

	items, total, err := h.uc.List(c.Context(), filter, domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return response.SuccessWithMeta(c, fiber.StatusOK, "expense categories fetched", items, response.NewMeta(params.Page, params.PerPage, total))
}

// GetLookup godoc
// @Summary      Lookup expense categories
// @Description  Lightweight paginated list of expense categories for dropdown selection
// @Tags         expense-categories
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        group     query     string  false  "Filter by group (PRODUCTION, OPERATIONAL)"
// @Param        search    query     string  false  "Search by name"
// @Success      200       {object}  response.PaginatedResponse
// @Failure      401       {object}  response.ErrorResponse
// @Router       /api/v1/expense-categories/lookup [get]
func (h *ExpenseCategoryHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseExpenseCategoryFilter(c)

	items, total, err := h.uc.GetLookup(c.Context(), filter, domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return response.SuccessWithMeta(c, fiber.StatusOK, "expense categories lookup fetched", items, response.NewMeta(params.Page, params.PerPage, total))
}

// GetByID godoc
// @Summary      Get expense category by ID
// @Description  Get expense category details by UUID
// @Tags         expense-categories
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Expense category UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /api/v1/expense-categories/{id} [get]
func (h *ExpenseCategoryHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid expense category id")
	}

	item, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "expense category fetched", item)
}

// Create godoc
// @Summary      Create expense category
// @Description  Create a new expense category
// @Tags         expense-categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CreateExpenseCategoryRequest  true  "Create expense category payload"
// @Success      201   {object}  response.SuccessResponse
// @Failure      400   {object}  response.ErrorResponse
// @Failure      401   {object}  response.ErrorResponse
// @Failure      403   {object}  response.ErrorResponse
// @Failure      422   {object}  response.ErrorResponse
// @Router       /api/v1/expense-categories [post]
func (h *ExpenseCategoryHandler) Create(c fiber.Ctx) error {
	var req CreateExpenseCategoryRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "invalid request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Create(c.Context(), usecase.CreateExpenseCategoryInput{
		ID:                req.ID,
		Name:              req.Name,
		Group:             req.Group,
		ProductCategoryID: req.ProductCategoryID,
		Sequence:          req.Sequence,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "expense category created", item)
}

// Update godoc
// @Summary      Update expense category
// @Description  Update an existing expense category
// @Tags         expense-categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                        true  "Expense category UUID"
// @Param        body  body      UpdateExpenseCategoryRequest  true  "Update expense category payload"
// @Success      200   {object}  response.SuccessResponse
// @Failure      400   {object}  response.ErrorResponse
// @Failure      401   {object}  response.ErrorResponse
// @Failure      403   {object}  response.ErrorResponse
// @Failure      404   {object}  response.ErrorResponse
// @Failure      422   {object}  response.ErrorResponse
// @Router       /api/v1/expense-categories/{id} [put]
func (h *ExpenseCategoryHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid expense category id")
	}

	var req UpdateExpenseCategoryRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "invalid request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Update(c.Context(), id, usecase.UpdateExpenseCategoryInput{
		Name:              req.Name,
		Group:             req.Group,
		ProductCategoryID: req.ProductCategoryID,
		ClearProdCategory: req.ClearProdCategory,
		Sequence:          req.Sequence,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "expense category updated", item)
}

// SetSequence godoc
// @Summary      Set expense category sequence
// @Description  Move an expense category to a target sequence and auto-shift others
// @Tags         expense-categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                             true  "Expense category UUID"
// @Param        body  body      SetExpenseCategorySequenceRequest  true  "Target sequence"
// @Success      200   {object}  response.SuccessResponse
// @Failure      400   {object}  response.ErrorResponse
// @Failure      401   {object}  response.ErrorResponse
// @Failure      403   {object}  response.ErrorResponse
// @Failure      404   {object}  response.ErrorResponse
// @Failure      422   {object}  response.ErrorResponse
// @Router       /api/v1/expense-categories/{id}/sequence [patch]
func (h *ExpenseCategoryHandler) SetSequence(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid expense category id")
	}

	var req SetExpenseCategorySequenceRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "invalid request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.SetSequence(c.Context(), id, req.Sequence)
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "expense category sequence updated", item)
}

// Reorder godoc
// @Summary      Reorder expense categories
// @Description  Bulk-update expense category display sequences
// @Tags         expense-categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      ReorderExpenseCategoriesRequest  true  "Ordered expense category sequence pairs"
// @Success      200   {object}  response.SuccessResponse
// @Failure      400   {object}  response.ErrorResponse
// @Failure      401   {object}  response.ErrorResponse
// @Failure      403   {object}  response.ErrorResponse
// @Failure      422   {object}  response.ErrorResponse
// @Router       /api/v1/expense-categories/reorder [put]
func (h *ExpenseCategoryHandler) Reorder(c fiber.Ctx) error {
	var req ReorderExpenseCategoriesRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "invalid request body")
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
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "expense categories reordered", nil)
}

// Delete godoc
// @Summary      Delete expense category
// @Description  Soft-delete an expense category
// @Tags         expense-categories
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Expense category UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /api/v1/expense-categories/{id} [delete]
func (h *ExpenseCategoryHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid expense category id")
	}

	if err := h.uc.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "expense category deleted", nil)
}

func parseExpenseCategoryFilter(c fiber.Ctx) domain.ExpenseCategoryFilter {
	var filter domain.ExpenseCategoryFilter
	if rawGroup := strings.TrimSpace(c.Query("group")); rawGroup != "" {
		filter.Group = ptr.Ptr(rawGroup)
	}
	if rawSearch := strings.TrimSpace(c.Query("search")); rawSearch != "" {
		filter.Search = ptr.Ptr(rawSearch)
	}
	return filter
}

func (h *ExpenseCategoryHandler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrExpenseCategoryNotFound):
		return response.Fail(c, fiber.StatusNotFound, "EXPENSE_CATEGORY_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrProductCategoryNotFound):
		return response.Fail(c, fiber.StatusNotFound, "PRODUCT_CATEGORY_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrInvalidGroup), errors.Is(err, domain.ErrInvalidSequence):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", err.Error())
	default:
		h.log.ErrorContext(c.Context(), "unexpected expensecategory handler error", slog.Any("error", err))
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}
