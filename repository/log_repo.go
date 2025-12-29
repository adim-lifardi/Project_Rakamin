package repository

import (
	"context"

	"project/models"

	"gorm.io/gorm"
)

type logProdukRepo struct{ db *gorm.DB }

func (r *logProdukRepo) Create(ctx context.Context, tx *gorm.DB, lp models.LogProduk) (uint, error) {
	if err := tx.WithContext(ctx).Create(&lp).Error; err != nil {
		return 0, err
	}
	return lp.ID, nil
}
