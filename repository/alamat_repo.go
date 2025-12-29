package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"project/models"
)

type alamatRepo struct{ db *gorm.DB }

func (r *alamatRepo) Create(ctx context.Context, a *models.Alamat) error {
	return r.db.WithContext(ctx).Create(a).Error
}

func (r *alamatRepo) List(ctx context.Context, uid uint, page, limit int, q string) ([]models.Alamat, int, error) {
	var items []models.Alamat
	var total int64
	qb := r.db.WithContext(ctx).Model(&models.Alamat{}).Where("user_id = ?", uid)
	if q != "" {
		qb = qb.Where("judul_alamat LIKE ? OR detail_alamat LIKE ?", "%"+q+"%", "%"+q+"%")
	}
	if err := qb.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * limit
	if err := qb.Offset(offset).Limit(limit).Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, int(total), nil
}

func (r *alamatRepo) GetOwner(ctx context.Context, id uint) (uint, error) {
	var a models.Alamat
	err := r.db.WithContext(ctx).Select("id, user_id").First(&a, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, fiberErrNotFound()
	}
	return a.UserID, err
}

func (r *alamatRepo) Update(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.Alamat{}).Where("id = ?", id).Updates(updates).Error
}

func (r *alamatRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Alamat{}, id).Error
}

func (r *alamatRepo) Owns(ctx context.Context, alamatID, uid uint) (bool, error) {
	owner, err := r.GetOwner(ctx, alamatID)
	return owner == uid, err
}
