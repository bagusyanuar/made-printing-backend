package usecase

import (
	"context"
	"log/slog"
	"strings"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/money"
)

// ResellerUsecase defines application business rules for resellers and customer level lookups.
type ResellerUsecase interface {
	List(ctx context.Context, filter domain.ResellerFilter, page domain.PageQuery) ([]*ResellerResponse, int64, error)
	GetLookup(ctx context.Context, filter domain.ResellerFilter, page domain.PageQuery) ([]*domain.ResellerLookup, int64, error)
	GetCustomerLevelLookup(ctx context.Context, search *string, page domain.PageQuery) ([]*domain.CustomerLevelLookup, int64, error)
	GetByID(ctx context.Context, id string) (*ResellerResponse, error)
	Create(ctx context.Context, input CreateResellerInput) (*ResellerResponse, error)
	Update(ctx context.Context, id string, input UpdateResellerInput) (*ResellerResponse, error)
	Delete(ctx context.Context, id string) error
}

type resellerUsecase struct {
	repo domain.ResellerRepository
	log  *slog.Logger
}

// NewResellerUsecase constructs a ResellerUsecase.
func NewResellerUsecase(repo domain.ResellerRepository, log *slog.Logger) ResellerUsecase {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &resellerUsecase{repo: repo, log: log}
}

func (u *resellerUsecase) List(ctx context.Context, filter domain.ResellerFilter, page domain.PageQuery) ([]*ResellerResponse, int64, error) {
	items, total, err := u.repo.List(ctx, filter, page)
	if err != nil {
		return nil, 0, err
	}
	return ToResellerResponses(items), total, nil
}

func (u *resellerUsecase) GetLookup(ctx context.Context, filter domain.ResellerFilter, page domain.PageQuery) ([]*domain.ResellerLookup, int64, error) {
	return u.repo.GetLookup(ctx, filter, page)
}

func (u *resellerUsecase) GetCustomerLevelLookup(ctx context.Context, search *string, page domain.PageQuery) ([]*domain.CustomerLevelLookup, int64, error) {
	return u.repo.GetCustomerLevelLookup(ctx, search, page)
}

func (u *resellerUsecase) GetByID(ctx context.Context, id string) (*ResellerResponse, error) {
	item, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return ToResellerResponse(item), nil
}

func (u *resellerUsecase) Create(ctx context.Context, input CreateResellerInput) (*ResellerResponse, error) {
	levelID := normalizeOptionalStr(input.CustomerLevelID)
	if levelID != nil {
		exists, err := u.repo.CustomerLevelExists(ctx, *levelID)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, domain.ErrInvalidCustomerLevel
		}
	}

	email := normalizeOptionalLower(input.Email)
	if email != nil {
		if _, err := u.repo.GetByEmail(ctx, *email); err == nil {
			return nil, domain.ErrEmailAlreadyExists
		}
	}

	var limitAmount int64
	if input.CreditLimit != nil {
		limitAmount = *input.CreditLimit
	}
	creditLimit, err := money.New(limitAmount, "IDR")
	if err != nil {
		return nil, domain.ErrNegativeCreditLimit
	}

	reseller := domain.NewReseller(
		input.ID,
		levelID,
		input.Name,
		email,
		normalizeOptionalStr(input.Phone),
		normalizeOptionalStr(input.Address),
		creditLimit,
	)

	if err := u.repo.Create(ctx, reseller); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "reseller created", slog.String("reseller_id", reseller.ID), slog.String("name", reseller.Name))
	return ToResellerResponse(reseller), nil
}

func (u *resellerUsecase) Update(ctx context.Context, id string, input UpdateResellerInput) (*ResellerResponse, error) {
	reseller, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.CustomerLevelID != nil {
		levelID := normalizeOptionalStr(input.CustomerLevelID)
		if levelID != nil {
			exists, err := u.repo.CustomerLevelExists(ctx, *levelID)
			if err != nil {
				return nil, err
			}
			if !exists {
				return nil, domain.ErrInvalidCustomerLevel
			}
		}
		reseller.CustomerLevelID = levelID
	}

	if input.Name != nil {
		reseller.Name = strings.TrimSpace(*input.Name)
	}

	if input.Email != nil {
		email := normalizeOptionalLower(input.Email)
		if email != nil {
			if existing, err := u.repo.GetByEmail(ctx, *email); err == nil && existing != nil && existing.ID != reseller.ID {
				return nil, domain.ErrEmailAlreadyExists
			}
		}
		reseller.Email = email
	}

	if input.Phone != nil {
		reseller.Phone = normalizeOptionalStr(input.Phone)
	}
	if input.Address != nil {
		reseller.Address = normalizeOptionalStr(input.Address)
	}
	if input.CreditLimit != nil {
		creditLimit, err := money.New(*input.CreditLimit, "IDR")
		if err != nil {
			return nil, domain.ErrNegativeCreditLimit
		}
		reseller.CreditLimit = creditLimit
	}

	if err := u.repo.Update(ctx, reseller); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "reseller updated", slog.String("reseller_id", reseller.ID))
	return ToResellerResponse(reseller), nil
}

func (u *resellerUsecase) Delete(ctx context.Context, id string) error {
	if _, err := u.repo.GetByID(ctx, id); err != nil {
		return err
	}

	if err := u.repo.Delete(ctx, id); err != nil {
		return err
	}

	u.log.InfoContext(ctx, "reseller deleted", slog.String("reseller_id", id))
	return nil
}

func normalizeOptionalStr(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func normalizeOptionalLower(raw *string) *string {
	if raw == nil {
		return nil
	}
	trimmed := strings.ToLower(strings.TrimSpace(*raw))
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
