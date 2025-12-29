package repository

import (
	"context"
	"errors"

	"project/models"

	"gorm.io/gorm"
)

type trxRepo struct{ db *gorm.DB }

func (r *trxRepo) Create(ctx context.Context, tx *gorm.DB, t *models.Trx) error {
	return tx.WithContext(ctx).Create(t).Error
}

func (r *trxRepo) AddDetail(ctx context.Context, tx *gorm.DB, d *models.DetailTrx) error {
	return tx.WithContext(ctx).Create(d).Error
}

func (r *trxRepo) ListByUser(ctx context.Context, uid uint, page, limit int, status string) ([]models.Trx, int, error) {
	var items []models.Trx
	var total int64
	qb := r.db.WithContext(ctx).Model(&models.Trx{}).Where("user_id = ?", uid)
	if status != "" {
		qb = qb.Where("status = ?", status)
	}
	if err := qb.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * limit
	if err := qb.Offset(offset).Limit(limit).Order("created_at DESC").Preload("Detail").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, int(total), nil
}

func (r *trxRepo) GetOwned(ctx context.Context, uid, id uint) (*models.Trx, error) {
	var t models.Trx
	err := r.db.WithContext(ctx).Preload("Detail").Where("id = ? AND user_id = ?", id, uid).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiberErrNotFound()
	}
	return &t, err
}
