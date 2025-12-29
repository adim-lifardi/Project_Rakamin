package services

import (
	"context"
	"project/repository"
)

type UserUc struct{ Users repository.UserRepo }

type UpdateUserReq struct {
	Nama         *string `json:"nama"`
	Email        *string `json:"email"`
	Notelp       *string `json:"notelp"`
	TanggalLahir *string `json:"tanggal_lahir"`
	JenisKelamin *string `json:"jenis_kelamin"`
	Tentang      *string `json:"tentang"`
	Pekerjaan    *string `json:"pekerjaan"`
	IDProvinsi   *string `json:"id_provinsi"`
	IDKota       *string `json:"id_kota"`
}

func (uc *UserUc) GetMe(ctx context.Context, uid uint) (interface{}, error) {
	return uc.Users.GetByID(ctx, uid)
}

func (uc *UserUc) UpdateMe(ctx context.Context, uid uint, in UpdateUserReq) error {
	updates := map[string]interface{}{}
	if in.Nama != nil {
		updates["nama"] = *in.Nama
	}
	if in.Email != nil {
		exists, err := uc.Users.ExistsEmailOther(ctx, uid, *in.Email)
		if err != nil {
			return err
		}
		if exists {
			return fiberErrConflict()
		}
		updates["email"] = *in.Email
	}
	if in.Notelp != nil {
		exists, err := uc.Users.ExistsPhoneOther(ctx, uid, *in.Notelp)
		if err != nil {
			return err
		}
		if exists {
			return fiberErrConflict()
		}
		updates["notelp"] = *in.Notelp
	}
	if in.TanggalLahir != nil {
		updates["tanggal_lahir"] = *in.TanggalLahir
	}
	if in.JenisKelamin != nil {
		updates["jenis_kelamin"] = *in.JenisKelamin
	}
	if in.Tentang != nil {
		updates["tentang"] = *in.Tentang
	}
	if in.Pekerjaan != nil {
		updates["pekerjaan"] = *in.Pekerjaan
	}
	if in.IDProvinsi != nil {
		updates["id_provinsi"] = *in.IDProvinsi
	}
	if in.IDKota != nil {
		updates["id_kota"] = *in.IDKota
	}
	return uc.Users.Update(ctx, uid, updates)
}
