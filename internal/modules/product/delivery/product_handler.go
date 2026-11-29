package delivery

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/internal/middleware"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/domain"
	"github.com/bagusyanuar/made-printing-backend/internal/modules/product/usecase"
	"github.com/bagusyanuar/made-printing-backend/pkg/jwt"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
	"github.com/bagusyanuar/made-printing-backend/pkg/response"
)

// ProductHandler handles HTTP transport for product, variant, and price tier endpoints.
type ProductHandler struct {
	uc  usecase.ProductUsecase
	log *slog.Logger
}

// RegisterProductRoutes mounts product endpoints to the Fiber router.
func RegisterProductRoutes(
	router fiber.Router,
	uc usecase.ProductUsecase,
	jwtManager *jwt.Manager,
	checker middleware.PermissionChecker,
	log *slog.Logger,
) *ProductHandler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	h := &ProductHandler{uc: uc, log: log}

	guard := func(perm string) fiber.Handler {
		if checker == nil {
			return func(c fiber.Ctx) error { return c.Next() }
		}
		return middleware.RequirePermission(checker, perm)
	}

	group := router.Group("/products", middleware.Auth(jwtManager))
	group.Get("", guard("products:read"), h.List)
	group.Get("/lookup", h.GetLookup)
	group.Get("/check-price", h.CheckPrice)
	group.Put("/reorder", guard("products:update"), h.Reorder)
	group.Post("", guard("products:create"), h.Create)
	group.Get("/:id", guard("products:read"), h.GetByID)
	group.Put("/:id", guard("products:update"), h.Update)
	group.Patch("/:id/sequence", guard("products:update"), h.SetSequence)
	group.Delete("/:id", guard("products:delete"), h.Delete)

	group.Post("/:product_id/variants", guard("products:update"), h.CreateVariant)
	group.Put("/:product_id/variants/:variant_id", guard("products:update"), h.UpdateVariant)
	group.Delete("/:product_id/variants/:variant_id", guard("products:update"), h.DeleteVariant)

	return h
}

