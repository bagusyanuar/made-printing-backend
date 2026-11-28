package response

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

const (
	DefaultPage    = 1
	DefaultPerPage = 20
	MaxPerPage     = 100
)

var validSortColumnRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// PaginationMeta carries pagination numbers and totals.
type PaginationMeta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	TotalData  int64 `json:"total_data"`
	TotalPages int   `json:"total_pages"`
}

// Meta carries extensible metadata alongside list data (pagination, aggregations, summaries).
type Meta struct {
	Pagination *PaginationMeta `json:"pagination,omitempty"`
	Summary    any             `json:"summary,omitempty"`
}

// NewMeta computes total pages from total rows and limit, returning a nested Meta instance.
func NewMeta(page, perPage int, totalData int64) *Meta {
	totalPages := 0
	if perPage > 0 {
		totalPages = int(math.Ceil(float64(totalData) / float64(perPage)))
	}
	return &Meta{
		Pagination: &PaginationMeta{
			Page:       page,
			PerPage:    perPage,
			TotalData:  totalData,
			TotalPages: totalPages,
		},
	}
}

// WithSummary attaches arbitrary summary/aggregation metrics to the Meta object.
func (m *Meta) WithSummary(summary any) *Meta {
	m.Summary = summary
	return m
}

// PaginationParams holds clamped pagination and sorting options.
type PaginationParams struct {
	Page      int    `json:"page" query:"page"`
	PerPage   int    `json:"per_page" query:"per_page"`
	SortBy    string `json:"sort_by" query:"sort_by"`
	SortOrder string `json:"sort_order" query:"sort_order"`
}

// Offset returns the SQL OFFSET value.
func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.PerPage
}

// Paginate returns a GORM scope function that applies OFFSET and LIMIT.
func (p PaginationParams) Paginate() func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(p.Offset()).Limit(p.PerPage)
	}
}

// Scope is an alias for Paginate, allowing db.Scopes(params.Scope()).
func (p PaginationParams) Scope() func(db *gorm.DB) *gorm.DB {
	return p.Paginate()
}

// normalizeSortOrder clamps SortOrder to "asc" or "desc" (default "asc").
func (p PaginationParams) normalizeSortOrder() string {
	order := strings.ToLower(p.SortOrder)
	if order != "asc" && order != "desc" {
		return "asc"
	}
	return order
}

// ResolveSortWithWhitelist resolves the ORDER BY clause using an explicit column whitelist.
func (p PaginationParams) ResolveSortWithWhitelist(allowed map[string]string, defaultSort string) string {
	col, ok := allowed[p.SortBy]
	if !ok || col == "" {
		return defaultSort
	}
	return fmt.Sprintf("%s %s", col, p.normalizeSortOrder())
}

// ResolveSort resolves the ORDER BY clause, accepting only safe SQL identifiers for SortBy.
// Invalid or empty values fall back to defaultSort to prevent SQL injection.
func (p PaginationParams) ResolveSort(defaultSort string) string {
	if p.SortBy == "" || !validSortColumnRe.MatchString(p.SortBy) {
		return defaultSort
	}
	return fmt.Sprintf("%s %s", p.SortBy, p.normalizeSortOrder())
}

// SortWithWhitelist returns a GORM scope for ordering using an explicit column whitelist.
// If SortBy is not in allowed, defaultSort is applied.
func (p PaginationParams) SortWithWhitelist(allowed map[string]string, defaultSort string) func(db *gorm.DB) *gorm.DB {
	clause := p.ResolveSortWithWhitelist(allowed, defaultSort)
	return func(db *gorm.DB) *gorm.DB {
		if clause == "" {
			return db
		}
		return db.Order(clause)
	}
}

// Sort returns a GORM scope for ordering. Only safe SQL identifiers are accepted for SortBy;
// invalid or empty values fall back to defaultSort to prevent SQL injection.
func (p PaginationParams) Sort(defaultSort string) func(db *gorm.DB) *gorm.DB {
	clause := p.ResolveSort(defaultSort)
	return func(db *gorm.DB) *gorm.DB {
		if clause == "" {
			return db
		}
		return db.Order(clause)
	}
}

// Paginate returns a GORM scope function for the provided PaginationParams.
func Paginate(p PaginationParams) func(db *gorm.DB) *gorm.DB {
	return p.Paginate()
}

// PaginateScope returns a GORM scope given raw page and perPage integers.
func PaginateScope(page, perPage int) func(db *gorm.DB) *gorm.DB {
	if page < 1 {
		page = DefaultPage
	}
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}
	offset := (page - 1) * perPage
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(offset).Limit(perPage)
	}
}

// ParsePagination reads page, per_page (or limit), sort_by, and sort_order with safe defaults and limits.
func ParsePagination(c fiber.Ctx) PaginationParams {
	page := fiber.Query(c, "page", DefaultPage)

	perPage := fiber.Query(c, "per_page", 0)
	if perPage == 0 {
		perPage = fiber.Query(c, "limit", DefaultPerPage)
	}

	if page < 1 {
		page = DefaultPage
	}
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}

	sortBy := fiber.Query(c, "sort_by", "")
	if sortBy == "" {
		sortBy = fiber.Query(c, "sort", "")
	}

	sortOrder := fiber.Query(c, "sort_order", "")
	if sortOrder == "" {
		sortOrder = fiber.Query(c, "order", "")
	}

	return PaginationParams{
		Page:      page,
		PerPage:   perPage,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}
}
