package services

import (
	"mediflow/backend/internal/models"
	"mediflow/backend/internal/repositories"
)

// BedService contains business logic for beds.
type BedService struct {
	repo *repositories.BedRepository
}

// NewBedService creates a new BedService.
func NewBedService(repo *repositories.BedRepository) *BedService {
	return &BedService{repo: repo}
}

// GetAllBeds retrieves all beds.
func (s *BedService) GetAllBeds() ([]models.Bed, error) {
	// More complex business logic could go here.
	// For now, it just passes the request to the repository.
	return s.repo.FindAll()
}