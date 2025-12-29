package models

import (
	"time"

	"github.com/shopspring/decimal"
)

type User struct {
	ID           uint `gorm:"primaryKey"`
	Nama         string
	KataSandi    string
	Notelp       string `gorm:"uniqueIndex"`
	TanggalLahir *time.Time
	JenisKelamin string
	Tentang      string `gorm:"type:text"`
	Pekerjaan    string
	Email        string `gorm:"uniqueIndex"`
	IDProvinsi   string
	IDKota       string
	IsAdmin      bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Toko         Toko `gorm:"constraint:OnDelete:CASCADE;"`
}

type Toko struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint `gorm:"index"`
	NamaToko  string
	UrlToko   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Category struct {
	ID           uint `gorm:"primaryKey"`
	NamaCategory string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Produk struct {
	ID            uint `gorm:"primaryKey"`
	NamaProduk    string
	Slug          string          `gorm:"index"`
	HargaReseller decimal.Decimal `gorm:"type:decimal(12,2)"`
	HargaKonsumen decimal.Decimal `gorm:"type:decimal(12,2)"`
	Stok          int
	Deskripsi     string `gorm:"type:text"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	TokoID        uint `gorm:"index"`
	CategoryID    uint `gorm:"index"`
	Foto          []FotoProduk
}

type FotoProduk struct {
	ID        uint `gorm:"primaryKey"`
	ProdukID  uint `gorm:"index"`
	URL       string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type LogProduk struct {
	ID            uint `gorm:"primaryKey"`
	ProdukID      uint
	NamaProduk    string
	Slug          string
	HargaReseller decimal.Decimal `gorm:"type:decimal(12,2)"`
	HargaKonsumen decimal.Decimal `gorm:"type:decimal(12,2)"`
	Deskripsi     string          `gorm:"type:text"`
	TokoID        uint
	CategoryID    uint
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Alamat struct {
	ID           uint `gorm:"primaryKey"`
	UserID       uint `gorm:"index"`
	JudulAlamat  string
	NamaPenerima string
	NoTelp       string
	DetailAlamat string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Trx struct {
	ID                 uint `gorm:"primaryKey"`
	UserID             uint `gorm:"index"`
	AlamatPengirimanID uint
	HargaTotal         decimal.Decimal `gorm:"type:decimal(12,2)"`
	KodeInvoice        string          `gorm:"index"`
	MethodBayar        string
	Status             string `gorm:"default:'pending'"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Detail             []DetailTrx
}

type DetailTrx struct {
	ID          uint `gorm:"primaryKey"`
	TrxID       uint `gorm:"index"`
	LogProdukID uint
	TokoID      uint
	Kuantitas   int
	HargaTotal  decimal.Decimal `gorm:"type:decimal(12,2)"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
