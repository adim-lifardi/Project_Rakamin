package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"project/models"
)

type userRepo struct{ db *gorm.DB }

func (r *userRepo) Create(ctx context.Context, u *models.User) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *userRepo) CheckUnique(ctx context.Context, email, phone string) error {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.User{}).
		Where("email = ? OR notelp = ?", email, phone).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return fiberErrConflict()
	}
	return nil
}

func (r *userRepo) FindByEmailOrPhone(ctx context.Context, ident string) (*models.User, error) {
	var u models.User
	err := r.db.WithContext(ctx).Where("email = ? OR notelp = ?", ident, ident).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiberErrUnauthorized()
	}
	return &u, err
}

func (r *userRepo) GetByID(ctx context.Context, id uint) (*models.User, error) {
	var u models.User
	err := r.db.WithContext(ctx).First(&u, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiberErrNotFound()
	}
	return &u, err
}

func (r *userRepo) ExistsEmailOther(ctx context.Context, id uint, email string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.User{}).
		Where("email = ? AND id <> ?", email, id).Count(&count).Error
	return count > 0, err
}

func (r *userRepo) ExistsPhoneOther(ctx context.Context, id uint, phone string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.User{}).
		Where("notelp = ? AND id <> ?", phone, id).Count(&count).Error
	return count > 0, err
}

func (r *userRepo) Update(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", id).Updates(updates).Error
}

// helpers mapping to fiber errors
func fiberErrConflict() error     { return fiberErr(409) }
func fiberErrUnauthorized() error { return fiberErr(401) }
func fiberErrNotFound() error     { return fiberErr(404) }

type fiberError struct{ code int }

func (e fiberError) Error() string { return "fiber error" }
func fiberErr(code int) error      { return fiberError{code: code} }
