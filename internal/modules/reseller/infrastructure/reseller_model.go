package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/money"
)

// CustomerLevelModel is the GORM persistence model for the customer_levels table.
type CustomerLevelModel struct {
	ID                 string         `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Name               string         `gorm:"column:name;type:varchar(100);not null"`
	DiscountPercentage float64        `gorm:"column:discount_percentage;type:decimal(5,2);not null;default:0"`
	CreatedAt          time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt          time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name.
func (CustomerLevelModel) TableName() string {
	return "customer_levels"
}

// ResellerModel is the GORM persistence model for the resellers table.
type ResellerModel struct {
	ID                  string         `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	CustomerLevelID     *string        `gorm:"column:customer_level_id;type:uuid"`
	Name                string         `gorm:"column:name;type:varchar(255);not null"`
	Email               *string        `gorm:"column:email;type:varchar(255)"`
	Phone               *string        `gorm:"column:phone;type:varchar(20)"`
	Address             *string        `gorm:"column:address;type:text"`
	CreditLimit         int64          `gorm:"column:credit_limit;type:bigint;not null;default:0"`
	CreditLimitCurrency string         `gorm:"column:credit_limit_currency;type:varchar(3);not null;default:'IDR'"`
	CreatedAt           time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt           time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt           gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name.
func (ResellerModel) TableName() string {
	return "resellers"
}

// ToDomain maps a ResellerModel to a pure domain.Reseller entity.
func (m *ResellerModel) ToDomain() *domain.Reseller {
	if m == nil {
		return nil
	}
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	creditLimit, err := money.New(m.CreditLimit, m.CreditLimitCurrency)
	if err != nil {
		creditLimit = money.Zero(m.CreditLimitCurrency)
	}
	return &domain.Reseller{
		ID:              m.ID,
		CustomerLevelID: m.CustomerLevelID,
		Name:            m.Name,
		Email:           m.Email,
		Phone:           m.Phone,
		Address:         m.Address,
		CreditLimit:     creditLimit,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
		DeletedAt:       deletedAt,
	}
}

// FromDomain maps a pure domain.Reseller entity to ResellerModel.
func FromDomain(r *domain.Reseller) *ResellerModel {
	if r == nil {
		return nil
	}
	currency := r.CreditLimit.Currency()
	if currency == "" {
		currency = "IDR"
	}
	return &ResellerModel{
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
