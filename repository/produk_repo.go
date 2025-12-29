package repository

import (
	"context"

	"project/models"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type produkRepo struct{ db *gorm.DB }

func (r *produkRepo) Create(ctx context.Context, p *models.Produk) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *produkRepo) List(ctx context.Context, page, limit int, q string, catID uint, min, max string) ([]models.Produk, int, error) {
	var items []models.Produk
	var total int64
	qb := r.db.WithContext(ctx).Model(&models.Produk{})
	if q != "" {
		qb = qb.Where("nama_produk LIKE ? OR deskripsi LIKE ?", "%"+q+"%", "%"+q+"%")
	}
	if catID > 0 {
		qb = qb.Where("category_id = ?", catID)
	}
	if min != "" {
		qb = qb.Where("harga_konsumen >= ?", decimal.RequireFromString(min))
	}
	if max != "" {
		qb = qb.Where("harga_konsumen <= ?", decimal.RequireFromString(max))
	}
	if err := qb.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	offset := (page - 1) * limit
	if err := qb.Preload("Foto").Offset(offset).Limit(limit).Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, int(total), nil
}

func (r *produkRepo) GetByID(ctx context.Context, id uint) (*models.Produk, error) {
	var p models.Produk
	err := r.db.WithContext(ctx).Preload("Foto").First(&p, id).Error
	if err != nil {
		return nil, fiberErrNotFound()
	}
	return &p, nil
}

func (r *produkRepo) GetForUpdate(ctx context.Context, tx *gorm.DB, id uint) (*models.Produk, error) {
	var p models.Produk
	err := tx.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&p, id).Error
	if err != nil {
		return nil, fiberErrNotFound()
	}
	return &p, nil
}

func (r *produkRepo) Update(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.Produk{}).Where("id = ?", id).Updates(updates).Error
}

func (r *produkRepo) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.Produk{}, id).Error
}

func (r *produkRepo) UpdateStock(ctx context.Context, tx *gorm.DB, id uint, stok int) error {
	return tx.WithContext(ctx).Model(&models.Produk{}).Where("id = ?", id).Update("stok", stok).Error
}

func (r *produkRepo) OwnsProduct(ctx context.Context, id, uid uint) (bool, error) {
	var p models.Produk
	if err := r.db.WithContext(ctx).Select("id, toko_id").First(&p, id).Error; err != nil {
		return false, fiberErrNotFound()
	}
	var t models.Toko
	if err := r.db.WithContext(ctx).Select("id, user_id").First(&t, p.TokoID).Error; err != nil {
		return false, err
	}
	return t.UserID == uid, nil
}

func (r *produkRepo) AddPhoto(ctx context.Context, pid uint, url string) error {
	fp := models.FotoProduk{ProdukID: pid, URL: url}
	return r.db.WithContext(ctx).Create(&fp).Error
}

func (r *produkRepo) GetUserStoreID(ctx context.Context, uid uint) (uint, error) {
	var t models.Toko
	if err := r.db.WithContext(ctx).Select("id").Where("user_id = ?", uid).First(&t).Error; err != nil {
		return 0, fiberErrNotFound()
	}
	return t.ID, nil
}