// List godoc
// @Summary      List products
// @Description  Get a paginated list of products with variants, attributes, and price tiers
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        page           query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page       query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        category_id    query     string  false  "Filter by category UUID"
// @Param        is_production  query     bool    false  "Filter by category is_production"
// @Param        search         query     string  false  "Search by name or SKU"
// @Success      200            {object}  response.PaginatedResponse
// @Failure      401            {object}  response.ErrorResponse
// @Failure      403            {object}  response.ErrorResponse
// @Router       /api/v1/products [get]
func (h *ProductHandler) List(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseProductFilter(c)

	items, total, err := h.uc.List(c.Context(), filter, domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return response.SuccessWithMeta(c, fiber.StatusOK, "products fetched", items, response.NewMeta(params.Page, params.PerPage, total))
}

// GetLookup godoc
// @Summary      Lookup products
// @Description  Lightweight paginated list of active products and variants for POS/order selection
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        page           query     int     false  "Page number (default 1)"              default(1)
// @Param        per_page       query     int     false  "Items per page (default 20, max 100)" default(20)
// @Param        category_id    query     string  false  "Filter by category UUID"
// @Param        is_production  query     bool    false  "Filter by category is_production"
// @Param        search         query     string  false  "Search by name or SKU"
// @Success      200            {object}  response.PaginatedResponse
// @Failure      401            {object}  response.ErrorResponse
// @Router       /api/v1/products/lookup [get]
func (h *ProductHandler) GetLookup(c fiber.Ctx) error {
	params := response.ParsePagination(c)
	filter := parseProductFilter(c)

	items, total, err := h.uc.GetLookup(c.Context(), filter, domain.PageQuery{
		Page:    params.Page,
		PerPage: params.PerPage,
		Offset:  params.Offset(),
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return response.SuccessWithMeta(c, fiber.StatusOK, "products lookup fetched", items, response.NewMeta(params.Page, params.PerPage, total))
}

// CheckPrice godoc
// @Summary      Check variant price
// @Description  Resolve unit price for a variant, customer level, and quantity
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        variant_id         query     string  true  "Product variant UUID"
// @Param        customer_level_id  query     string  true  "Customer level UUID"
// @Param        qty                query     int     true  "Calculated quantity (>= 1)"
// @Success      200                {object}  response.SuccessResponse
// @Failure      400                {object}  response.ErrorResponse
// @Failure      401                {object}  response.ErrorResponse
// @Failure      404                {object}  response.ErrorResponse
// @Router       /api/v1/products/check-price [get]
func (h *ProductHandler) CheckPrice(c fiber.Ctx) error {
	variantID := strings.TrimSpace(c.Query("variant_id"))
	if _, err := uuid.Parse(variantID); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_QUERY", "invalid variant_id")
	}

	levelID := strings.TrimSpace(c.Query("customer_level_id"))
	if _, err := uuid.Parse(levelID); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_QUERY", "invalid customer_level_id")
	}

	qtyStr := strings.TrimSpace(c.Query("qty"))
	qty, err := strconv.Atoi(qtyStr)
	if err != nil || qty < 1 {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_QUERY", "qty must be an integer >= 1")
	}

	res, err := h.uc.CheckPrice(c.Context(), usecase.CheckPriceInput{
		VariantID:       variantID,
		CustomerLevelID: levelID,
		Qty:             qty,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "price resolved", res)
}

// GetByID godoc
// @Summary      Get product by ID
// @Description  Get detailed product with variants, attributes, and price tiers
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Product UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /api/v1/products/{id} [get]
func (h *ProductHandler) GetByID(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid product id")
	}

	item, err := h.uc.GetByID(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "product fetched", item)
}

// Create godoc
// @Summary      Create product
// @Description  Create a new product with variants, attribute values, and price tiers
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CreateProductRequest  true  "Create product payload"
// @Success      201   {object}  response.SuccessResponse
// @Failure      400   {object}  response.ErrorResponse
// @Failure      401   {object}  response.ErrorResponse
// @Failure      403   {object}  response.ErrorResponse
// @Failure      409   {object}  response.ErrorResponse
// @Failure      422   {object}  response.ErrorResponse
// @Router       /api/v1/products [post]
func (h *ProductHandler) Create(c fiber.Ctx) error {
	var req CreateProductRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "invalid request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.Create(c.Context(), usecase.CreateProductInput{
		ID:         req.ID,
		CategoryID: req.CategoryID,
		Name:       req.Name,
		SKU:        req.SKU,
		UOM:        req.UOM,
		BasePrice:  req.BasePrice,
		Sequence:   req.Sequence,
		Variants:   toVariantInputs(req.Variants),
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "product created", item)
}

// Update godoc
// @Summary      Update product
// @Description  Update product details and optionally replace variants and price tiers
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                true  "Product UUID"
// @Param        body  body      UpdateProductRequest  true  "Update product payload"
// @Success      200   {object}  response.SuccessResponse
// @Failure      400   {object}  response.ErrorResponse
// @Failure      401   {object}  response.ErrorResponse
// @Failure      403   {object}  response.ErrorResponse
// @Failure      404   {object}  response.ErrorResponse
// @Failure      409   {object}  response.ErrorResponse
// @Failure      422   {object}  response.ErrorResponse
// @Router       /api/v1/products/{id} [put]
func (h *ProductHandler) Update(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid product id")
	}

	var req UpdateProductRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "invalid request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	var variants []usecase.VariantInput
	if req.Variants != nil {
		variants = toVariantInputs(req.Variants)
	}

	item, err := h.uc.Update(c.Context(), id, usecase.UpdateProductInput{
		CategoryID: req.CategoryID,
		Name:       req.Name,
		SKU:        req.SKU,
		UOM:        req.UOM,
		BasePrice:  req.BasePrice,
		Sequence:   req.Sequence,
		Variants:   variants,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "product updated", item)
}

// Delete godoc
// @Summary      Delete product
// @Description  Soft-delete a product and all its variants and price tiers
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Product UUID"
// @Success      200  {object}  response.SuccessResponse
// @Failure      400  {object}  response.ErrorResponse
// @Failure      401  {object}  response.ErrorResponse
// @Failure      403  {object}  response.ErrorResponse
// @Failure      404  {object}  response.ErrorResponse
// @Router       /api/v1/products/{id} [delete]
func (h *ProductHandler) Delete(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid product id")
	}

	if err := h.uc.Delete(c.Context(), id); err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "product deleted", nil)
}

