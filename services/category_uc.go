package services

import (
	"context"

	"project/models"
	"project/pkg/pagination"
	"project/repository"
)

type CategoryUC struct{ Repo repository.CategoryRepo }

type CreateCategoryReq struct {
	NamaCategory string `json:"nama_category"`
}
type UpdateCategoryReq struct {
	NamaCategory *string `json:"nama_category"`
}

func (uc *CategoryUC) Create(ctx context.Context, in CreateCategoryReq) error {
	return uc.Repo.Create(ctx, &models.Category{NamaCategory: in.NamaCategory})
}

func (uc *CategoryUC) List(ctx context.Context, page, limit int, q string) ([]models.Category, pagination.Meta, error) {
	items, total, err := uc.Repo.List(ctx, page, limit, q)
	return items, pagination.MetaFrom(total, page, limit), err
}

func (uc *CategoryUC) Update(ctx context.Context, id uint, in UpdateCategoryReq) error {
	updates := map[string]interface{}{}
	if in.NamaCategory != nil {
		updates["nama_category"] = *in.NamaCategory
	}
	return uc.Repo.Update(ctx, id, updates)
}

func (uc *CategoryUC) Delete(ctx context.Context, id uint) error {
	return uc.Repo.Delete(ctx, id)
}
