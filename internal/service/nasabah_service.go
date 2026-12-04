package service

import (
	"errors"
	"soal-sql-api/internal/model"
	"soal-sql-api/internal/repository"

	"gorm.io/gorm"
)

type NasabahService interface {
	GetAll() ([]model.Nasabah, error)
	GetByCIF(cif string) (*model.Nasabah, error)
	Create(m *model.Nasabah) error
	Update(cif string, m *model.Nasabah) error
	Delete(cif string) error
}

type nasabahService struct {
	repo repository.NasabahRepository
}

func NewNasabahService(repo repository.NasabahRepository) NasabahService {
	return &nasabahService{repo: repo}
}

func (s *nasabahService) GetAll() ([]model.Nasabah, error) {
	return s.repo.FindAll()
}

func (s *nasabahService) GetByCIF(cif string) (*model.Nasabah, error) {
	data, err := s.repo.FindByCIF(cif)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return data, err
}

func (s *nasabahService) Create(m *model.Nasabah) error {
	return s.repo.Create(m)
}

func (s *nasabahService) Update(cif string, m *model.Nasabah) error {
	existing, err := s.repo.FindByCIF(cif)
	if err != nil {
		return err
	}
	if existing == nil {
		return gorm.ErrRecordNotFound
	}
	m.CIF = cif
	return s.repo.Update(m)
}

func (s *nasabahService) Delete(cif string) error {
	existing, err := s.repo.FindByCIF(cif)
	if err != nil {
		return err
	}
	if existing == nil {
		return gorm.ErrRecordNotFound
	}
	return s.repo.Delete(cif)
}