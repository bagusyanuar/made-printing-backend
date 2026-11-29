package usecase

import (
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/domain"
)

// CreateCategoryInput carries validated fields to create a new category.
type CreateCategoryInput struct {
	ID            string
	Name          string
	Sequence      *int
	SPKCategoryID *string
	IsProduction  *bool
}

// UpdateCategoryInput carries fields to update an existing category.
type UpdateCategoryInput struct {
	Name          *string
	Sequence      *int
	SPKCategoryID *string
	IsProduction  *bool
}

// CategoryResponse represents the API view of a category.
type CategoryResponse struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Sequence      int       `json:"sequence"`
	SPKCategoryID *string   `json:"spk_category_id"`
	IsProduction  bool      `json:"is_production"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ToCategoryResponse maps a domain.Category to CategoryResponse.
func ToCategoryResponse(c *domain.Category) *CategoryResponse {
	if c == nil {
		return nil
	}
	return &CategoryResponse{
		ID:            c.ID,
		Name:          c.Name,
		Sequence:      c.Sequence,
		SPKCategoryID: c.SPKCategoryID,
		IsProduction:  c.IsProduction,
		CreatedAt:     c.CreatedAt,
		UpdatedAt:     c.UpdatedAt,
	}
}

// ToCategoryResponses maps a slice of domain.Category entities to CategoryResponse DTOs.
func ToCategoryResponses(items []*domain.Category) []*CategoryResponse {
	out := make([]*CategoryResponse, len(items))
	for i, item := range items {
		out[i] = ToCategoryResponse(item)
	}
	return out
}
