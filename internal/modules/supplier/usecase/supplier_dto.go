package usecase

import (
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/domain"
)

// CreateSupplierInput carries validated fields to create a supplier.
type CreateSupplierInput struct {
	ID          string
	Name        string
	ContactName *string
	Phone       *string
	Email       *string
	Address     *string
	Sequence    *int
}

// UpdateSupplierInput carries fields to update an existing supplier.
type UpdateSupplierInput struct {
	Name        *string
	ContactName *string
	Phone       *string
	Email       *string
	Address     *string
	Sequence    *int
}

// SupplierResponse represents the administrative API view of a supplier.
type SupplierResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	ContactName *string   `json:"contact_name"`
	Phone       *string   `json:"phone"`
	Email       *string   `json:"email"`
	Address     *string   `json:"address"`
	Sequence    int       `json:"sequence"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ToSupplierResponse maps a domain.Supplier to SupplierResponse.
func ToSupplierResponse(s *domain.Supplier) *SupplierResponse {
	if s == nil {
		return nil
	}
	return &SupplierResponse{
		ID:          s.ID,
		Name:        s.Name,
		ContactName: s.ContactName,
		Phone:       s.Phone,
		Email:       s.Email,
		Address:     s.Address,
		Sequence:    s.Sequence,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
	}
}

// ToSupplierResponses maps a slice of domain.Supplier entities to SupplierResponse DTOs.
func ToSupplierResponses(items []*domain.Supplier) []*SupplierResponse {
	out := make([]*SupplierResponse, len(items))
	for i, item := range items {
		out[i] = ToSupplierResponse(item)
	}
	return out
}
