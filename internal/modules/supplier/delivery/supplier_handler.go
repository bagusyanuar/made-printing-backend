package delivery

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// SupplierHandler handles HTTP transport for supplier management endpoints.
type SupplierHandler struct {
	uc  usecase.SupplierUsecase
	log *slog.Logger
}

// RegisterSupplierRoutes mounts supplier endpoints to the Fiber router.
func RegisterSupplierRoutes(
	router fiber.Router,
	uc usecase.SupplierUsecase,
	jwtManager *jwt.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) *SupplierHandler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &SupplierHandler{uc: uc, log: log}

	guard := func(perm string) fiber.Handler {
		if checker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(checker, perm)
	}

	group := router.Group("/suppliers", middleware.Auth(jwtManager))
	group.Get("", guard("suppliers:read"), h.List)
	group.Get("/lookup", h.GetLookup)
	group.Put("/reorder", guard("suppliers:update"), h.Reorder)
	group.Post("", guard("suppliers:create"), h.Create)
	group.Get("/:id", guard("suppliers:read"), h.GetByID)
	group.Put("/:id", guard("suppliers:update"), h.Update)
	group.Patch("/:id/sequence", guard("suppliers:update"), h.SetSequence)
	group.Delete("/:id", guard("suppliers:delete"), h.Delete)

	return h
}

// List godoc
// @Summary      List suppliers
// @Description  Get a paginated list of suppliers ordered by sequence and name
// @Tags         suppliers
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        search    query     string  false  "Search by name, contact_name, phone, or email"
// @Success      200       {object}  response.PaginatedResponse{data=[]usecase.SupplierResponse}
// @Failure      401       {object}  response.ErrorResponse
// @Failure      403       {object}  response.ErrorResponse
// @Router       /suppliers [get]
func (h *SupplierHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseSupplierFilter(c)

	items, total, err := h.uc.List(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "suppliers retrieved successfully", items, meta)
}

// GetLookup godoc
// @Summary      Supplier lookup
// @Description  Get lightweight PII-free supplier references ordered by sequence and name for UI dropdowns
// @Tags         suppliers
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        search    query     string  false  "Search by supplier name"
// @Success      200       {object}  response.PaginatedResponse{data=[]domain.SupplierLookup}
// @Failure      401       {object}  response.ErrorResponse
// @Router       /suppliers/lookup [get]
func (h *SupplierHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseSupplierFilter(c)

	lookups, total, err := h.uc.GetLookup(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "supplier lookup retrieved successfully", lookups, meta)
}

// GetByID godoc
// @Summary      Get supplier by ID
// @Description  Get details of a supplier by UUID
// @Tags         suppliers
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Supplier UUID"
// @Success      200  {object}  response.SuccessResponse{data=usecase.SupplierResponse}
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /suppliers/{id} [get]
func (h *SupplierHandler) GetByID(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid supplier id")
	}

	item, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "supplier retrieved successfully", item)
}

// Create godoc
// @Summary      Create supplier
// @Description  Create a new supplier
// @Tags         suppliers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateSupplierRequest  true  "Create Supplier Payload"
// @Success      201      {object}  response.SuccessResponse{data=usecase.SupplierResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /suppliers [post]
func (h *SupplierHandler) Create(c fiber.Ctx) error {
	var req CreateSupplierRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Create(c.Context(), usecase.CreateSupplierInput{
		ID:          req.ID,
		Name:        req.Name,
		ContactName: req.ContactName,
		Phone:       req.Phone,
		Email:       req.Email,
		Address:     req.Address,
		Sequence:    req.Sequence,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "supplier created successfully", item)
}

// Update godoc
// @Summary      Update supplier
// @Description  Modify an existing supplier
// @Tags         suppliers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                 true  "Supplier UUID"
// @Param        request  body      UpdateSupplierRequest  true  "Update Supplier Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.SupplierResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /suppliers/{id} [put]
func (h *SupplierHandler) Update(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid supplier id")
	}

	var req UpdateSupplierRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Update(c.Context(), id, usecase.UpdateSupplierInput{
		Name:        req.Name,
		ContactName: req.ContactName,
		Phone:       req.Phone,
		Email:       req.Email,
		Address:     req.Address,
		Sequence:    req.Sequence,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "supplier updated successfully", item)
}

// SetSequence godoc
// @Summary      Move supplier sequence
// @Description  Move a supplier to a target sequence and auto-shift surrounding suppliers atomically
// @Tags         suppliers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                      true  "Supplier UUID"
// @Param        request  body      SetSupplierSequenceRequest  true  "Target Sequence Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.SupplierResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /suppliers/{id}/sequence [patch]
func (h *SupplierHandler) SetSequence(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid supplier id")
	}

	var req SetSupplierSequenceRequest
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

	return response.Success(c, fiber.StatusOK, "supplier sequence updated successfully", item)
}

// Reorder godoc
// @Summary      Reorder suppliers
// @Description  Bulk update sequence order of suppliers in a single atomic transaction
// @Tags         suppliers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      ReorderSuppliersRequest  true  "Reorder Payload"
// @Success      200      {object}  response.SuccessResponse
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /suppliers/reorder [put]
func (h *SupplierHandler) Reorder(c fiber.Ctx) error {
	var req ReorderSuppliersRequest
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

	return response.Success(c, fiber.StatusOK, "suppliers reordered successfully", nil)
}

// Delete godoc
// @Summary      Delete supplier
// @Description  Soft-delete a supplier by UUID (resets sequence to 0 and shifts remaining items)
// @Tags         suppliers
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Supplier UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /suppliers/{id} [delete]
func (h *SupplierHandler) Delete(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid supplier id")
	}

	if err := h.uc.Delete(c.Context(), id); err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "supplier deleted successfully", nil)
}

func (h *SupplierHandler) mapError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrSupplierNotFound):
		return response.Fail(c, fiber.StatusNotFound, "SUPPLIER_NOT_FOUND", "supplier not found")
	case errors.Is(err, domain.ErrInvalidSequence):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_SEQUENCE", "sequence must be at least 1")
	case errors.Is(err, domain.ErrSequenceOutOfBounds):
		return response.Fail(c, fiber.StatusBadRequest, "SEQUENCE_OUT_OF_BOUNDS", "target sequence exceeds maximum active sequence")
	default:
		h.log.ErrorContext(c.Context(), "unexpected error in supplier handler", slog.Any("error", err))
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

func parseSupplierFilter(c fiber.Ctx) domain.SupplierFilter {
	var search *string
	if q := strings.TrimSpace(c.Query("search")); q != "" {
		search = ptr.Ptr(q)
	}
	return domain.SupplierFilter{Search: search}
}

func toPageQuery(params response.PaginationParams) domain.PageQuery {
	return domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	}
}
