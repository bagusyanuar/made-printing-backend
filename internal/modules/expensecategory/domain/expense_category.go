package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	GroupProduction  = "PRODUCTION"
	GroupOperational = "OPERATIONAL"
)

// ValidGroups lists all supported expense category groups.
var ValidGroups = []string{GroupProduction, GroupOperational}

// IsValidGroup reports whether g is a supported expense category group.
func IsValidGroup(g string) bool {
	return slices.Contains(ValidGroups, strings.ToUpper(strings.TrimSpace(g)))
}

// ExpenseCategory represents a pure expense category entity.
type ExpenseCategory struct {
	ID                string
	Name              string
	Group             string
	ProductCategoryID *string
	Sequence          int
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

// NewExpenseCategory constructs a normalized ExpenseCategory entity, generating a UUID if id is empty.
func NewExpenseCategory(id, name, group string, productCategoryID *string, sequence int) *ExpenseCategory {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	var cleanProdCatID *string
	if productCategoryID != nil && strings.TrimSpace(*productCategoryID) != "" {
		v := strings.TrimSpace(*productCategoryID)
		cleanProdCatID = &v
	}
	return &ExpenseCategory{
		ID:                strings.TrimSpace(id),
		Name:              strings.TrimSpace(name),
		Group:             strings.ToUpper(strings.TrimSpace(group)),
		ProductCategoryID: cleanProdCatID,
		Sequence:          sequence,
	}
}

// ExpenseCategoryLookup represents a lightweight expense category reference for UI dropdowns.
type ExpenseCategoryLookup struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Group             string  `json:"group"`
	ProductCategoryID *string `json:"product_category_id"`
	Sequence          int     `json:"sequence"`
}

// ExpenseCategoryFilter carries optional list/lookup filters.
type ExpenseCategoryFilter struct {
	Group  *string
	Search *string
}

// PageQuery carries database-agnostic pagination parameters.
type PageQuery struct {
	Page    int
	PerPage int
	Offset  int
}

// ReorderItem carries an expense category ID and its target sequence.
type ReorderItem struct {
	ID       string
	Sequence int
}

// ProductCategorySummary carries minimal product category metadata resolved across module boundaries.
type ProductCategorySummary struct {
	ID   string
	Name string
}
