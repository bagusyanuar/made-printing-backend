package usecase

import (
	"context"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"github.com/bagusyanuar/made-printing-backend/internal/modules/attribute/domain"
	"github.com/bagusyanuar/made-printing-backend/pkg/trx"
)

// AttributeUsecase defines application business rules for product attributes and options.
type AttributeUsecase interface {
	List(ctx context.Context, filter domain.AttributeFilter, page domain.PageQuery) ([]*AttributeResponse, int64, error)
	GetLookup(ctx context.Context, filter domain.AttributeFilter, page domain.PageQuery) ([]*domain.AttributeLookup, int64, error)
	GetByID(ctx context.Context, id string) (*AttributeResponse, error)
	Create(ctx context.Context, input CreateAttributeInput) (*AttributeResponse, error)
	Update(ctx context.Context, id string, input UpdateAttributeInput) (*AttributeResponse, error)
	Delete(ctx context.Context, id string) error
}

type attributeUsecase struct {
	repo      domain.AttributeRepository
	syncHook  domain.OptionSyncHook
	txManager trx.Manager
	log       *slog.Logger
}

// NewAttributeUsecase constructs an AttributeUsecase.
func NewAttributeUsecase(repo domain.AttributeRepository, txManager trx.Manager, log *slog.Logger) AttributeUsecase {
	return NewAttributeUsecaseWithSync(repo, nil, txManager, log)
}

// NewAttributeUsecaseWithSync constructs an AttributeUsecase with a product catalog sync hook.
func NewAttributeUsecaseWithSync(repo domain.AttributeRepository, syncHook domain.OptionSyncHook, txManager trx.Manager, log *slog.Logger) AttributeUsecase {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return &attributeUsecase{
		repo:      repo,
		syncHook:  syncHook,
		txManager: txManager,
		log:       log,
	}
}

func (u *attributeUsecase) List(ctx context.Context, filter domain.AttributeFilter, page domain.PageQuery) ([]*AttributeResponse, int64, error) {
	items, total, err := u.repo.List(ctx, filter, page)
	if err != nil {
		return nil, 0, err
	}
	return ToAttributeResponses(items), total, nil
}

func (u *attributeUsecase) GetLookup(ctx context.Context, filter domain.AttributeFilter, page domain.PageQuery) ([]*domain.AttributeLookup, int64, error) {
	return u.repo.GetLookup(ctx, filter, page)
}

func (u *attributeUsecase) GetByID(ctx context.Context, id string) (*AttributeResponse, error) {
	item, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return ToAttributeResponse(item), nil
}

func (u *attributeUsecase) Create(ctx context.Context, input CreateAttributeInput) (*AttributeResponse, error) {
	vt := strings.ToLower(strings.TrimSpace(input.ValueType))
	if !domain.IsValidValueType(vt) {
		return nil, domain.ErrInvalidValueType
	}

	code := strings.ToLower(strings.TrimSpace(input.Code))
	if _, err := u.repo.GetByCode(ctx, code); err == nil {
		return nil, domain.ErrAttributeCodeAlreadyExists
	}

	attr := domain.NewAttribute(input.ID, input.Name, code, vt, nil)
	opts, err := buildOptions(attr.ID, vt, input.Options)
	if err != nil {
		return nil, err
	}
	attr.Options = opts

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		return u.repo.Create(txCtx, attr)
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "attribute created", slog.String("attribute_id", attr.ID), slog.String("code", attr.Code))
	return ToAttributeResponse(attr), nil
}

