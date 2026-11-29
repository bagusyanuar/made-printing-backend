package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/supplier/domain"
)

// SupplierModel is the GORM persistence model for the suppliers table.
type SupplierModel struct {
	ID          string         `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string         `gorm:"column:name;type:varchar(255);not null"`
	ContactName *string        `gorm:"column:contact_name;type:varchar(255)"`
	Phone       *string        `gorm:"column:phone;type:varchar(50)"`
	Email       *string        `gorm:"column:email;type:varchar(100)"`
	Address     *string        `gorm:"column:address;type:text"`
	Sequence    int            `gorm:"column:sequence;not null;default:0"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name.
func (SupplierModel) TableName() string {
	return "suppliers"
}

// ToDomain maps a SupplierModel to a pure domain.Supplier entity.
func (m *SupplierModel) ToDomain() *domain.Supplier {
	if m == nil {
		return nil
	}
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	return &domain.Supplier{
		ID:          m.ID,
		Name:        m.Name,
		ContactName: m.ContactName,
		Phone:       m.Phone,
		Email:       m.Email,
		Address:     m.Address,
		Sequence:    m.Sequence,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   deletedAt,
	}
}

// FromDomain maps a pure domain.Supplier entity to SupplierModel.
func FromDomain(s *domain.Supplier) *SupplierModel {
	if s == nil {
		return nil
	}
	return &SupplierModel{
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
