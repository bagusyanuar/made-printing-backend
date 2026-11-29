package delivery

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// ResellerHandler handles HTTP transport for reseller and customer level lookup endpoints.
type ResellerHandler struct {
	uc  usecase.ResellerUsecase
	log *slog.Logger
}

// RegisterResellerRoutes mounts reseller and customer-level lookup endpoints to the Fiber router.
func RegisterResellerRoutes(
	router fiber.Router,
	uc usecase.ResellerUsecase,
	jwtManager *jwt.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) *ResellerHandler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &ResellerHandler{uc: uc, log: log}

	guard := func(perm string) fiber.Handler {
		if checker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(checker, perm)
	}

	router.Get("/customer-levels/lookup", middleware.Auth(jwtManager), h.GetCustomerLevelLookup)

	group := router.Group("/resellers", middleware.Auth(jwtManager))
	group.Get("", guard("resellers:read"), h.List)
	group.Get("/lookup", h.GetLookup)
	group.Post("", guard("resellers:create"), h.Create)
	group.Get("/:id", guard("resellers:read"), h.GetByID)
	group.Put("/:id", guard("resellers:update"), h.Update)
	group.Delete("/:id", guard("resellers:delete"), h.Delete)

	return h
}

// List godoc
// @Summary      List resellers
// @Description  Get a paginated list of resellers / printing agencies
// @Tags         resellers
// @Produce      json
// @Security     BearerAuth
// @Param        page               query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page           query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        customer_level_id  query     string  false  "Filter by customer level UUID"
// @Param        search             query     string  false  "Search by name, email, or phone"
// @Success      200                {object}  response.PaginatedResponse{data=[]usecase.ResellerResponse}
// @Failure      401                {object}  response.ErrorResponse
// @Failure      403                {object}  response.ErrorResponse
// @Router       /resellers [get]
func (h *ResellerHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseResellerFilter(c)

	items, total, err := h.uc.List(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "resellers retrieved successfully", items, meta)
}

// GetLookup godoc
// @Summary      Reseller lookup
// @Description  Get lightweight reseller references (without PII) for UI dropdowns
// @Tags         resellers
// @Produce      json
// @Security     BearerAuth
// @Param        page               query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page           query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        customer_level_id  query     string  false  "Filter by customer level UUID"
// @Param        search             query     string  false  "Search by reseller name"
// @Success      200                {object}  response.PaginatedResponse{data=[]domain.ResellerLookup}
// @Failure      401                {object}  response.ErrorResponse
// @Router       /resellers/lookup [get]
func (h *ResellerHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseResellerFilter(c)

	lookups, total, err := h.uc.GetLookup(c.Context(), filter, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "reseller lookup retrieved successfully", lookups, meta)
}

// GetCustomerLevelLookup godoc
// @Summary      Customer level lookup
// @Description  Get lightweight customer pricing level references (End User, Reseller) for UI dropdowns
// @Tags         resellers
// @Produce      json
// @Security     BearerAuth
// @Param        page      query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page  query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        search    query     string  false  "Search by level name"
// @Success      200       {object}  response.PaginatedResponse{data=[]domain.CustomerLevelLookup}
// @Failure      401       {object}  response.ErrorResponse
// @Router       /customer-levels/lookup [get]
func (h *ResellerHandler) GetCustomerLevelLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	var search *string
	if q := strings.TrimSpace(c.Query("search")); q != "" {
		search = ptr.Ptr(q)
	}

	lookups, total, err := h.uc.GetCustomerLevelLookup(c.Context(), search, toPageQuery(params))
	if err != nil {
		return h.mapError(c, err)
	}

	meta := response.NewMeta(params.Page, params.PerPage, total)
	return response.SuccessWithMeta(c, fiber.StatusOK, "customer level lookup retrieved successfully", lookups, meta)
}