// SetSequence godoc
// @Summary      Set product sequence
// @Description  Move a product to a target sequence and auto-shift other products
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                     true  "Product UUID"
// @Param        body  body      SetProductSequenceRequest  true  "Target sequence"
// @Success      200   {object}  response.SuccessResponse
// @Failure      400   {object}  response.ErrorResponse
// @Failure      401   {object}  response.ErrorResponse
// @Failure      403   {object}  response.ErrorResponse
// @Failure      404   {object}  response.ErrorResponse
// @Failure      422   {object}  response.ErrorResponse
// @Router       /api/v1/products/{id}/sequence [patch]
func (h *ProductHandler) SetSequence(c fiber.Ctx) error {
	id := c.Params("id")
	if _, err := uuid.Parse(id); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid product id")
	}

	var req SetProductSequenceRequest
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

	return response.Success(c, fiber.StatusOK, "product sequence updated", item)
}

// Reorder godoc
// @Summary      Reorder products
// @Description  Bulk-update product display sequences
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      ReorderProductsRequest  true  "Ordered product sequence pairs"
// @Success      200   {object}  response.SuccessResponse
// @Failure      400   {object}  response.ErrorResponse
// @Failure      401   {object}  response.ErrorResponse
// @Failure      403   {object}  response.ErrorResponse
// @Failure      422   {object}  response.ErrorResponse
// @Router       /api/v1/products/reorder [put]
func (h *ProductHandler) Reorder(c fiber.Ctx) error {
	var req ReorderProductsRequest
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

	return response.Success(c, fiber.StatusOK, "products reordered", nil)
}

// CreateVariant godoc
// @Summary      Add product variant
// @Description  Add a new variant with attributes and price tiers to an existing product
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        product_id  path      string                 true  "Product UUID"
// @Param        body        body      ProductVariantRequest  true  "Create variant payload"
// @Success      201         {object}  response.SuccessResponse
// @Failure      400         {object}  response.ErrorResponse
// @Failure      401         {object}  response.ErrorResponse
// @Failure      403         {object}  response.ErrorResponse
// @Failure      404         {object}  response.ErrorResponse
// @Failure      422         {object}  response.ErrorResponse
// @Router       /api/v1/products/{product_id}/variants [post]
func (h *ProductHandler) CreateVariant(c fiber.Ctx) error {
	productID := c.Params("product_id")
	if _, err := uuid.Parse(productID); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid product id")
	}

	var req ProductVariantRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "invalid request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.CreateVariant(c.Context(), productID, toVariantInput(req))
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusCreated, "product variant created", item)
}

// UpdateVariant godoc
// @Summary      Update product variant
// @Description  Update a single product variant, its attributes, and price tiers
// @Tags         products
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        product_id  path      string                 true  "Product UUID"
// @Param        variant_id  path      string                 true  "Variant UUID"
// @Param        body        body      ProductVariantRequest  true  "Update variant payload"
// @Success      200         {object}  response.SuccessResponse
// @Failure      400         {object}  response.ErrorResponse
// @Failure      401         {object}  response.ErrorResponse
// @Failure      403         {object}  response.ErrorResponse
// @Failure      404         {object}  response.ErrorResponse
// @Failure      422         {object}  response.ErrorResponse
// @Router       /api/v1/products/{product_id}/variants/{variant_id} [put]
func (h *ProductHandler) UpdateVariant(c fiber.Ctx) error {
	productID := c.Params("product_id")
	if _, err := uuid.Parse(productID); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid product id")
	}
	variantID := c.Params("variant_id")
	if _, err := uuid.Parse(variantID); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid variant id")
	}

	var req ProductVariantRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "invalid request body")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	item, err := h.uc.UpdateVariant(c.Context(), productID, variantID, toVariantInput(req))
	if err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "product variant updated", item)
}

