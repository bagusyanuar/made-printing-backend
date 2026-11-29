package usecase

import (
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/domain"
)

// CreateExpenseCategoryInput carries validated fields to create an expense category.
type CreateExpenseCategoryInput struct {
	ID                string
	Name              string
	Group             string
	ProductCategoryID *string
	Sequence          *int
}

// UpdateExpenseCategoryInput carries fields to update an existing expense category.
type UpdateExpenseCategoryInput struct {
	Name              *string
	Group             *string
	ProductCategoryID *string
	ClearProdCategory bool
	Sequence          *int
}

// ExpenseCategoryResponse represents the administrative API view of an expense category.
type ExpenseCategoryResponse struct {
	ID                  string    `json:"id"`
	Name                string    `json:"name"`
	Group               string    `json:"group"`
	ProductCategoryID   *string   `json:"product_category_id"`
	ProductCategoryName *string   `json:"product_category_name,omitempty"`
	Sequence            int       `json:"sequence"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// ToExpenseCategoryResponse maps a domain.ExpenseCategory and optional product category summary into ExpenseCategoryResponse.
func ToExpenseCategoryResponse(ec *domain.ExpenseCategory, summaries map[string]domain.ProductCategorySummary) *ExpenseCategoryResponse {
	if ec == nil {
		return nil
	}
	var prodCatName *string
	if ec.ProductCategoryID != nil {
		if summary, ok := summaries[*ec.ProductCategoryID]; ok {
			name := summary.Name
			prodCatName = &name
		}
	}
	return &ExpenseCategoryResponse{
		ID:                  ec.ID,
		Name:                ec.Name,
		Group:               ec.Group,
		ProductCategoryID:   ec.ProductCategoryID,
		ProductCategoryName: prodCatName,
		Sequence:            ec.Sequence,
		CreatedAt:           ec.CreatedAt,
		UpdatedAt:           ec.UpdatedAt,
	}
}
