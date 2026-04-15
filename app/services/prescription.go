package services

import (
	"fmt"
	"math"
	"strconv"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

type PrescriptionService struct {
	tenantDBMgr *TenantDBManager
}

func NewPrescriptionService(tenantDBMgr *TenantDBManager) *PrescriptionService {
	return &PrescriptionService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *PrescriptionService) getRepo(tenantSlug string) (*repositories.PrescriptionRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewPrescriptionRepository(db), nil
}

// GetPrescriptionHistory retrieves all prescriptions for a customer
func (s *PrescriptionService) GetPrescriptionHistory(tenantSlug string, customerID int64) ([]models.Prescription, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetPrescriptionHistory(customerID)
}

// GetSignificantChanges filters prescriptions to only those with significant changes.
// A change is considered significant if any sphere (SPH) value differs by more than 0.5.
func (s *PrescriptionService) GetSignificantChanges(prescriptions []models.Prescription) []models.Prescription {
	if len(prescriptions) == 0 {
		return []models.Prescription{}
	}

	var significant []models.Prescription
	significant = append(significant, prescriptions[0])

	for i := 1; i < len(prescriptions); i++ {
		if s.hasSignificantDelta(prescriptions[i-1], prescriptions[i]) {
			significant = append(significant, prescriptions[i])
		}
	}

	return significant
}

// hasSignificantDelta checks if any sphere value differs by more than 0.5 between two prescriptions
func (s *PrescriptionService) hasSignificantDelta(prev, curr models.Prescription) bool {
	// Check SPH OD (right eye sphere)
	if s.sphereDelta(prev.SPHOD, curr.SPHOD) {
		return true
	}

	// Check SPH OS (left eye sphere)
	if s.sphereDelta(prev.SPHOS, curr.SPHOS) {
		return true
	}

	return false
}

// sphereDelta returns true if the absolute difference between two sphere values is > 0.5
func (s *PrescriptionService) sphereDelta(prev, curr string) bool {
	prevVal, err := strconv.ParseFloat(prev, 64)
	if err != nil {
		return false
	}

	currVal, err := strconv.ParseFloat(curr, 64)
	if err != nil {
		return false
	}

	delta := math.Abs(currVal - prevVal)
	return delta > 0.5
}
