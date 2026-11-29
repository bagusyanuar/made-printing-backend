package main

import (
	"context"
	"log/slog"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	resellerdomain "github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/domain"
	resellerinfra "github.com/bagusyanuar/made-printing-backend/internal/modules/reseller/infrastructure"
)

var defaultCustomerLevels = []resellerinfra.CustomerLevelModel{
	{
		ID:                 resellerdomain.DefaultEndUserLevelID,
		Name:               "End User",
		DiscountPercentage: 0,
	},
	{
		ID:                 resellerdomain.DefaultResellerLevelID,
		Name:               "Reseller",
		DiscountPercentage: 0,
	},
}

func seedCustomerLevels(ctx context.Context, db *gorm.DB, log *slog.Logger) error {
	for _, level := range defaultCustomerLevels {
		if err := db.WithContext(ctx).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"name", "updated_at"}),
		}).Create(&level).Error; err != nil {
			return err
		}
	}

	log.InfoContext(ctx, "customer levels seeded successfully", slog.Int("count", len(defaultCustomerLevels)))
	return nil
}
