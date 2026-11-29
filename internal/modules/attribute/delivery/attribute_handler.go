package delivery

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// AttributeHandler handles HTTP transport for product attribute endpoints.
type AttributeHandler struct {
	uc  usecase.AttributeUsecase
	log *slog.Logger
}

// RegisterAttributeRoutes mounts attribute endpoints to the Fiber router.
func RegisterAttributeRoutes(
	router fiber.Router,
	uc usecase.AttributeUsecase,
	jwtManager *jwt.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) *AttributeHandler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &AttributeHandler{uc: uc, log: log}

	guard := func(perm string) fiber.Handler {
		if checker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(checker, perm)
	}

	group := router.Group("/attributes", middleware.Auth(jwtManager))
	group.Get("", guard("attributes:read"), h.List)
	group.Get("/lookup", h.GetLookup)
	group.Post("", guard("attributes:create"), h.Create)
	group.Get("/:id", guard("attributes:read"), h.GetByID)
	group.Put("/:id", guard("attributes:update"), h.Update)
	group.Delete("/:id", guard("attributes:delete"), h.Delete)

	return h
}

// List godoc
// @Summary      List attributes
// @Description  Get a paginated list of product variant attributes with their options
// @Tags         attributes
// @Produce      json
// @Security     BearerAuth
// @Param        page        query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page    query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        value_type  query     string  false  "Filter by value_type (text, number, boolean, options)"
// @Param        search      query     string  false  "Search by name or code"
// @Success      200         {object}  response.PaginatedResponse{data=[]usecase.AttributeResponse}
// @Failure      401         {object}  response.ErrorResponse
// @Failure      403         {object}  response.ErrorResponse
// @Router       /attributes [get]
func (h *AttributeHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseAttributeFilter(c)

	items, total, err := h.uc.List(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "attributes retrieved successfully", items, meta)
}

// GetLookup godoc
// @Summary      Attribute lookup
// @Description  Get lightweight attribute references and options for UI product/variant forms
// @Tags         attributes
// @Produce      json
// @Security     BearerAuth
// @Param        page        query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page    query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        value_type  query     string  false  "Filter by value_type (text, number, boolean, options)"
// @Param        search      query     string  false  "Search by name or code"
// @Success      200         {object}  response.PaginatedResponse{data=[]domain.AttributeLookup}
// @Failure      401         {object}  response.ErrorResponse
// @Router       /attributes/lookup [get]
func (h *AttributeHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseAttributeFilter(c)

	lookups, total, err := h.uc.GetLookup(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "attribute lookup retrieved successfully", lookups, meta)
}

// GetByID godoc
// @Summary      Get attribute by ID
// @Description  Get details of a product attribute and its options by UUID
// @Tags         attributes
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Attribute UUID"
// @Success      200  {object}  response.SuccessResponse{data=usecase.AttributeResponse}
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /attributes/{id} [get]
func (h *AttributeHandler) GetByID(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid attribute id")
	}

	item, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "attribute retrieved successfully", item)
}

// Create godoc
// @Summary      Create attribute
// @Description  Create a new product variant attribute with optional dropdown options
// @Tags         attributes
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateAttributeRequest  true  "Create Attribute Payload"
// @Success      201      {object}  response.SuccessResponse{data=usecase.AttributeResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /attributes [post]
func (h *AttributeHandler) Create(c fiber.Ctx) error {
	var req CreateAttributeRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Create(c.Context(), usecase.CreateAttributeInput{
		ID:        req.ID,
		Name:      req.Name,
		Code:      req.Code,
		ValueType: req.ValueType,
		Options:   toOptionInputs(req.Options),
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "attribute created successfully", item)
}

// Update godoc
// @Summary      Update attribute
// @Description  Modify an attribute and replace its options atomically
// @Tags         attributes
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                  true  "Attribute UUID"
// @Param        request  body      UpdateAttributeRequest  true  "Update Attribute Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.AttributeResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /attributes/{id} [put]
func (h *AttributeHandler) Update(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid attribute id")
	}

	var req UpdateAttributeRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	var opts []usecase.AttributeOptionInput
	if req.Options != nil {
		opts = toOptionInputs(req.Options)
	}

	item, err := h.uc.Update(c.Context(), id, usecase.UpdateAttributeInput{
		Name:      req.Name,
		Code:      req.Code,
		ValueType: req.ValueType,
		Options:   opts,
		Force:     strings.EqualFold(strings.TrimSpace(c.Query("force")), "true"),
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "attribute updated successfully", item)
}

// Delete godoc
// @Summary      Delete attribute
// @Description  Soft-delete an attribute and its options by UUID
// @Tags         attributes
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Attribute UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /attributes/{id} [delete]
func (h *AttributeHandler) Delete(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid attribute id")
	}

	if err := h.uc.Delete(c.Context(), id); err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "attribute deleted successfully", nil)
}

func (h *AttributeHandler) mapError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrAttributeNotFound):
		return response.Fail(c, fiber.StatusNotFound, "ATTRIBUTE_NOT_FOUND", "attribute not found")
	case errors.Is(err, domain.ErrAttributeCodeAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "ATTRIBUTE_CODE_ALREADY_EXISTS", "attribute code already exists")
	case errors.Is(err, domain.ErrAttributeOptionInUse):
		return response.Fail(c, fiber.StatusConflict, "ATTRIBUTE_OPTION_IN_USE", err.Error())
	case errors.Is(err, domain.ErrInvalidValueType):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_VALUE_TYPE", "invalid attribute value_type")
	case errors.Is(err, domain.ErrOptionsRequired):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "OPTIONS_REQUIRED", "at least one option is required when value_type is options")
	case errors.Is(err, domain.ErrDuplicateOptionValue):
		return response.Fail(c, fiber.StatusBadRequest, "DUPLICATE_OPTION_VALUE", "duplicate option value")
	default:
		h.log.ErrorContext(c.Context(), "unexpected error in attribute handler", slog.Any("error", err))
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "internal server error")
	}
}

func toOptionInputs(reqs []AttributeOptionRequest) []usecase.AttributeOptionInput {
	out := make([]usecase.AttributeOptionInput, len(reqs))
	for i, r := range reqs {
		out[i] = usecase.AttributeOptionInput{
			ID:    r.ID,
			Value: r.Value,
		}
	}
	return out
}

func parseUUIDParam(c fiber.Ctx, key string) (string, bool) {
	id := strings.TrimSpace(c.Params(key))
	if err := uuid.Validate(id); err != nil {
		return "", false
	}
	return id, true
}

func parseAttributeFilter(c fiber.Ctx) domain.AttributeFilter {
	var vt *string
	if raw := strings.TrimSpace(c.Query("value_type")); raw != "" {
		vt = ptr.Ptr(raw)
	}

	var search *string
	if q := strings.TrimSpace(c.Query("search")); q != "" {
		search = ptr.Ptr(q)
	}

	return domain.AttributeFilter{
		ValueType: vt,
		Search:    search,
	}
}

func toPageQuery(params response.PaginationParams) domain.PageQuery {
	return domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	}
}
