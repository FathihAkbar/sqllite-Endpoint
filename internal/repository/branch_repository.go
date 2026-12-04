package repository

import (
	"soal-sql-api/internal/model"

	"gorm.io/gorm"
)

type BranchRepository interface {
	FindAll() ([]model.Branch, error)
	FindByCode(code string) (*model.Branch, error)
}

type branchRepository struct {
	db *gorm.DB
}

func NewBranchRepository(db *gorm.DB) BranchRepository {
	return &branchRepository{db: db}
}

func (r *branchRepository) FindAll() ([]model.Branch, error) {
	out := make([]model.Branch, 0)
	err := r.db.Find(&out).Error
	return out, err
}

func (r *branchRepository) FindByCode(code string) (*model.Branch, error) {
	var m model.Branch
	err := r.db.Where("sub_branch_code = ?", code).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}