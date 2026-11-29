package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Supplier represents a pure material/vendor supplier entity.
type Supplier struct {
	ID          string
	Name        string
	ContactName *string
	Phone       *string
	Email       *string
	Address     *string
	Sequence    int
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

// NewSupplier constructs a normalized Supplier entity, generating a UUID if id is empty.
func NewSupplier(id, name string, contactName, phone, email, address *string, sequence int) *Supplier {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	return &Supplier{
		ID:          strings.TrimSpace(id),
		Name:        strings.TrimSpace(name),
		ContactName: contactName,
		Phone:       phone,
		Email:       email,
		Address:     address,
		Sequence:    sequence,
	}
}

// SupplierLookup represents a minimal PII-free supplier reference for UI dropdowns.
type SupplierLookup struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Sequence int    `json:"sequence"`
}

// SupplierFilter carries optional list/lookup filters.
type SupplierFilter struct {
	Search *string
}

// PageQuery carries database-agnostic pagination parameters.
type PageQuery struct {
	Page    int
	PerPage int
	Offset  int
}

// ReorderItem maps a supplier ID to its new display sequence.
type ReorderItem struct {
	ID       string
	Sequence int
}
