package repository

import (
	"context"

	"project/models"

	"gorm.io/gorm"
)

type categoryRepo struct{ db *gorm.DB }

func (r *categoryRepo) Create(ctx context.Context, c *models.Category) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *categoryRepo) List(ctx context.Context, page, limit int, q string) ([]models.Category, int, error) {
	var items []models.Category
	var total int64
	qb := r.db.WithContext(ctx).Model(&models.Category{})
	if q != "" {
		qb = qb.Where("nama_category LIKE ?", "%"+q+"%")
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

func (r *categoryRepo) Update(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.Category{}).Where("id = ?", id).Updates(updates).Error
}

func (r *categoryRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Category{}, id).Error
}
