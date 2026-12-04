package service

import (
	"errors"
	"soal-sql-api/internal/model"
	"soal-sql-api/internal/repository"

	"gorm.io/gorm"
)

type ProductService interface {
	GetAll() ([]model.Product, error)
	GetByCode(code string) (*model.Product, error)
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) GetAll() ([]model.Product, error) {
	return s.repo.FindAll()
}

func (s *productService) GetByCode(code string) (*model.Product, error) {
	data, err := s.repo.FindByCode(code)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return data, err
}