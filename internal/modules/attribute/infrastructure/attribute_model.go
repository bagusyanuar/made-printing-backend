package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
)

// AttributeModel is the GORM persistence model for the attributes table.
type AttributeModel struct {
	ID        string         `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Name      string         `gorm:"column:name;type:varchar(255);not null"`
	Code      string         `gorm:"column:code;type:varchar(100);not null"`
	ValueType string         `gorm:"column:value_type;type:varchar(50);not null"`
	CreatedAt time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name.
func (AttributeModel) TableName() string {
	return "attributes"
}

// ToDomain maps an AttributeModel (and its options) to a pure domain.Attribute entity.
func (m *AttributeModel) ToDomain(options []domain.AttributeOption) *domain.Attribute {
	if m == nil {
		return nil
	}
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	if options == nil {
		options = []domain.AttributeOption{}
	}
	return &domain.Attribute{
		ID:        m.ID,
		Name:      m.Name,
		Code:      m.Code,
		ValueType: m.ValueType,
		Options:   options,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
		DeletedAt: deletedAt,
	}
}

// FromDomain maps a pure domain.Attribute entity to AttributeModel.
func FromDomain(a *domain.Attribute) *AttributeModel {
	if a == nil {
		return nil
	}
	return &AttributeModel{
		ID:        a.ID,
		Name:      a.Name,
		Code:      a.Code,
		ValueType: a.ValueType,
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}

// AttributeOptionModel is the GORM persistence model for the attribute_options table.
type AttributeOptionModel struct {
	ID          string         `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	AttributeID string         `gorm:"column:attribute_id;type:uuid;not null"`
	Value       string         `gorm:"column:value;type:varchar(255);not null"`
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name.
func (AttributeOptionModel) TableName() string {
	return "attribute_options"
}

// ToDomain maps an AttributeOptionModel to domain.AttributeOption.
func (m *AttributeOptionModel) ToDomain() domain.AttributeOption {
	return domain.AttributeOption{
		ID:          m.ID,
		AttributeID: m.AttributeID,
		Value:       m.Value,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
