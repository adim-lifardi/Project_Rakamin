package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"project/config"
	"project/handler"
	"project/middleware"
	"project/models"
	"project/repository"
	"project/services"
	"project/storage"
)

func main() {
	cfg := config.Load()
	db := setupDB(cfg)
	repos := repository.NewRepos(db)
	fileStorage := storage.NewFileStorage(cfg.UploadDir)

	authUC := &services.AuthUC{Users: repos.Users, Tokos: repos.Tokos, Secret: cfg.JWTSecret}
	userUC := &services.UserUc{Users: repos.Users}
	tokoUC := &services.TokoUC{Tokos: repos.Tokos}
	alamatUC := &services.AlamatUC{Repo: repos.Alamats}
	categoryUC := &services.CategoryUC{Repo: repos.Cats}
	produkUC := &services.ProdukUC{Repo: repos.Produks}
	trxUC := &services.TrxUC{DB: repos.DB, Alamats: repos.Alamats, Produks: repos.Produks, Logs: repos.Logs, Trxes: repos.Trxes}

	authH := &handler.AuthHandler{UC: authUC}
	userH := &handler.UserHandler{UC: userUC}
	tokoH := &handler.TokoHandler{UC: tokoUC}
	alamatH := &handler.AlamatHandler{UC: alamatUC, Repo: repos.Alamats}
	categoryH := &handler.CategoryHandler{UC: categoryUC}
	produkH := &handler.ProdukHandler{UC: produkUC, Storage: fileStorage}
	trxH := &handler.TrxHandler{UC: trxUC}

	app := fiber.New(fiber.Config{BodyLimit: 20 * 1024 * 1024})

	// Auth
	app.Post("/auth/register", authH.Register)
	app.Post("/auth/login", authH.Login)

	// Protected routes
	auth := app.Group("", middleware.AuthRequired(cfg.JWTSecret))

	// User
	auth.Get("/users/me", userH.GetMe)
	auth.Put("/users/me", userH.UpdateMe)

	// Toko
	auth.Get("/toko/me", tokoH.GetMyStore)
	auth.Put("/toko/me", tokoH.UpdateMyStore)

	// Alamat
	auth.Get("/alamat", alamatH.List)
	auth.Post("/alamat", alamatH.Create)
	auth.Put("/alamat/:id", alamatH.Update)
	auth.Delete("/alamat/:id", alamatH.Delete)

	// Category admin-only
	cat := auth.Group("/categories", middleware.AdminOnly())
	cat.Get("", categoryH.List)
	cat.Post("", categoryH.Create)
	cat.Put("/:id", categoryH.Update)
	cat.Delete("/:id", categoryH.Delete)

	// Produk
	auth.Get("/produk", produkH.List)
	auth.Get("/produk/:id", produkH.Get)
	auth.Post("/produk", produkH.Create)
	auth.Put("/produk/:id", produkH.Update)
	auth.Delete("/produk/:id", produkH.Delete)
	auth.Post("/produk/:id/foto", produkH.UploadFoto)

	// Transaksi
	auth.Get("/trx", trxH.List)
	auth.Get("/trx/:id", trxH.Get)
	auth.Post("/trx", trxH.Checkout)

	log.Fatal(app.Listen(":" + cfg.Port))
}

func setupDB(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBName)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	if err := db.AutoMigrate(
		&models.User{}, &models.Toko{}, &models.Category{},
		&models.Produk{}, &models.FotoProduk{},
		&models.Alamat{}, &models.LogProduk{},
		&models.Trx{}, &models.DetailTrx{},
	); err != nil {
		log.Fatal(err)
	}

	// Ensure upload dir exists
	_ = os.MkdirAll(cfg.UploadDir, 0755)

	return db
}
