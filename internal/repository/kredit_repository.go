package repository

import (
	"soal-sql-api/internal/model"

	"gorm.io/gorm"
)

type KreditRepository interface {
	FindAll() ([]model.Kredit, error)
	FindByNoKontrak(noKontrak string) (*model.Kredit, error)
	FindByCIF(cif string) ([]model.Kredit, error)
	Create(m *model.Kredit) error
	Update(m *model.Kredit) error
	Delete(noKontrak string) error
}

type kreditRepository struct {
	db *gorm.DB
}

func NewKreditRepository(db *gorm.DB) KreditRepository {
	return &kreditRepository{db: db}
}

func (r *kreditRepository) FindAll() ([]model.Kredit, error) {
	out := make([]model.Kredit, 0)
	err := r.db.Find(&out).Error
	return out, err
}

func (r *kreditRepository) FindByNoKontrak(noKontrak string) (*model.Kredit, error) {
	var m model.Kredit
	err := r.db.Where("no_kontrak = ?", noKontrak).First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *kreditRepository) FindByCIF(cif string) ([]model.Kredit, error) {
	out := make([]model.Kredit, 0)
	err := r.db.Where("cif = ?", cif).Find(&out).Error
	return out, err
}

func (r *kreditRepository) Create(m *model.Kredit) error {
	return r.db.Create(m).Error
}

func (r *kreditRepository) Update(m *model.Kredit) error {
	return r.db.Save(m).Error
}

func (r *kreditRepository) Delete(noKontrak string) error {
	return r.db.Where("no_kontrak = ?", noKontrak).Delete(&model.Kredit{}).Error
}