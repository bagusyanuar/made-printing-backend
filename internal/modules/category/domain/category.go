package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Category represents a pure digital printing product/SPK category entity.
type Category struct {
	ID            string
	Name          string
	Sequence      int
	SPKCategoryID *string
	IsProduction  bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

// NewCategory constructs a Category entity, generating a UUID if id is empty.
func NewCategory(id, name string, sequence int, spkCategoryID *string, isProduction bool) *Category {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	return &Category{
		ID:            strings.TrimSpace(id),
		Name:          strings.TrimSpace(name),
		Sequence:      sequence,
		SPKCategoryID: spkCategoryID,
		IsProduction:  isProduction,
	}
}

// CategoryLookup represents a minimal category reference for UI dropdowns/comboboxes.
type CategoryLookup struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Sequence      int     `json:"sequence"`
	IsProduction  bool    `json:"is_production"`
	SPKCategoryID *string `json:"spk_category_id"`
}

// CategoryFilter carries optional list/lookup filters.
type CategoryFilter struct {
	IsProduction *bool
	Search       *string
}

// PageQuery carries database-agnostic pagination parameters.
type PageQuery struct {
	Page    int
	PerPage int
	Offset  int
}

// ReorderItem maps a category ID to its new display sequence.
type ReorderItem struct {
	ID       string
	Sequence int
}
