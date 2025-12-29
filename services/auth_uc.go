package services

import (
	"context"
	"fmt"
	"time"

	"project/models"
	jwtpkg "project/pkg/jwt"
	"project/repository"

	"golang.org/x/crypto/bcrypt"
)

type AuthUC struct {
	Users  repository.UserRepo
	Tokos  repository.TokoRepo
	Secret string
}

type RegisterReq struct {
	Nama     string `json:"nama"`
	Email    string `json:"email"`
	Notelp   string `json:"notelp"`
	Password string `json:"password"`
}
type AuthResp struct {
	Token string `json:"token"`
}

func (uc *AuthUC) Register(ctx context.Context, in RegisterReq) (AuthResp, error) {
	if err := uc.Users.CheckUnique(ctx, in.Email, in.Notelp); err != nil {
		return AuthResp{}, err
	}
	hashed, _ := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	user := &models.User{
		Nama:      in.Nama,
		Email:     in.Email,
		Notelp:    in.Notelp,
		KataSandi: string(hashed),
	}
	if err := uc.Users.Create(ctx, user); err != nil {
		return AuthResp{}, err
	}
	toko := &models.Toko{
		UserID:   user.ID,
		NamaToko: fmt.Sprintf("Toko %s", in.Nama),
		UrlToko:  fmt.Sprintf("toko-%d", user.ID),
	}
	if err := uc.Tokos.Create(ctx, toko); err != nil {
		return AuthResp{}, err
	}
	token, _ := jwtpkg.IssueToken(uc.Secret, user.ID, user.IsAdmin, user.Email, 48*time.Hour)
	return AuthResp{Token: token}, nil
}

type LoginReq struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

func (uc *AuthUC) Login(ctx context.Context, in LoginReq) (AuthResp, error) {
	u, err := uc.Users.FindByEmailOrPhone(ctx, in.Identifier)
	if err != nil {
		return AuthResp{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.KataSandi), []byte(in.Password)) != nil {
		return AuthResp{}, fiberErrUnauthorized()
	}
	token, _ := jwtpkg.IssueToken(uc.Secret, u.ID, u.IsAdmin, u.Email, 48*time.Hour)
	return AuthResp{Token: token}, nil
}