// GetByID godoc
// @Summary      Get reseller by ID
// @Description  Get details of a reseller by UUID
// @Tags         resellers
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Reseller UUID"
// @Success      200  {object}  response.SuccessResponse{data=usecase.ResellerResponse}
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /resellers/{id} [get]
func (h *ResellerHandler) GetByID(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid reseller id")
	}

	item, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "reseller retrieved successfully", item)
}

// Create godoc
// @Summary      Create reseller
// @Description  Create a new reseller / printing agency partner
// @Tags         resellers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request  body      CreateResellerRequest  true  "Create Reseller Payload"
// @Success      201      {object}  response.SuccessResponse{data=usecase.ResellerResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /resellers [post]
func (h *ResellerHandler) Create(c fiber.Ctx) error {
	var req CreateResellerRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Create(c.Context(), usecase.CreateResellerInput{
		ID:              req.ID,
		CustomerLevelID: req.CustomerLevelID,
		Name:            req.Name,
		Email:           req.Email,
		Phone:           req.Phone,
		Address:         req.Address,
		CreditLimit:     req.CreditLimit,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "reseller created successfully", item)
}

// Update godoc
// @Summary      Update reseller
// @Description  Modify an existing reseller
// @Tags         resellers
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id       path      string                 true  "Reseller UUID"
// @Param        request  body      UpdateResellerRequest  true  "Update Reseller Payload"
// @Success      200      {object}  response.SuccessResponse{data=usecase.ResellerResponse}
// @Failure      400      {object}  response.ErrorResponse
// @Failure      401      {object}  response.ErrorResponse
// @Failure      403      {object}  response.ErrorResponse
// @Failure      404      {object}  response.ErrorResponse
// @Failure      409      {object}  response.ErrorResponse
// @Failure      422      {object}  response.ErrorResponse
// @Router       /resellers/{id} [put]
func (h *ResellerHandler) Update(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid reseller id")
	}

	var req UpdateResellerRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "cannot parse request body")
	}

	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Update(c.Context(), id, usecase.UpdateResellerInput{
		CustomerLevelID: req.CustomerLevelID,
		Name:            req.Name,
		Email:           req.Email,
		Phone:           req.Phone,
		Address:         req.Address,
		CreditLimit:     req.CreditLimit,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "reseller updated successfully", item)
}

// Delete godoc
// @Summary      Delete reseller
// @Description  Soft-delete a reseller by UUID
// @Tags         resellers
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Reseller UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /resellers/{id} [delete]
func (h *ResellerHandler) Delete(c fiber.Ctx) error {
	id, ok := parseUUIDParam(c, "id")
	if !ok {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid reseller id")
	}

	if err := h.uc.Delete(c.Context(), id); err != nil {
		return h.mapError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "reseller deleted successfully", nil)
}

func (h *ResellerHandler) mapError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrResellerNotFound):
		return response.Fail(c, fiber.StatusNotFound, "RESELLER_NOT_FOUND", "reseller not found")
	case errors.Is(err, domain.ErrEmailAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "EMAIL_ALREADY_EXISTS", "email is already registered")
	case errors.Is(err, domain.ErrInvalidCustomerLevel):
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_CUSTOMER_LEVEL", "referenced customer level does not exist")
	case errors.Is(err, domain.ErrNegativeCreditLimit):
		return response.Fail(c, fiber.StatusBadRequest, "NEGATIVE_CREDIT_LIMIT", "credit limit cannot be negative")
	default:
		h.log.ErrorContext(c.Context(), "unexpected error in reseller handler", slog.Any("error", err))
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

func parseResellerFilter(c fiber.Ctx) domain.ResellerFilter {
	var levelID *string
	if raw := strings.TrimSpace(c.Query("customer_level_id")); raw != "" {
		levelID = ptr.Ptr(raw)
	}

	var search *string
	if q := strings.TrimSpace(c.Query("search")); q != "" {
		search = ptr.Ptr(q)
	}

	return domain.ResellerFilter{
		CustomerLevelID: levelID,
		Search:          search,
	}
}

func toPageQuery(params response.PaginationParams) domain.PageQuery {
	return domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	}
}
