# Data Modeling & Entity Guidelines

Conventions for designing Domain Entities and GORM Persistence Models conforming to Clean Architecture and PowerSync compatibility.

## 1. Domain Entities (`internal/modules/[module]/domain/`)

*   **Zero Third-Party DB Dependencies**: The `domain/` layer must NEVER import `gorm.io/gorm` or use `gorm:"..."` struct tags.
*   **Primary Keys**: Use **UUID v4** (string representation). Constructors should accept an optional client-provided ID (essential for offline POS records synced via PowerSync) and fallback to `uuid.NewString()` when empty.
*   **Financial Fields**: Always use `money.Money` (`pkg/money`) for monetary values (prices, totals, payments, cash balances, expenses) — never `float32` or `float64`. For printing dimensions/quantities with decimals (e.g. `length_m`, `width_m`), use `shopspring/decimal` or explicit precision types before converting to `money.Money`.
*   **Timestamps & Soft Delete**: Standard audit fields use native standard library types:
    ```go
    type Product struct {
        ID        string      `json:"id"`
        Name      string      `json:"name"`
        Price     money.Money `json:"price"`
        CreatedAt time.Time   `json:"created_at"`
        UpdatedAt time.Time   `json:"updated_at"`
        DeletedAt *time.Time  `json:"-"`
    }
    ```
*   **Constructors**: Use constructor functions initializing UUIDs and timestamps:
    ```go
    func NewProduct(id, name string, price money.Money) *Product {
        if id == "" {
            id = uuid.NewString()
        }
        now := time.Now()
        return &Product{
            ID:        id,
            Name:      name,
            Price:     price,
            CreatedAt: now,
            UpdatedAt: now,
        }
    }
    ```

## 2. GORM Persistence Models (`internal/modules/[module]/infrastructure/`)

*   Define database models in `infrastructure/<entity>_model.go` named `<Entity>Model`.
*   **GORM Tags**: Use explicit lowercase `column:name` tags and SQL types:
    ```go
    type ProductModel struct {
        ID        string         `gorm:"column:id;type:uuid;primaryKey"`
        Name      string         `gorm:"column:name;type:varchar(255);not null"`
        Price     int64          `gorm:"column:price;type:bigint;not null;default:0"`
        Currency  string         `gorm:"column:currency;type:varchar(3);not null;default:'IDR'"`
        CreatedAt time.Time      `gorm:"column:created_at;not null"`
        UpdatedAt time.Time      `gorm:"column:updated_at;not null"`
        DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
    }

    func (ProductModel) TableName() string {
        return "products"
    }
    ```
*   **Mappers**: Every model provides bidirectional mapping:
    - `(m *ProductModel) ToDomain() *domain.Product`
    - `From<Entity>Domain(p *domain.Product) *ProductModel`
*   **Database Migrations**: Schema changes must be versioned in `migrations/` via `golang-migrate` (see `.agents/skills/db-migration/SKILL.md`). **Do NOT use GORM `AutoMigrate`.**
