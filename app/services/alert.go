package services

import (
	"fmt"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

const (
	DefaultFrameThreshold = 5
	DefaultLensThreshold  = 10
)

type AlertService struct {
	tenantDBMgr *TenantDBManager
}

func NewAlertService(tenantDBMgr *TenantDBManager) *AlertService {
	return &AlertService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *AlertService) getAlertRepo(tenantSlug string) (*repositories.AlertRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewAlertRepository(db), nil
}

func (s *AlertService) GetLowStockAlerts(tenantSlug string, filterType string) ([]models.StockAlert, error) {
	repo, err := s.getAlertRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	var alerts []models.StockAlert

	if filterType == "" || filterType == "all" || filterType == "frames" {
		frameAlerts, err := repo.GetLowStockFrames(DefaultFrameThreshold)
		if err != nil {
			return nil, fmt.Errorf("failed to get low stock frames: %w", err)
		}
		alerts = append(alerts, frameAlerts...)
	}

	if filterType == "" || filterType == "all" || filterType == "lenses" {
		lensAlerts, err := repo.GetLowStockLenses(DefaultLensThreshold)
		if err != nil {
			return nil, fmt.Errorf("failed to get low stock lenses: %w", err)
		}
		alerts = append(alerts, lensAlerts...)
	}

	for i := range alerts {
		if alerts[i].Stock == 0 {
			alerts[i].Status = "critical"
		} else {
			alerts[i].Status = "low"
		}

		if alerts[i].Type == "frame" {
			alerts[i].Threshold = DefaultFrameThreshold
		} else {
			alerts[i].Threshold = DefaultLensThreshold
		}
	}

	return alerts, nil
}

func (s *AlertService) GetAlertCount(tenantSlug string) (int64, error) {
	repo, err := s.getAlertRepo(tenantSlug)
	if err != nil {
		return 0, err
	}

	return repo.GetLowStockCount(DefaultFrameThreshold, DefaultLensThreshold)
}
