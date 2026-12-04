package repository

import (
	"soal-sql-api/internal/model"

	"gorm.io/gorm"
)

type ProductRepository interface {
	FindAll() ([]model.Product, error)
	FindByCode(code string) (*model.Product, error)
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) FindAll() ([]model.Product, error) {
	out := make([]model.Product, 0)
	err := r.db.Find(&out).Error
	return out, err
}

func (r *productRepository) FindByCode(code string) (*model.Product, error) {
	var m model.Product
	err := r.db.Where("product_code = ?", code).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}