// DeleteVariant godoc
// @Summary      Delete product variant
// @Description  Soft-delete a single variant from a product (at least one variant must remain)
// @Tags         products
// @Produce      json
// @Security     BearerAuth
// @Param        product_id  path      string  true  "Product UUID"
// @Param        variant_id  path      string  true  "Variant UUID"
// @Success      200         {object}  response.SuccessResponse
// @Failure      400         {object}  response.ErrorResponse
// @Failure      401         {object}  response.ErrorResponse
// @Failure      403         {object}  response.ErrorResponse
// @Failure      404         {object}  response.ErrorResponse
// @Failure      422         {object}  response.ErrorResponse
// @Router       /api/v1/products/{product_id}/variants/{variant_id} [delete]
func (h *ProductHandler) DeleteVariant(c fiber.Ctx) error {
	productID := c.Params("product_id")
	if _, err := uuid.Parse(productID); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid product id")
	}
	variantID := c.Params("variant_id")
	if _, err := uuid.Parse(variantID); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_ID", "invalid variant id")
	}

	if err := h.uc.DeleteVariant(c.Context(), productID, variantID); err != nil {
		return h.handleError(c, err)
	}

	return response.Success(c, fiber.StatusOK, "product variant deleted", nil)
}

func parseProductFilter(c fiber.Ctx) domain.ProductFilter {
	var filter domain.ProductFilter
	if rawCat := strings.TrimSpace(c.Query("category_id")); rawCat != "" {
		filter.CategoryID = ptr.Ptr(rawCat)
	}
	if rawProd := strings.TrimSpace(c.Query("is_production")); rawProd != "" {
		if b, err := strconv.ParseBool(rawProd); err == nil {
			filter.IsProduction = ptr.Ptr(b)
		}
	}
	if rawSearch := strings.TrimSpace(c.Query("search")); rawSearch != "" {
		filter.Search = ptr.Ptr(rawSearch)
	}
	return filter
}

func toVariantInputs(reqs []ProductVariantRequest) []usecase.VariantInput {
	out := make([]usecase.VariantInput, len(reqs))
	for i, r := range reqs {
		out[i] = toVariantInput(r)
	}
	return out
}

func toVariantInput(r ProductVariantRequest) usecase.VariantInput {
	attrs := make([]usecase.AttributeValueInput, len(r.Attributes))
	for i, a := range r.Attributes {
		attrs[i] = usecase.AttributeValueInput{
			ID:                a.ID,
			AttributeID:       a.AttributeID,
			AttributeOptionID: a.AttributeOptionID,
			Value:             a.Value,
		}
	}
	tiers := make([]usecase.PriceTierInput, len(r.PriceTiers))
	for i, t := range r.PriceTiers {
		tiers[i] = usecase.PriceTierInput{
			ID:              t.ID,
			CustomerLevelID: t.CustomerLevelID,
			MinQty:          t.MinQty,
			MaxQty:          t.MaxQty,
			PricePerUnit:    t.PricePerUnit,
		}
	}
	return usecase.VariantInput{
		ID:             r.ID,
		VariantName:    r.VariantName,
		AdditionalCost: r.AdditionalCost,
		IsDefault:      r.IsDefault,
		Attributes:     attrs,
		PriceTiers:     tiers,
	}
}

func (h *ProductHandler) handleError(c fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, domain.ErrProductNotFound):
		return response.Fail(c, fiber.StatusNotFound, "PRODUCT_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrVariantNotFound):
		return response.Fail(c, fiber.StatusNotFound, "VARIANT_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrCategoryNotFound):
		return response.Fail(c, fiber.StatusNotFound, "CATEGORY_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrCustomerLevelNotFound):
		return response.Fail(c, fiber.StatusNotFound, "CUSTOMER_LEVEL_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrPriceTierNotFound):
		return response.Fail(c, fiber.StatusNotFound, "PRICE_TIER_NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrProductSKUAlreadyExists):
		return response.Fail(c, fiber.StatusConflict, "PRODUCT_SKU_EXISTS", err.Error())
	case errors.Is(err, domain.ErrInvalidUOM),
		errors.Is(err, domain.ErrAtLeastOneVariantRequired),
		errors.Is(err, domain.ErrMultipleDefaultVariants),
		errors.Is(err, domain.ErrInvalidAttribute),
		errors.Is(err, domain.ErrInvalidAttributeOption),
		errors.Is(err, domain.ErrAttributeValueRequired),
		errors.Is(err, domain.ErrInvalidPriceTierRange),
		errors.Is(err, domain.ErrPriceTierOverlap),
		errors.Is(err, domain.ErrInvalidSequence),
		errors.Is(err, domain.ErrInvalidPriceAmount):
		return response.Fail(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", err.Error())
	default:
		h.log.ErrorContext(c.Context(), "unexpected product handler error", slog.Any("error", err))
		return response.Fail(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}
