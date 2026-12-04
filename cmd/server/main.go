package main

import (
	"log"
	"soal-sql-api/internal/config"
	"soal-sql-api/internal/database"
	"soal-sql-api/internal/handler"
	"soal-sql-api/internal/repository"
	"soal-sql-api/internal/router"
	"soal-sql-api/internal/service"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg)

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	defer sqlDB.Close()

	// Repository
	nasabahRepo := repository.NewNasabahRepository(db)
	branchRepo := repository.NewBranchRepository(db)
	kreditRepo := repository.NewKreditRepository(db)
	productRepo := repository.NewProductRepository(db)

	// Service
	nasabahService := service.NewNasabahService(nasabahRepo)
	branchService := service.NewBranchService(branchRepo)
	kreditService := service.NewKreditService(kreditRepo)
	productService := service.NewProductService(productRepo)

	// Handler
	nasabahHandler := handler.NewNasabahHandler(nasabahService)
	branchHandler := handler.NewBranchHandler(branchService)
	kreditHandler := handler.NewKreditHandler(kreditService)
	productHandler := handler.NewProductHandler(productService)

	// Router
	r := router.Setup(nasabahHandler, branchHandler, kreditHandler, productHandler)

	log.Println("Server running on port", cfg.AppPort)
	r.Run(":" + cfg.AppPort)
}