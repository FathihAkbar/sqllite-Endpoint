package service

import (
	"errors"
	"soal-sql-api/internal/model"
	"soal-sql-api/internal/repository"

	"gorm.io/gorm"
)

type BranchService interface {
	GetAll() ([]model.Branch, error)
	GetByCode(code string) (*model.Branch, error)
}

type branchService struct {
	repo repository.BranchRepository
}

func NewBranchService(repo repository.BranchRepository) BranchService {
	return &branchService{repo: repo}
}

func (s *branchService) GetAll() ([]model.Branch, error) {
	return s.repo.FindAll()
}

func (s *branchService) GetByCode(code string) (*model.Branch, error) {
	data, err := s.repo.FindByCode(code)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return data, err
}