package infrastructure

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/rbac/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

type rbacRepository struct {
	db *gorm.DB
}

// NewRBACRepository creates a GORM-backed domain.RBACRepository.
func NewRBACRepository(db *gorm.DB) domain.RBACRepository {
	return &rbacRepository{db: db}
}

func (r *rbacRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db).WithContext(ctx)
}

func (r *rbacRepository) ListRoles(ctx context.Context, filter domain.RoleFilter, page domain.PageQuery) ([]*domain.Role, int64, error) {
	query := r.getDB(ctx).Model(&RoleModel{})
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		query = applyRoleSearch(query, *filter.Search)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []RoleModel
	if err := query.Order("is_system DESC, name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.Role, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, total, nil
}

func (r *rbacRepository) GetRoleLookup(ctx context.Context, filter domain.RoleFilter, page domain.PageQuery) ([]*domain.RoleLookup, int64, error) {
	query := r.getDB(ctx).Model(&RoleModel{}).Where("is_active = ?", true)
	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		query = applyRoleSearch(query, *filter.Search)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []RoleModel
	if err := query.Select("id", "code", "name").
		Order("name ASC").
		Limit(page.PerPage).
		Offset(page.Offset).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]*domain.RoleLookup, len(models))
	for i := range models {
		out[i] = &domain.RoleLookup{
			ID:   models[i].ID,
			Code: models[i].Code,
			Name: models[i].Name,
		}
	}
	return out, total, nil
}

func applyRoleSearch(query *gorm.DB, raw string) *gorm.DB {
	pattern := "%" + strings.TrimSpace(raw) + "%"
	return query.Where("code ILIKE ? OR name ILIKE ?", pattern, pattern)
}

func (r *rbacRepository) GetRoleByID(ctx context.Context, id string) (*domain.Role, error) {
	var model RoleModel
	if err := r.getDB(ctx).Where("id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrRoleNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *rbacRepository) GetRoleByCode(ctx context.Context, code string) (*domain.Role, error) {
	var model RoleModel
	if err := r.getDB(ctx).Where("code = ?", strings.ToUpper(strings.TrimSpace(code))).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrRoleNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *rbacRepository) CreateRole(ctx context.Context, role *domain.Role) error {
	model := FromRoleDomain(role)
	if err := r.getDB(ctx).Create(model).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || strings.Contains(err.Error(), "uq_roles_code") {
			return domain.ErrRoleCodeAlreadyExists
		}
		return err
	}
	role.CreatedAt = model.CreatedAt
	role.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *rbacRepository) UpdateRole(ctx context.Context, role *domain.Role) error {
	res := r.getDB(ctx).Model(&RoleModel{}).
		Where("id = ?", role.ID).
		Updates(map[string]any{
			"code":        role.Code,
			"name":        role.Name,
			"description": role.Description,
			"is_active":   role.IsActive,
		})
	if res.Error != nil {
		if errors.Is(res.Error, gorm.ErrDuplicatedKey) || strings.Contains(res.Error.Error(), "uq_roles_code") {
			return domain.ErrRoleCodeAlreadyExists
		}
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrRoleNotFound
	}
	return nil
}

func (r *rbacRepository) DeleteRole(ctx context.Context, id string) error {
	res := r.getDB(ctx).Where("id = ?", id).Delete(&RoleModel{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrRoleNotFound
	}
	return nil
}

func (r *rbacRepository) ListPermissions(ctx context.Context, module *string) ([]*domain.Permission, error) {
	query := r.getDB(ctx).Model(&PermissionModel{})
	if module != nil && strings.TrimSpace(*module) != "" {
		query = query.Where("module = ?", strings.ToLower(strings.TrimSpace(*module)))
	}

	var models []PermissionModel
	if err := query.Order("module ASC, code ASC").Find(&models).Error; err != nil {
		return nil, err
	}

	out := make([]*domain.Permission, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, nil
}

func (r *rbacRepository) GetPermissionsByRoleID(ctx context.Context, roleID string) ([]*domain.Permission, error) {
	var models []PermissionModel
	err := r.getDB(ctx).
		Table("permissions p").
		Select("p.*").
		Joins("INNER JOIN role_permissions rp ON rp.permission_id = p.id").
		Where("rp.role_id = ?", roleID).
		Order("p.module ASC, p.code ASC").
		Scan(&models).Error
	if err != nil {
		return nil, err
	}

	out := make([]*domain.Permission, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, nil
}

func (r *rbacRepository) GetPermissionIDsByCodes(ctx context.Context, codes []string) ([]string, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	var ids []string
	err := r.getDB(ctx).Model(&PermissionModel{}).
		Where("code IN ?", codes).
		Pluck("id", &ids).Error
	return ids, err
}

func (r *rbacRepository) CountPermissionsByIDs(ctx context.Context, ids []string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var count int64
	err := r.getDB(ctx).Model(&PermissionModel{}).Where("id IN ?", ids).Count(&count).Error
	return count, err
}

func (r *rbacRepository) SyncRolePermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	db := r.getDB(ctx)
	if err := db.Where("role_id = ?", roleID).Delete(&RolePermissionModel{}).Error; err != nil {
		return err
	}
	if len(permissionIDs) == 0 {
		return nil
	}

	rows := make([]RolePermissionModel, 0, len(permissionIDs))
	for _, permID := range permissionIDs {
		rows = append(rows, RolePermissionModel{
			RoleID:       roleID,
			PermissionID: permID,
		})
	}
	return db.Create(&rows).Error
}

func (r *rbacRepository) GetRolesByUserID(ctx context.Context, userID string) ([]*domain.Role, error) {
	var models []RoleModel
	err := r.getDB(ctx).
		Table("roles r").
		Select("r.*").
		Joins("INNER JOIN user_roles ur ON ur.role_id = r.id").
		Where("ur.user_id = ? AND r.deleted_at IS NULL", userID).
		Order("r.is_system DESC, r.name ASC").
		Scan(&models).Error
	if err != nil {
		return nil, err
	}

	out := make([]*domain.Role, len(models))
	for i := range models {
		out[i] = models[i].ToDomain()
	}
	return out, nil
}

func (r *rbacRepository) GetUserPermissionCodes(ctx context.Context, userID string) ([]string, error) {
	var codes []string
	err := r.getDB(ctx).
		Table("permissions p").
		Distinct("p.code").
		Joins("INNER JOIN role_permissions rp ON rp.permission_id = p.id").
		Joins("INNER JOIN roles r ON r.id = rp.role_id AND r.deleted_at IS NULL AND r.is_active = TRUE").
		Joins("INNER JOIN user_roles ur ON ur.role_id = r.id").
		Where("ur.user_id = ?", userID).
		Order("p.code ASC").
		Pluck("p.code", &codes).Error
	return codes, err
}

func (r *rbacRepository) CountActiveRolesByIDs(ctx context.Context, ids []string) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var count int64
	err := r.getDB(ctx).Model(&RoleModel{}).
		Where("id IN ? AND is_active = TRUE", ids).
		Count(&count).Error
	return count, err
}

func (r *rbacRepository) SyncUserRoles(ctx context.Context, userID string, roleIDs []string) error {
	db := r.getDB(ctx)
	if err := db.Where("user_id = ?", userID).Delete(&UserRoleModel{}).Error; err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		return nil
	}

	rows := make([]UserRoleModel, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		rows = append(rows, UserRoleModel{
			UserID: userID,
			RoleID: roleID,
		})
	}
	return db.Create(&rows).Error
}
