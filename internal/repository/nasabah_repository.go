package repository

import (
	"soal-sql-api/internal/model"

	"gorm.io/gorm"
)

type NasabahRepository interface {
	FindAll() ([]model.Nasabah, error)
	FindByCIF(cif string) (*model.Nasabah, error)
	Create(m *model.Nasabah) error
	Update(m *model.Nasabah) error
	Delete(cif string) error
}

type nasabahRepository struct {
	db *gorm.DB
}

func NewNasabahRepository(db *gorm.DB) NasabahRepository {
	return &nasabahRepository{db: db}
}

func (r *nasabahRepository) FindAll() ([]model.Nasabah, error) {
	out := make([]model.Nasabah, 0)
	err := r.db.Find(&out).Error
	return out, err
}

func (r *nasabahRepository) FindByCIF(cif string) (*model.Nasabah, error) {
	var m model.Nasabah
	err := r.db.Where("cif = ?", cif).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *nasabahRepository) Create(m *model.Nasabah) error {
	return r.db.Create(m).Error
}

func (r *nasabahRepository) Update(m *model.Nasabah) error {
	return r.db.Save(m).Error
}

func (r *nasabahRepository) Delete(cif string) error {
	return r.db.Where("cif = ?", cif).Delete(&model.Nasabah{}).Error
}