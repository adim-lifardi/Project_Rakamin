package services

import (
	"context"

	"project/models"
	"project/pkg/pagination"
	"project/repository"

	"github.com/shopspring/decimal"
)

type ProdukUC struct{ Repo repository.ProdukRepo }

type CreateProdukReq struct {
	NamaProduk    string `json:"nama_produk"`
	Slug          string `json:"slug"`
	HargaReseller string `json:"harga_reseller"`
	HargaKonsumen string `json:"harga_konsumen"`
	Stok          int    `json:"stok"`
	Deskripsi     string `json:"deskripsi"`
	CategoryID    uint   `json:"id_category"`
}

type UpdateProdukReq struct {
	NamaProduk    *string `json:"nama_produk"`
	Slug          *string `json:"slug"`
	HargaReseller *string `json:"harga_reseller"`
	HargaKonsumen *string `json:"harga_konsumen"`
	Stok          *int    `json:"stok"`
	Deskripsi     *string `json:"deskripsi"`
	CategoryID    *uint   `json:"id_category"`
}

func (uc *ProdukUC) CreateForUserStore(ctx context.Context, uid uint, in CreateProdukReq) error {
	tokoID, err := uc.Repo.GetUserStoreID(ctx, uid)
	if err != nil {
		return err
	}
	p := &models.Produk{
		NamaProduk:    in.NamaProduk,
		Slug:          in.Slug,
		HargaReseller: decimal.RequireFromString(in.HargaReseller),
		HargaKonsumen: decimal.RequireFromString(in.HargaKonsumen),
		Stok:          in.Stok,
		Deskripsi:     in.Deskripsi,
		TokoID:        tokoID,
		CategoryID:    in.CategoryID,
	}
	return uc.Repo.Create(ctx, p)
}

func (uc *ProdukUC) Update(ctx context.Context, uid, id uint, in UpdateProdukReq) error {
	owns, err := uc.Repo.OwnsProduct(ctx, id, uid)
	if err != nil {
		return err
	}
	if !owns {
		return fiberErrForbidden()
	}
	updates := map[string]interface{}{}
	if in.NamaProduk != nil {
		updates["nama_produk"] = *in.NamaProduk
	}
	if in.Slug != nil {
		updates["slug"] = *in.Slug
	}
	if in.HargaReseller != nil {
		updates["harga_reseller"] = decimal.RequireFromString(*in.HargaReseller)
	}
	if in.HargaKonsumen != nil {
		updates["harga_konsumen"] = decimal.RequireFromString(*in.HargaKonsumen)
	}
	if in.Stok != nil {
		updates["stok"] = *in.Stok
	}
	if in.Deskripsi != nil {
		updates["deskripsi"] = *in.Deskripsi
	}
	if in.CategoryID != nil {
		updates["category_id"] = *in.CategoryID
	}
	return uc.Repo.Update(ctx, id, updates)
}

func (uc *ProdukUC) Delete(ctx context.Context, uid, id uint) error {
	owns, err := uc.Repo.OwnsProduct(ctx, id, uid)
	if err != nil {
		return err
	}
	if !owns {
		return fiberErrForbidden()
	}
	return uc.Repo.Delete(ctx, id)
}

func (uc *ProdukUC) AddPhoto(ctx context.Context, uid, pid uint, url string) error {
	owns, err := uc.Repo.OwnsProduct(ctx, pid, uid)
	if err != nil {
		return err
	}
	if !owns {
		return fiberErrForbidden()
	}
	return uc.Repo.AddPhoto(ctx, pid, url)
}

func (uc *ProdukUC) OwnsProduct(ctx context.Context, uid, pid uint) bool {
	owns, _ := uc.Repo.OwnsProduct(ctx, pid, uid)
	return owns
}

func (uc *ProdukUC) Get(ctx context.Context, id uint) (*models.Produk, error) {
	return uc.Repo.GetByID(ctx, id)
}

func (uc *ProdukUC) List(ctx context.Context, page, limit int, q string, catID int, min, max string) ([]models.Produk, pagination.Meta, error) {
	items, total, err := uc.Repo.List(ctx, page, limit, q, uint(catID), min, max)
	return items, pagination.MetaFrom(total, page, limit), err
}
