package services

import (
	"errors"
	"fmt"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

type LabService struct {
	tenantDBMgr *TenantDBManager
}

func NewLabService(tenantDBMgr *TenantDBManager) *LabService {
	return &LabService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *LabService) getRepo(tenantSlug string) (*repositories.LabRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewLabRepository(db), nil
}

func (s *LabService) GetLabOrders(tenantSlug string, statusFilter, searchQuery string) ([]models.LabOrderDTO, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetLabOrders(statusFilter, searchQuery)
}

func (s *LabService) GetLabOrderDetail(tenantSlug string, orderID int64) (*models.LabOrderDetailDTO, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetLabOrderDetail(orderID)
}

func (s *LabService) AdvanceLabStatus(tenantSlug string, orderID int64) (string, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return "", err
	}

	order, err := repo.GetLabOrderDetail(orderID)
	if err != nil {
		return "", errors.New("order not found")
	}

	currentStatus := order.LabStatus
	nextStatus := getNextLabStatus(currentStatus)

	if nextStatus == "" {
		return "", errors.New("order already at final status")
	}

	if err := repo.UpdateLabStatus(orderID, nextStatus); err != nil {
		return "", fmt.Errorf("failed to update lab status: %w", err)
	}

	return nextStatus, nil
}

func (s *LabService) SetLabStatus(tenantSlug string, orderID int64, status string) error {
	validStatuses := map[string]bool{
		"pending":       true,
		"in_progress":   true,
		"quality_check": true,
		"ready":         true,
	}

	if !validStatuses[status] {
		return errors.New("invalid status")
	}

	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return err
	}

	return repo.UpdateLabStatus(orderID, status)
}

func getNextLabStatus(current string) string {
	statusOrder := []string{"pending", "in_progress", "quality_check", "ready"}

	for i, status := range statusOrder {
		if status == current {
			if i < len(statusOrder)-1 {
				return statusOrder[i+1]
			}
			return ""
		}
	}
	return "pending"
}
