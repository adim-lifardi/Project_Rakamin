package services

import (
	"context"

	"project/models"
	"project/pkg/pagination"
	"project/repository"
)

type AlamatUC struct{ Repo repository.AlamatRepo }

type CreateAlamatReq struct {
	JudulAlamat  string `json:"judul_alamat"`
	NamaPenerima string `json:"nama_penerima"`
	NoTelp       string `json:"no_telp"`
	DetailAlamat string `json:"detail_alamat"`
}

type UpdateAlamatReq struct {
	JudulAlamat  *string `json:"judul_alamat"`
	NamaPenerima *string `json:"nama_penerima"`
	NoTelp       *string `json:"no_telp"`
	DetailAlamat *string `json:"detail_alamat"`
}

func (uc *AlamatUC) List(ctx context.Context, uid uint, page, limit int, q string) ([]models.Alamat, pagination.Meta, error) {
	items, total, err := uc.Repo.List(ctx, uid, page, limit, q)
	return items, pagination.MetaFrom(total, page, limit), err
}

func (uc *AlamatUC) Create(ctx context.Context, uid uint, in CreateAlamatReq) error {
	a := &models.Alamat{
		UserID:       uid,
		JudulAlamat:  in.JudulAlamat,
		NamaPenerima: in.NamaPenerima,
		NoTelp:       in.NoTelp,
		DetailAlamat: in.DetailAlamat,
	}
	return uc.Repo.Create(ctx, a)
}

func (uc *AlamatUC) Update(ctx context.Context, id uint, in UpdateAlamatReq) error {
	updates := map[string]interface{}{}
	if in.JudulAlamat != nil {
		updates["judul_alamat"] = *in.JudulAlamat
	}
	if in.NamaPenerima != nil {
		updates["nama_penerima"] = *in.NamaPenerima
	}
	if in.NoTelp != nil {
		updates["no_telp"] = *in.NoTelp
	}
	if in.DetailAlamat != nil {
		updates["detail_alamat"] = *in.DetailAlamat
	}
	return uc.Repo.Update(ctx, id, updates)
}

func (uc *AlamatUC) Delete(ctx context.Context, id uint) error {
	return uc.Repo.Delete(ctx, id)
}
