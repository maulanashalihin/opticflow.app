package services

import (
	"fmt"

	"github.com/maulanashalihin/laju-go/app/repositories"
)

type AnalyticsService struct {
	tenantDBMgr *TenantDBManager
}

func NewAnalyticsService(tenantDBMgr *TenantDBManager) *AnalyticsService {
	return &AnalyticsService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *AnalyticsService) getRepo(tenantSlug string) (*repositories.AnalyticsRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewAnalyticsRepository(db), nil
}

func (s *AnalyticsService) GetDashboardMetrics(tenantSlug string) (*repositories.DashboardMetrics, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetDashboardMetrics()
}

func (s *AnalyticsService) GetSalesTrend(tenantSlug string, days int) ([]repositories.SalesTrendItem, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetSalesTrend(days)
}

func (s *AnalyticsService) GetTopProducts(tenantSlug string, limit int) ([]repositories.TopProduct, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetTopProducts(limit)
}

func (s *AnalyticsService) GetCustomerRepeatRate(tenantSlug string) (*repositories.CustomerRepeatRate, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetCustomerRepeatRate()
}
