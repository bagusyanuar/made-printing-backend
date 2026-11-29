package infrastructure

import (
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/expensecategory/domain"
)

// ExpenseCategoryModel is the GORM persistence model for expense_categories.
type ExpenseCategoryModel struct {
	ID                string         `gorm:"column:id;type:uuid;primaryKey"`
	Name              string         `gorm:"column:name;type:varchar(255);not null"`
	Group             string         `gorm:"column:group;type:varchar(50);not null"`
	ProductCategoryID *string        `gorm:"column:product_category_id;type:uuid"`
	Sequence          int            `gorm:"column:sequence;type:int;not null;default:0"`
	CreatedAt         time.Time      `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt         time.Time      `gorm:"column:updated_at;autoUpdateTime"`
	DeletedAt         gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (ExpenseCategoryModel) TableName() string {
	return "expense_categories"
}

// ToDomain maps ExpenseCategoryModel into a pure domain.ExpenseCategory.
func (m *ExpenseCategoryModel) ToDomain() *domain.ExpenseCategory {
	var deletedAt *time.Time
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		deletedAt = &t
	}
	return &domain.ExpenseCategory{
		ID:                m.ID,
		Name:              m.Name,
		Group:             m.Group,
		ProductCategoryID: m.ProductCategoryID,
		Sequence:          m.Sequence,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
		DeletedAt:         deletedAt,
	}
}

// FromDomain maps a domain.ExpenseCategory into an ExpenseCategoryModel.
func FromDomain(ec *domain.ExpenseCategory) *ExpenseCategoryModel {
	return &ExpenseCategoryModel{
		ID:                ec.ID,
		Name:              ec.Name,
		Group:             ec.Group,
		ProductCategoryID: ec.ProductCategoryID,
		Sequence:          ec.Sequence,
	}
}
