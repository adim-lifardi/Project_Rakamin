package services

import (
	"context"
	"fmt"
	"time"

	"project/models"
	"project/pkg/pagination"
	"project/repository"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type TrxUC struct {
	DB      *gorm.DB
	Alamats repository.AlamatRepo
	Produks repository.ProdukRepo
	Logs    repository.LogProdukRepo
	Trxes   repository.TrxRepo
}

type CheckoutItem struct {
	ProdukID uint `json:"produk_id"`
	Qty      int  `json:"qty"`
}
type CheckoutReq struct {
	AlamatPengirimanID uint           `json:"alamat_pengiriman"`
	MethodBayar        string         `json:"method_bayar"`
	Items              []CheckoutItem `json:"items"`
}

func genInvoice() string {
	return fmt.Sprintf("INV-%d", time.Now().UnixNano())
}

func (uc *TrxUC) Checkout(ctx context.Context, uid uint, in CheckoutReq) (*models.Trx, error) {
	own, err := uc.Alamats.Owns(ctx, in.AlamatPengirimanID, uid)
	if err != nil {
		return nil, err
	}
	if !own {
		return nil, fiberErrForbidden()
	}

	var trx models.Trx
	err = uc.DB.Transaction(func(tx *gorm.DB) error {
		total := decimal.NewFromInt(0)
		var details []models.DetailTrx

		for _, it := range in.Items {
			p, err := uc.Produks.GetForUpdate(ctx, tx, it.ProdukID)
			if err != nil {
				return err
			}
			if p.Stok < it.Qty {
				return fiberErrBadRequest()
			}
			lp := models.LogProduk{
				ProdukID:      p.ID,
				NamaProduk:    p.NamaProduk,
				Slug:          p.Slug,
				HargaReseller: p.HargaReseller,
				HargaKonsumen: p.HargaKonsumen,
				Deskripsi:     p.Deskripsi,
				TokoID:        p.TokoID,
				CategoryID:    p.CategoryID,
			}
			logID, err := uc.Logs.Create(ctx, tx, lp)
			if err != nil {
				return err
			}

			line := p.HargaKonsumen.Mul(decimal.NewFromInt(int64(it.Qty)))
			total = total.Add(line)
			details = append(details, models.DetailTrx{
				LogProdukID: logID, TokoID: p.TokoID, Kuantitas: it.Qty, HargaTotal: line,
			})

			if err := uc.Produks.UpdateStock(ctx, tx, p.ID, p.Stok-it.Qty); err != nil {
				return err
			}
		}

		trx = models.Trx{
			UserID:             uid,
			AlamatPengirimanID: in.AlamatPengirimanID,
			HargaTotal:         total,
			KodeInvoice:        genInvoice(),
			MethodBayar:        in.MethodBayar,
			Status:             "pending",
		}
		if err := uc.Trxes.Create(ctx, tx, &trx); err != nil {
			return err
		}
		for i := range details {
			details[i].TrxID = trx.ID
			if err := uc.Trxes.AddDetail(ctx, tx, &details[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &trx, nil
}

func (uc *TrxUC) ListByUser(ctx context.Context, uid uint, page, limit int, status string) ([]models.Trx, pagination.Meta, error) {
	items, total, err := uc.Trxes.ListByUser(ctx, uid, page, limit, status)
	return items, pagination.MetaFrom(total, page, limit), err
}

func (uc *TrxUC) GetOwned(ctx context.Context, uid, id uint) (*models.Trx, error) {
	return uc.Trxes.GetOwned(ctx, uid, id)
}