func (u *attributeUsecase) Update(ctx context.Context, id string, input UpdateAttributeInput) (*AttributeResponse, error) {
	attr, err := u.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		attr.Name = strings.TrimSpace(*input.Name)
	}
	if input.Code != nil {
		normalized := strings.ToLower(strings.TrimSpace(*input.Code))
		if normalized != attr.Code {
			if existing, err := u.repo.GetByCode(ctx, normalized); err == nil && existing != nil && existing.ID != attr.ID {
				return nil, domain.ErrAttributeCodeAlreadyExists
			}
			attr.Code = normalized
		}
	}
	if input.ValueType != nil {
		vt := strings.ToLower(strings.TrimSpace(*input.ValueType))
		if !domain.IsValidValueType(vt) {
			return nil, domain.ErrInvalidValueType
		}
		attr.ValueType = vt
	}

	var replacedOptions []domain.AttributeOption
	var removedOptionIDs []string
	renamedOptions := make(map[string]string)

	shouldReplaceOptions := input.Options != nil || attr.ValueType != domain.ValueTypeOptions
	if shouldReplaceOptions {
		prevByID := make(map[string]string, len(attr.Options))
		for _, oldOpt := range attr.Options {
			prevByID[oldOpt.ID] = oldOpt.Value
		}

		replacedOptions, err = buildOptions(attr.ID, attr.ValueType, input.Options)
		if err != nil {
			return nil, err
		}

		newByID := make(map[string]string, len(replacedOptions))
		for _, newOpt := range replacedOptions {
			newByID[newOpt.ID] = newOpt.Value
			if oldVal, ok := prevByID[newOpt.ID]; ok && oldVal != newOpt.Value {
				renamedOptions[newOpt.ID] = newOpt.Value
			}
		}
		for oldID := range prevByID {
			if _, keep := newByID[oldID]; !keep {
				removedOptionIDs = append(removedOptionIDs, oldID)
			}
		}

		attr.Options = replacedOptions
	}

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		if u.syncHook != nil && len(removedOptionIDs) > 0 {
			affected, err := u.syncHook.FindActiveProductsByOptionIDs(txCtx, removedOptionIDs)
			if err != nil {
				return err
			}
			if len(affected) > 0 {
				if !input.Force {
					return &domain.OptionInUseError{Affected: affected}
				}
				if err := u.syncHook.CascadeSoftDeleteByOptionIDs(txCtx, removedOptionIDs); err != nil {
					return err
				}
			}
		}

		if err := u.repo.Update(txCtx, attr); err != nil {
			return err
		}
		if shouldReplaceOptions {
			if err := u.repo.ReplaceOptions(txCtx, attr.ID, replacedOptions); err != nil {
				return err
			}
		}
		if u.syncHook != nil && len(renamedOptions) > 0 {
			if err := u.syncHook.SyncOptionValues(txCtx, renamedOptions); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	u.log.InfoContext(ctx, "attribute updated", slog.String("attribute_id", attr.ID))
	return ToAttributeResponse(attr), nil
}

func (u *attributeUsecase) Delete(ctx context.Context, id string) error {
	if _, err := u.repo.GetByID(ctx, id); err != nil {
		return err
	}

	if err := u.runTx(ctx, func(txCtx context.Context) error {
		return u.repo.Delete(txCtx, id)
	}); err != nil {
		return err
	}

	u.log.InfoContext(ctx, "attribute deleted", slog.String("attribute_id", id))
	return nil
}

func (u *attributeUsecase) runTx(ctx context.Context, fn func(context.Context) error) error {
	if u.txManager == nil {
		return fn(ctx)
	}
	return u.txManager.Execute(ctx, fn)
}

func buildOptions(attributeID, valueType string, inputs []AttributeOptionInput) ([]domain.AttributeOption, error) {
	if valueType != domain.ValueTypeOptions {
		return []domain.AttributeOption{}, nil
	}

	seen := make(map[string]struct{}, len(inputs))
	opts := make([]domain.AttributeOption, 0, len(inputs))
	for _, in := range inputs {
		val := strings.TrimSpace(in.Value)
		if val == "" {
			continue
		}
		key := strings.ToLower(val)
		if _, dup := seen[key]; dup {
			return nil, domain.ErrDuplicateOptionValue
		}
		seen[key] = struct{}{}

		optID := strings.TrimSpace(in.ID)
		if optID == "" {
			optID = uuid.NewString()
		}
		opts = append(opts, domain.AttributeOption{
			ID:          optID,
			AttributeID: attributeID,
			Value:       val,
		})
	}

	if len(opts) == 0 {
		return nil, domain.ErrOptionsRequired
	}
	return opts, nil
}
