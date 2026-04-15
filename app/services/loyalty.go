package services

import (
	"fmt"

	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/repositories"
)

type LoyaltyService struct {
	tenantDBMgr *TenantDBManager
}

func NewLoyaltyService(tenantDBMgr *TenantDBManager) *LoyaltyService {
	return &LoyaltyService{
		tenantDBMgr: tenantDBMgr,
	}
}

func (s *LoyaltyService) getRepo(tenantSlug string) (*repositories.LoyaltyRepository, error) {
	db, err := s.tenantDBMgr.GetDB(tenantSlug)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant DB: %w", err)
	}
	return repositories.NewLoyaltyRepository(db), nil
}

func (s *LoyaltyService) GetAccountByCustomerID(tenantSlug string, customerID int64) (*models.LoyaltyAccount, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetAccountByCustomerID(customerID)
}

func (s *LoyaltyService) GetAccountWithCustomer(tenantSlug string, customerID int64) (*models.LoyaltyAccountWithCustomer, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetAccountWithCustomer(customerID)
}

// GetOrCreateAccount retrieves or creates a loyalty account for a customer
func (s *LoyaltyService) GetOrCreateAccount(tenantSlug string, customerID int64) (*models.LoyaltyAccount, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}

	account, err := repo.GetAccountByCustomerID(customerID)
	if err == nil {
		return account, nil
	}

	if err != repositories.ErrLoyaltyAccountNotFound {
		return nil, err
	}

	account = &models.LoyaltyAccount{
		CustomerID: customerID,
		Points:     0,
		Tier:       models.LoyaltyTierSilver,
	}

	if createErr := repo.CreateAccount(account); createErr != nil {
		return nil, createErr
	}

	return account, nil
}

func (s *LoyaltyService) AccruePoints(tenantSlug string, customerID int64, orderID int64, orderTotal int64) error {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return err
	}

	account, err := repo.GetAccountByCustomerID(customerID)
	if err != nil {
		if err == repositories.ErrLoyaltyAccountNotFound {
			account = &models.LoyaltyAccount{
				CustomerID: customerID,
				Points:     0,
				Tier:       models.LoyaltyTierSilver,
			}
			if createErr := repo.CreateAccount(account); createErr != nil {
				return createErr
			}
		} else {
			return err
		}
	}

	points := models.CalculatePointsForAmount(orderTotal)
	if points <= 0 {
		return nil
	}

	newPoints := account.Points + points
	newTier := models.CalculateTierFromPoints(newPoints)

	refType := "order"
	tx := &models.LoyaltyTransaction{
		LoyaltyAccountID: account.ID,
		TransactionType:  models.LoyaltyTransactionAccrual,
		Points:           points,
		BalanceAfter:     newPoints,
		ReferenceType:    &refType,
		ReferenceID:      &orderID,
		Notes:            fmt.Sprintf("Points earned from order #%d", orderID),
	}

	if createErr := repo.CreateTransaction(tx); createErr != nil {
		return createErr
	}

	if updateErr := repo.UpdatePointsAndTier(customerID, newPoints, newTier); updateErr != nil {
		return updateErr
	}

	return nil
}

func (s *LoyaltyService) RedeemPoints(tenantSlug string, customerID int64, pointsToRedeem int) (int64, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return 0, err
	}

	account, err := repo.GetAccountByCustomerID(customerID)
	if err != nil {
		return 0, err
	}

	if account.Points < pointsToRedeem {
		return 0, fmt.Errorf("insufficient points: has %d, needs %d", account.Points, pointsToRedeem)
	}

	if pointsToRedeem < 100 {
		return 0, fmt.Errorf("minimum redemption is 100 points")
	}

	newPoints := account.Points - pointsToRedeem
	newTier := models.CalculateTierFromPoints(newPoints)
	discountValue := models.CalculateRedemptionValue(pointsToRedeem)

	refType := "manual_redemption"
	tx := &models.LoyaltyTransaction{
		LoyaltyAccountID: account.ID,
		TransactionType:  models.LoyaltyTransactionRedemption,
		Points:           -pointsToRedeem,
		BalanceAfter:     newPoints,
		ReferenceType:    &refType,
		Notes:            fmt.Sprintf("Redeemed %d points for Rp %d discount", pointsToRedeem, discountValue),
	}

	if createErr := repo.CreateTransaction(tx); createErr != nil {
		return 0, createErr
	}

	if updateErr := repo.UpdatePointsAndTier(customerID, newPoints, newTier); updateErr != nil {
		return 0, updateErr
	}

	return discountValue, nil
}

func (s *LoyaltyService) AdjustPoints(tenantSlug string, customerID int64, points int, notes string) error {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return err
	}

	account, err := repo.GetAccountByCustomerID(customerID)
	if err != nil {
		return err
	}

	newPoints := account.Points + points
	if newPoints < 0 {
		return fmt.Errorf("points cannot be negative")
	}

	newTier := models.CalculateTierFromPoints(newPoints)

	refType := "manual_adjustment"
	tx := &models.LoyaltyTransaction{
		LoyaltyAccountID: account.ID,
		TransactionType:  models.LoyaltyTransactionAdjustment,
		Points:           points,
		BalanceAfter:     newPoints,
		ReferenceType:    &refType,
		Notes:            notes,
	}

	if createErr := repo.CreateTransaction(tx); createErr != nil {
		return createErr
	}

	if updateErr := repo.UpdatePointsAndTier(customerID, newPoints, newTier); updateErr != nil {
		return updateErr
	}

	return nil
}

func (s *LoyaltyService) GetTransactions(tenantSlug string, accountID int64, limit int, offset int) ([]models.LoyaltyTransaction, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetTransactionsByAccountID(accountID, limit, offset)
}

func (s *LoyaltyService) GetAllAccounts(tenantSlug string, limit int, offset int, searchQuery string) ([]models.LoyaltyAccountWithCustomer, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return nil, err
	}
	return repo.GetAllAccounts(limit, offset, searchQuery)
}

func (s *LoyaltyService) CountAccounts(tenantSlug string) (int64, error) {
	repo, err := s.getRepo(tenantSlug)
	if err != nil {
		return 0, err
	}
	return repo.CountAccounts()
}

func (s *LoyaltyService) GetTierDiscountPercent(tenantSlug string, customerID int64) (int, error) {
	account, err := s.GetAccountByCustomerID(tenantSlug, customerID)
	if err != nil {
		if err == repositories.ErrLoyaltyAccountNotFound {
			return 0, nil
		}
		return 0, err
	}

	return account.Tier.GetDiscountPercent(), nil
}

func (s *LoyaltyService) CalculateTierDiscount(tenantSlug string, customerID int64, total int64) (int64, error) {
	discountPercent, err := s.GetTierDiscountPercent(tenantSlug, customerID)
	if err != nil {
		return 0, err
	}

	if discountPercent == 0 {
		return 0, nil
	}

	return total * int64(discountPercent) / 100, nil
}
