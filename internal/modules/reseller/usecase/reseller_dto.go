package usecase

import (
	"time"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/domain"
)

// CreateResellerInput carries validated fields to create a reseller.
type CreateResellerInput struct {
	ID              string
	CustomerLevelID *string
	Name            string
	Email           *string
	Phone           *string
	Address         *string
	CreditLimit     *int64
}

// UpdateResellerInput carries fields to update an existing reseller.
type UpdateResellerInput struct {
	CustomerLevelID *string
	Name            *string
	Email           *string
	Phone           *string
	Address         *string
	CreditLimit     *int64
}

// ResellerResponse represents the administrative API view of a reseller.
type ResellerResponse struct {
	ID                  string    `json:"id"`
	CustomerLevelID     *string   `json:"customer_level_id"`
	Name                string    `json:"name"`
	Email               *string   `json:"email"`
	Phone               *string   `json:"phone"`
	Address             *string   `json:"address"`
	CreditLimit         int64     `json:"credit_limit"`
	CreditLimitCurrency string    `json:"credit_limit_currency"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// ToResellerResponse maps a domain.Reseller to ResellerResponse.
func ToResellerResponse(r *domain.Reseller) *ResellerResponse {
	if r == nil {
		return nil
	}
	currency := r.CreditLimit.Currency()
	if currency == "" {
		currency = "IDR"
	}
	return &ResellerResponse{
		ID:                  r.ID,
		CustomerLevelID:     r.CustomerLevelID,
		Name:                r.Name,
		Email:               r.Email,
		Phone:               r.Phone,
		Address:             r.Address,
		CreditLimit:         r.CreditLimit.Amount(),
		CreditLimitCurrency: currency,
		CreatedAt:           r.CreatedAt,
		UpdatedAt:           r.UpdatedAt,
	}
}

// ToResellerResponses maps a slice of domain.Reseller entities to ResellerResponse DTOs.
func ToResellerResponses(items []*domain.Reseller) []*ResellerResponse {
	out := make([]*ResellerResponse, len(items))
	for i, item := range items {
		out[i] = ToResellerResponse(item)
	}
	return out
}
