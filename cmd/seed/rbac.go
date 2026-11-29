package main

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	rbacinfra "github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/infrastructure"
	userinfra "github.com/bagusyanuar/made-printing-backend/internal/modules/user/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type seedPermissionSpec struct {
	Module      string
	Code        string
	Name        string
	Description string
}

type seedRoleSpec struct {
	Code        string
	Name        string
	Description string
	IsSystem    bool
	AllPerms    bool
	Permissions []string
}

// permissionCatalog is the canonical list of backend-enforced permissions.
// Whenever a new module or sensitive sub-feature is added, register its permission here and run `make seed`.
var permissionCatalog = []seedPermissionSpec{
	// Users module
	{Module: "users", Code: "users:read", Name: "View Users", Description: "View user list and user account details"},
	{Module: "users", Code: "users:create", Name: "Create Users", Description: "Create new user accounts"},
	{Module: "users", Code: "users:update", Name: "Update Users", Description: "Edit user profile, status, and reset user passwords"},
	{Module: "users", Code: "users:delete", Name: "Delete Users", Description: "Soft-delete user accounts"},

	// RBAC module
	{Module: "rbac", Code: "rbac:read", Name: "View Roles & Permissions", Description: "View roles, permission catalog, and user role assignments"},
	{Module: "rbac", Code: "rbac:manage", Name: "Manage Roles & Permissions", Description: "Create/edit/delete custom roles, sync role permission checklists, and assign roles to users"},

	// Categories module
	{Module: "categories", Code: "categories:read", Name: "View Categories", Description: "View product categories and SPK category grouping"},
	{Module: "categories", Code: "categories:create", Name: "Create Categories", Description: "Create new product categories"},
	{Module: "categories", Code: "categories:update", Name: "Update Categories", Description: "Edit categories, reorder sequence, and set SPK parent category"},
	{Module: "categories", Code: "categories:delete", Name: "Delete Categories", Description: "Soft-delete product categories"},

	// Resellers module
	{Module: "resellers", Code: "resellers:read", Name: "View Resellers", Description: "View reseller list, contact details, and credit limits"},
	{Module: "resellers", Code: "resellers:create", Name: "Create Resellers", Description: "Create new reseller / agency accounts"},
	{Module: "resellers", Code: "resellers:update", Name: "Update Resellers", Description: "Edit reseller profiles, customer levels, and credit limits"},
	{Module: "resellers", Code: "resellers:delete", Name: "Delete Resellers", Description: "Soft-delete reseller accounts"},

	// Suppliers module
	{Module: "suppliers", Code: "suppliers:read", Name: "View Suppliers", Description: "View supplier list and contact details"},
	{Module: "suppliers", Code: "suppliers:create", Name: "Create Suppliers", Description: "Create new supplier accounts"},
	{Module: "suppliers", Code: "suppliers:update", Name: "Update Suppliers", Description: "Edit suppliers and reorder display sequence"},
	{Module: "suppliers", Code: "suppliers:delete", Name: "Delete Suppliers", Description: "Soft-delete supplier accounts"},

	// Attributes module
	{Module: "attributes", Code: "attributes:read", Name: "View Attributes", Description: "View product variant attributes and their options"},
	{Module: "attributes", Code: "attributes:create", Name: "Create Attributes", Description: "Create product variant attributes and options"},
	{Module: "attributes", Code: "attributes:update", Name: "Update Attributes", Description: "Edit attributes and replace options"},
	{Module: "attributes", Code: "attributes:delete", Name: "Delete Attributes", Description: "Soft-delete product variant attributes"},

	// Products module
	{Module: "products", Code: "products:read", Name: "View Products", Description: "View products, variants, attributes, and price tiers"},
	{Module: "products", Code: "products:create", Name: "Create Products", Description: "Create products with variants and price tiers"},
	{Module: "products", Code: "products:update", Name: "Update Products", Description: "Edit products, variants, price tiers, and reorder sequence"},
	{Module: "products", Code: "products:delete", Name: "Delete Products", Description: "Soft-delete products and variants"},

	// Expense Categories module
	{Module: "expense_categories", Code: "expense_categories:read", Name: "View Expense Categories", Description: "View expense categories for production and operational costs"},
	{Module: "expense_categories", Code: "expense_categories:create", Name: "Create Expense Categories", Description: "Create new expense categories"},
	{Module: "expense_categories", Code: "expense_categories:update", Name: "Update Expense Categories", Description: "Edit expense categories and reorder display sequence"},
	{Module: "expense_categories", Code: "expense_categories:delete", Name: "Delete Expense Categories", Description: "Soft-delete expense categories"},
}

