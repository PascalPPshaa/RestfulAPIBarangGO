package services

import (
	"RestfulAPIBarang/models"
	"RestfulAPIBarang/repositories"
	"RestfulAPIBarang/validators"
)

type BarangService interface {
	GetAll() ([]models.Barang, error)
	GetByID(id string) (*models.Barang, error)
	Create(barang models.Barang) error
	Update(id string, barang models.Barang) error
	Delete(id string) error
}

type barangService struct {
	repo repositories.BarangRepository
}

func NewBarangService(repo repositories.BarangRepository) BarangService {
	return &barangService{repo: repo}
}

func (s *barangService) GetAll() ([]models.Barang, error) {
	return s.repo.GetAll()
}

func (s *barangService) GetByID(id string) (*models.Barang, error) {
	return s.repo.GetByID(id)
}

func (s *barangService) Create(barang models.Barang) error {
	if err := validators.ValidateBarang(barang); err != nil {
		return err
	}
	return s.repo.Create(barang)
}

func (s *barangService) Update(id string, barang models.Barang) error {
	if err := validators.ValidateBarang(barang); err != nil {
		return err
	}
	return s.repo.Update(id, barang)
}

func (s *barangService) Delete(id string) error {
	return s.repo.Delete(id)
}
