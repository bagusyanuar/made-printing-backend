package infrastructure

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/gormscope"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

var userSelectColumns = []string{
	"id",
	"username",
	"name",
	"email",
	"password",
	"pin",
	"status",
	"created_at",
	"updated_at",
	"deleted_at",
}

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a GORM-backed UserRepository implementation.
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) getDB(ctx context.Context) *gorm.DB {
	return trx.GetDB(ctx, r.db)
}

func (r *userRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var model UserModel
	err := r.getDB(ctx).
		Select(userSelectColumns).
		First(&model, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *userRepository) GetByIDs(ctx context.Context, ids []string) ([]*domain.User, error) {
	if len(ids) == 0 {
		return []*domain.User{}, nil
	}

	var models []UserModel
	err := r.getDB(ctx).
		Select(userSelectColumns).
		Scopes(gormscope.FilterIn("id", ids)).
		Find(&models).Error
	if err != nil {
		return nil, err
	}

	users := make([]*domain.User, len(models))
	for i := range models {
		users[i] = models[i].ToDomain()
	}
	return users, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	var model UserModel
	err := r.getDB(ctx).
		Select(userSelectColumns).
		First(&model, "LOWER(username) = LOWER(?)", strings.TrimSpace(username)).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var model UserModel
	err := r.getDB(ctx).
		Select(userSelectColumns).
		First(&model, "LOWER(email) = LOWER(?)", strings.TrimSpace(email)).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return model.ToDomain(), nil
}

func (r *userRepository) List(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.User, int64, error) {
	query := r.getDB(ctx).Model(&UserModel{}).
		Scopes(gormscope.FilterExact("status", filter.Status))

	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		pattern := "%" + strings.TrimSpace(*filter.Search) + "%"
		query = query.Where("(username ILIKE ? OR name ILIKE ? OR email ILIKE ?)", pattern, pattern, pattern)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []UserModel
	err := query.
		Select(userSelectColumns).
		Order("created_at DESC").
		Offset(page.Offset).
		Limit(page.PerPage).
		Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	users := make([]*domain.User, len(models))
	for i := range models {
		users[i] = models[i].ToDomain()
	}
	return users, total, nil
}

func (r *userRepository) GetLookup(ctx context.Context, filter domain.UserFilter, page domain.PageQuery) ([]*domain.UserLookup, int64, error) {
	activeStatus := domain.StatusActive
	if filter.Status != nil && strings.TrimSpace(*filter.Status) != "" {
		activeStatus = strings.ToUpper(strings.TrimSpace(*filter.Status))
	}

	query := r.getDB(ctx).Model(&UserModel{}).
		Where("status = ?", activeStatus)

	if filter.Search != nil && strings.TrimSpace(*filter.Search) != "" {
		pattern := "%" + strings.TrimSpace(*filter.Search) + "%"
		query = query.Where("(username ILIKE ? OR name ILIKE ?)", pattern, pattern)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []struct {
		ID       string  `gorm:"column:id"`
		Username string  `gorm:"column:username"`
		Name     *string `gorm:"column:name"`
	}

	err := query.
		Select("id, username, name").
		Order("COALESCE(NULLIF(name, ''), username) ASC").
		Offset(page.Offset).
		Limit(page.PerPage).
		Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	lookups := make([]*domain.UserLookup, len(rows))
	for i, row := range rows {
		displayName := row.Username
		if row.Name != nil && strings.TrimSpace(*row.Name) != "" {
			displayName = *row.Name
		}
		lookups[i] = &domain.UserLookup{
			ID:       row.ID,
			Name:     displayName,
			Username: row.Username,
		}
	}

	return lookups, total, nil
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	model := FromUserDomain(user)
	if err := r.getDB(ctx).Create(model).Error; err != nil {
		return mapPGUniqueError(err)
	}
	return nil
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	model := FromUserDomain(user)
	if err := r.getDB(ctx).Save(model).Error; err != nil {
		return mapPGUniqueError(err)
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	result := r.getDB(ctx).Delete(&UserModel{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func mapPGUniqueError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "uq_users_username":
			return domain.ErrUsernameAlreadyExists
		case "uq_users_email":
			return domain.ErrEmailAlreadyExists
		}
	}
	return err
}
