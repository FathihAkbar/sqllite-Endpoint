package service

import (
	"errors"
	"soal-sql-api/internal/model"
	"soal-sql-api/internal/repository"

	"gorm.io/gorm"
)

type KreditService interface {
	GetAll() ([]model.Kredit, error)
	GetByNoKontrak(noKontrak string) (*model.Kredit, error)
	GetByCIF(cif string) ([]model.Kredit, error)
	Create(m *model.Kredit) error
	Update(noKontrak string, m *model.Kredit) error
	Delete(noKontrak string) error
}

type kreditService struct {
	repo repository.KreditRepository
}

func NewKreditService(repo repository.KreditRepository) KreditService {
	return &kreditService{repo: repo}
}

func (s *kreditService) GetAll() ([]model.Kredit, error) {
	return s.repo.FindAll()
}

func (s *kreditService) GetByNoKontrak(noKontrak string) (*model.Kredit, error) {
	data, err := s.repo.FindByNoKontrak(noKontrak)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return data, err
}

func (s *kreditService) GetByCIF(cif string) ([]model.Kredit, error) {
	return s.repo.FindByCIF(cif)
}

func (s *kreditService) Create(m *model.Kredit) error {
	return s.repo.Create(m)
}

func (s *kreditService) Update(noKontrak string, m *model.Kredit) error {
	existing, err := s.repo.FindByNoKontrak(noKontrak)
	if err != nil {
		return err
	}
	if existing == nil {
		return gorm.ErrRecordNotFound
	}
	m.NoKontrak = noKontrak
	return s.repo.Update(m)
}

func (s *kreditService) Delete(noKontrak string) error {
	existing, err := s.repo.FindByNoKontrak(noKontrak)
	if err != nil {
		return err
	}
	if existing == nil {
		return gorm.ErrRecordNotFound
	}
	return s.repo.Delete(noKontrak)
}