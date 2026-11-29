package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/category/domain"
)

// CategoryModel is the GORM persistence model for the categories table.
type CategoryModel struct {
	ID            string         `gorm:"column:id;type:uuid;primaryKey;default:gen_random_uuid()"`
	Name          string         `gorm:"column:name;type:varchar(255);not null"`
	Sequence      int            `gorm:"column:sequence;not null;default:0"`
	SPKCategoryID *string        `gorm:"column:spk_category_id;type:uuid"`
	IsProduction  bool           `gorm:"column:is_production;not null;default:true"`
	CreatedAt     time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

// TableName returns the PostgreSQL table name.
func (CategoryModel) TableName() string {
	return "categories"
}

// ToDomain maps a CategoryModel to a pure domain.Category entity.
func (m *CategoryModel) ToDomain() *domain.Category {
	if m == nil {
		return nil
	}
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	return &domain.Category{
		ID:            m.ID,
		Name:          m.Name,
		Sequence:      m.Sequence,
		SPKCategoryID: m.SPKCategoryID,
		IsProduction:  m.IsProduction,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
		DeletedAt:     deletedAt,
	}
}

// FromDomain maps a pure domain.Category entity to CategoryModel.
func FromDomain(c *domain.Category) *CategoryModel {
	if c == nil {
		return nil
	}
	return &CategoryModel{
		ID:            c.ID,
		Name:          c.Name,
		Sequence:      c.Sequence,
		SPKCategoryID: c.SPKCategoryID,
		IsProduction:  c.IsProduction,
		CreatedAt:     c.CreatedAt,
		UpdatedAt:     c.UpdatedAt,
	}
}