var defaultRoles = []seedRoleSpec{
	{
		Code:        "OWNER",
		Name:        "Owner",
		Description: "Full access across all ERP, POS, finance, reports, and RBAC management",
		IsSystem:    true,
		AllPerms:    true,
	},
	{
		Code:        "ADMIN",
		Name:        "Administrator",
		Description: "Master data and user management administrator",
		IsSystem:    true,
		Permissions: []string{
			"users:read", "users:create", "users:update", "users:delete",
			"rbac:read",
			"categories:read", "categories:create", "categories:update", "categories:delete",
			"resellers:read", "resellers:create", "resellers:update", "resellers:delete",
			"suppliers:read", "suppliers:create", "suppliers:update", "suppliers:delete",
			"attributes:read", "attributes:create", "attributes:update", "attributes:delete",
			"products:read", "products:create", "products:update", "products:delete",
			"expense_categories:read", "expense_categories:create", "expense_categories:update", "expense_categories:delete",
		},
	},
	{
		Code:        "FINANCE",
		Name:        "Finance",
		Description: "Cash flow, expenses, payables, receivables, and profit & loss reports",
		IsSystem:    true,
	},
	{
		Code:        "CASHIER",
		Name:        "Cashier",
		Description: "POS checkout, order payments, repayment, and daily cash operations",
		IsSystem:    true,
	},
	{
		Code:        "DESIGNER",
		Name:        "Designer",
		Description: "Draft and job entry orders, customer/reseller selection, and SPK notes",
		IsSystem:    true,
	},
	{
		Code:        "PRODUCTION",
		Name:        "Production",
		Description: "Production queue, SPK viewing, and production status updates",
		IsSystem:    true,
	},
}

func seedRBAC(ctx context.Context, db *gorm.DB, log *slog.Logger) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		permIDByCode, err := upsertPermissions(tx)
		if err != nil {
			return err
		}

		roleIDByCode, err := upsertRolesAndMappings(tx, permIDByCode)
		if err != nil {
			return err
		}

		if err := assignDefaultOwnerUser(ctx, tx, roleIDByCode, log); err != nil {
			return err
		}

		log.InfoContext(ctx, "rbac seeded successfully",
			slog.Int("permissions_count", len(permIDByCode)),
			slog.Int("roles_count", len(roleIDByCode)),
		)
		return nil
	})
}

func upsertPermissions(tx *gorm.DB) (map[string]string, error) {
	for _, spec := range permissionCatalog {
		model := rbacinfra.PermissionModel{
			ID:          uuid.NewString(),
			Module:      spec.Module,
			Code:        spec.Code,
			Name:        spec.Name,
			Description: ptr.Ptr(spec.Description),
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "code"}},
			DoUpdates: clause.AssignmentColumns([]string{"module", "name", "description", "updated_at"}),
		}).Create(&model).Error; err != nil {
			return nil, err
		}
	}

	var stored []rbacinfra.PermissionModel
	if err := tx.Find(&stored).Error; err != nil {
		return nil, err
	}

	permIDByCode := make(map[string]string, len(stored))
	for _, p := range stored {
		permIDByCode[p.Code] = p.ID
	}
	return permIDByCode, nil
}

func upsertRolesAndMappings(tx *gorm.DB, permIDByCode map[string]string) (map[string]string, error) {
	roleIDByCode := make(map[string]string, len(defaultRoles))

	for _, spec := range defaultRoles {
		var existing rbacinfra.RoleModel
		err := tx.Where("code = ? AND deleted_at IS NULL", spec.Code).First(&existing).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return nil, err
		}

		if err == gorm.ErrRecordNotFound {
			existing = rbacinfra.RoleModel{
				ID:          uuid.NewString(),
				Code:        spec.Code,
				Name:        spec.Name,
				Description: ptr.Ptr(spec.Description),
				IsSystem:    spec.IsSystem,
				IsActive:    true,
			}
			if createErr := tx.Create(&existing).Error; createErr != nil {
				return nil, createErr
			}
		}

		roleIDByCode[spec.Code] = existing.ID

		targetCodes := spec.Permissions
		if spec.AllPerms {
			targetCodes = make([]string, 0, len(permIDByCode))
			for code := range permIDByCode {
				targetCodes = append(targetCodes, code)
			}
		}

		if len(targetCodes) == 0 {
			continue
		}

		rows := make([]rbacinfra.RolePermissionModel, 0, len(targetCodes))
		for _, code := range targetCodes {
			permID, ok := permIDByCode[code]
			if !ok {
				continue
			}
			rows = append(rows, rbacinfra.RolePermissionModel{
				RoleID:       existing.ID,
				PermissionID: permID,
			})
		}

		if len(rows) > 0 {
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error; err != nil {
				return nil, err
			}
		}
	}

	return roleIDByCode, nil
}

func assignDefaultOwnerUser(ctx context.Context, tx *gorm.DB, roleIDByCode map[string]string, log *slog.Logger) error {
	ownerRoleID, ok := roleIDByCode["OWNER"]
	if !ok {
		return nil
	}

	userRepo := userinfra.NewUserRepository(tx)
	devUser, err := userRepo.GetByUsername(ctx, "developer")
	if err != nil || devUser == nil {
		return nil
	}

	mapping := rbacinfra.UserRoleModel{
		UserID: devUser.ID,
		RoleID: ownerRoleID,
	}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&mapping).Error; err != nil {
		return err
	}

	log.InfoContext(ctx, "assigned OWNER role to developer user", slog.String("user_id", devUser.ID))
	return nil
}
