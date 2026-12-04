package router

import (
	"soal-sql-api/internal/handler"

	"github.com/gin-gonic/gin"
)

func Setup(
	nasabahHandler *handler.NasabahHandler,
	branchHandler *handler.BranchHandler,
	kreditHandler *handler.KreditHandler,
	productHandler *handler.ProductHandler,
) *gin.Engine {
	r := gin.Default()

	v1 := r.Group("/api/v1")

	// Nasabah
	nasabah := v1.Group("/nasabah")
	{
		nasabah.GET("", nasabahHandler.GetAll)
		nasabah.GET("/:cif", nasabahHandler.GetByCIF)
		nasabah.POST("", nasabahHandler.Create)
		nasabah.PUT("/:cif", nasabahHandler.Update)
		nasabah.DELETE("/:cif", nasabahHandler.Delete)
	}

	// Branch
	branch := v1.Group("/branch")
	{
		branch.GET("", branchHandler.GetAll)
		branch.GET("/:code", branchHandler.GetByCode)
	}

	// Kredit
	kredit := v1.Group("/kredit")
	{
		kredit.GET("", kreditHandler.GetAll)
		kredit.GET("/kontrak/:no_kontrak", kreditHandler.GetByNoKontrak)
		kredit.GET("/cif/:cif", kreditHandler.GetByCIF)
		kredit.POST("", kreditHandler.Create)
		kredit.PUT("/:no_kontrak", kreditHandler.Update)
		kredit.DELETE("/:no_kontrak", kreditHandler.Delete)
	}

	// Product
	product := v1.Group("/product")
	{
		product.GET("", productHandler.GetAll)
		product.GET("/:code", productHandler.GetByCode)
	}

	return r
}