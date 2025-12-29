package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"project/models"
)

type tokoRepo struct{ db *gorm.DB }

func (r *tokoRepo) Create(ctx context.Context, t *models.Toko) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *tokoRepo) GetByUserID(ctx context.Context, uid uint) (*models.Toko, error) {
	var t models.Toko
	err := r.db.WithContext(ctx).Where("user_id = ?", uid).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiberErrNotFound()
	}
	return &t, err
}

func (r *tokoRepo) UpdateByUserID(ctx context.Context, uid uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.Toko{}).Where("user_id = ?", uid).Updates(updates).Error
}
