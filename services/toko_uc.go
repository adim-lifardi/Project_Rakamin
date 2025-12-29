package services

import (
	"context"

	"project/repository"
)

type TokoUC struct{ Tokos repository.TokoRepo }

type UpdateTokoReq struct {
	NamaToko *string `json:"nama_toko"`
	UrlToko  *string `json:"url_toko"`
}

func (uc *TokoUC) GetByUserID(ctx context.Context, uid uint) (interface{}, error) {
	return uc.Tokos.GetByUserID(ctx, uid)
}

func (uc *TokoUC) UpdateByUserID(ctx context.Context, uid uint, in UpdateTokoReq) error {
	updates := map[string]interface{}{}
	if in.NamaToko != nil {
		updates["nama_toko"] = *in.NamaToko
	}
	if in.UrlToko != nil {
		updates["url_toko"] = *in.UrlToko
	}
	return uc.Tokos.UpdateByUserID(ctx, uid, updates)
}
