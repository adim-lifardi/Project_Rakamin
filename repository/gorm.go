package repository

import (
	"context"

	"gorm.io/gorm"

	"project/models"
)

type UserRepo interface {
	Create(ctx context.Context, u *models.User) error
	CheckUnique(ctx context.Context, email, phone string) error
	FindByEmailOrPhone(ctx context.Context, ident string) (*models.User, error)
	GetByID(ctx context.Context, id uint) (*models.User, error)
	ExistsEmailOther(ctx context.Context, id uint, email string) (bool, error)
	ExistsPhoneOther(ctx context.Context, id uint, phone string) (bool, error)
	Update(ctx context.Context, id uint, updates map[string]interface{}) error
}

type TokoRepo interface {
	Create(ctx context.Context, t *models.Toko) error
	GetByUserID(ctx context.Context, uid uint) (*models.Toko, error)
	UpdateByUserID(ctx context.Context, uid uint, updates map[string]interface{}) error
}

type AlamatRepo interface {
	Create(ctx context.Context, a *models.Alamat) error
	List(ctx context.Context, uid uint, page, limit int, q string) ([]models.Alamat, int, error)
	GetOwner(ctx context.Context, id uint) (uint, error)
	Update(ctx context.Context, id uint, updates map[string]interface{}) error
	Delete(ctx context.Context, id uint) error
	Owns(ctx context.Context, alamatID, uid uint) (bool, error)
}

type CategoryRepo interface {
	Create(ctx context.Context, c *models.Category) error
	List(ctx context.Context, page, limit int, q string) ([]models.Category, int, error)
	Update(ctx context.Context, id uint, updates map[string]interface{}) error
	Delete(ctx context.Context, id uint) error
}

type ProdukRepo interface {
	Create(ctx context.Context, p *models.Produk) error
	List(ctx context.Context, page, limit int, q string, catID uint, min, max string) ([]models.Produk, int, error)
	GetByID(ctx context.Context, id uint) (*models.Produk, error)
	GetForUpdate(ctx context.Context, tx *gorm.DB, id uint) (*models.Produk, error)
	Update(ctx context.Context, id uint, updates map[string]interface{}) error
	Delete(ctx context.Context, id uint) error
	UpdateStock(ctx context.Context, tx *gorm.DB, id uint, stok int) error
	OwnsProduct(ctx context.Context, id, uid uint) (bool, error)
	AddPhoto(ctx context.Context, pid uint, url string) error
	GetUserStoreID(ctx context.Context, uid uint) (uint, error)
}

type LogProdukRepo interface {
	Create(ctx context.Context, tx *gorm.DB, lp models.LogProduk) (uint, error)
}

type TrxRepo interface {
	Create(ctx context.Context, tx *gorm.DB, t *models.Trx) error
	AddDetail(ctx context.Context, tx *gorm.DB, d *models.DetailTrx) error
	ListByUser(ctx context.Context, uid uint, page, limit int, status string) ([]models.Trx, int, error)
	GetOwned(ctx context.Context, uid, id uint) (*models.Trx, error)
}

// GORM implementations
type Repos struct {
	DB      *gorm.DB
	Users   UserRepo
	Tokos   TokoRepo
	Alamats AlamatRepo
	Cats    CategoryRepo
	Produks ProdukRepo
	Logs    LogProdukRepo
	Trxes   TrxRepo
}

func NewRepos(db *gorm.DB) *Repos {
	return &Repos{
		DB:      db,
		Users:   &userRepo{db},
		Tokos:   &tokoRepo{db},
		Alamats: &alamatRepo{db},
		Cats:    &categoryRepo{db},
		Produks: &produkRepo{db},
		Logs:    &logProdukRepo{db},
		Trxes:   &trxRepo{db},
	}
}
