package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/pkg/money"
)

const (
	// DefaultEndUserLevelID is the legacy UUID for the End User customer level.
	DefaultEndUserLevelID = "b3c8f3a3-b26a-4638-b7f2-841a54774844"
	// DefaultResellerLevelID is the legacy UUID for the Reseller customer level.
	DefaultResellerLevelID = "d2c67ef8-82e4-4d8b-968b-5a1e2f5b6154"
)

// CustomerLevel represents a pricing tier segment (e.g., End User, Reseller).
type CustomerLevel struct {
	ID   string
	Name string
}

// CustomerLevelLookup represents a lightweight customer level item for UI dropdowns.
type CustomerLevelLookup struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Reseller represents a pure B2B / printing agency partner entity.
type Reseller struct {
	ID              string
	CustomerLevelID *string
	Name            string
	Email           *string
	Phone           *string
	Address         *string
	CreditLimit     money.Money
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}

// NewReseller constructs a normalized Reseller entity, generating a UUID if id is empty.
func NewReseller(
	id string,
	customerLevelID *string,
	name string,
	email, phone, address *string,
	creditLimit money.Money,
) *Reseller {
	if strings.TrimSpace(id) == "" {
		id = uuid.NewString()
	}
	return &Reseller{
		ID:              strings.TrimSpace(id),
		CustomerLevelID: customerLevelID,
		Name:            strings.TrimSpace(name),
		Email:           email,
		Phone:           phone,
		Address:         address,
		CreditLimit:     creditLimit,
	}
}

// ResellerLookup represents a minimal reseller reference for UI comboboxes (PII-free).
type ResellerLookup struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	CustomerLevelID *string `json:"customer_level_id"`
}

// ResellerFilter carries optional list/lookup filters.
type ResellerFilter struct {
	CustomerLevelID *string
	Search          *string
}

// PageQuery carries database-agnostic pagination parameters.
type PageQuery struct {
	Page    int
	PerPage int
	Offset  int
}
