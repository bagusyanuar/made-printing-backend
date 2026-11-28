package main

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"

	userdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/user/domain"
	userinfra "github.com/bagusyanuar/made-printing-backend/internal/modules/user/infrastructure"
	"github.com/bagusyanuar/made-printing-backend/pkg/password"
	"github.com/bagusyanuar/made-printing-backend/pkg/ptr"
)

type seedUserSpec struct {
	Username string
	Name     string
	Email    string
	Password string
	PIN      string
	Status   string
}

var initialUsers = []seedUserSpec{
	{
		Username: "developer",
		Name:     "Developer",
		Email:    "developer@madeprinting.com",
		Password: "@Developer123",
		PIN:      "123456",
		Status:   userdomain.StatusActive,
	},
}

func seedUsers(ctx context.Context, db *gorm.DB, log *slog.Logger) error {
	userRepo := userinfra.NewUserRepository(db)

	for _, spec := range initialUsers {
		existing, err := userRepo.GetByUsername(ctx, spec.Username)
		if err == nil && existing != nil {
			updated, err := backfillMissingUserFields(ctx, userRepo, existing, spec)
			if err != nil {
				return err
			}
			if updated {
				log.InfoContext(ctx, "seed user backfilled missing fields",
					slog.String("user_id", existing.ID),
					slog.String("username", existing.Username),
				)
			} else {
				log.InfoContext(ctx, "seed user already exists, skipping",
					slog.String("user_id", existing.ID),
					slog.String("username", existing.Username),
				)
			}
			continue
		}
		if err != nil && !errors.Is(err, userdomain.ErrUserNotFound) {
			return err
		}

		hashedPassword, err := password.Hash(spec.Password)
		if err != nil {
			return err
		}

		var hashedPIN *string
		if strings.TrimSpace(spec.PIN) != "" {
			pinHash, err := password.Hash(spec.PIN)
			if err != nil {
				return err
			}
			hashedPIN = &pinHash
		}

		var emailPtr *string
		if strings.TrimSpace(spec.Email) != "" {
			emailPtr = ptr.Ptr(strings.ToLower(strings.TrimSpace(spec.Email)))
		}

		newUser := userdomain.NewUser(
			"",
			spec.Username,
			ptr.Ptr(spec.Name),
			emailPtr,
			hashedPassword,
			hashedPIN,
			spec.Status,
		)

		if err := userRepo.Create(ctx, newUser); err != nil {
			return err
		}

		log.InfoContext(ctx, "seed user created",
			slog.String("user_id", newUser.ID),
			slog.String("username", newUser.Username),
		)
	}

	return nil
}

func backfillMissingUserFields(ctx context.Context, repo userdomain.UserRepository, existing *userdomain.User, spec seedUserSpec) (bool, error) {
	changed := false

	if existing.Name == nil && strings.TrimSpace(spec.Name) != "" {
		existing.Name = ptr.Ptr(spec.Name)
		changed = true
	}
	if existing.Email == nil && strings.TrimSpace(spec.Email) != "" {
		existing.Email = ptr.Ptr(strings.ToLower(strings.TrimSpace(spec.Email)))
		changed = true
	}
	if existing.Pin == nil && strings.TrimSpace(spec.PIN) != "" {
		pinHash, err := password.Hash(spec.PIN)
		if err != nil {
			return false, err
		}
		existing.Pin = &pinHash
		changed = true
	}

	if !changed {
		return false, nil
	}

	existing.UpdatedAt = time.Now().UTC()
	if err := repo.Update(ctx, existing); err != nil {
		return false, err
	}
	return true, nil
}
