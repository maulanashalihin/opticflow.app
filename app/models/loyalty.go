package models

import "time"

// LoyaltyTier represents the customer's loyalty tier
type LoyaltyTier string

const (
	LoyaltyTierSilver   LoyaltyTier = "silver"   // 0-4,999 points (no discount)
	LoyaltyTierGold     LoyaltyTier = "gold"     // 5,000-14,999 points (5% discount)
	LoyaltyTierPlatinum LoyaltyTier = "platinum" // 15,000+ points (10% discount)
)

// LoyaltyTierConfig holds the configuration for loyalty tiers
type LoyaltyTierConfig struct {
	MinPoints       int `json:"min_points"`
	MaxPoints       int `json:"max_points"`
	DiscountPercent int `json:"discount_percent"`
}

// GetLoyaltyTierConfig returns the configuration for all tiers
func GetLoyaltyTierConfig() map[LoyaltyTier]LoyaltyTierConfig {
	return map[LoyaltyTier]LoyaltyTierConfig{
		LoyaltyTierSilver:   {MinPoints: 0, MaxPoints: 4999, DiscountPercent: 0},
		LoyaltyTierGold:     {MinPoints: 5000, MaxPoints: 14999, DiscountPercent: 5},
		LoyaltyTierPlatinum: {MinPoints: 15000, MaxPoints: -1, DiscountPercent: 10}, // -1 = no max
	}
}

// CalculateTierFromPoints determines the tier based on points
func CalculateTierFromPoints(points int) LoyaltyTier {
	if points >= 15000 {
		return LoyaltyTierPlatinum
	} else if points >= 5000 {
		return LoyaltyTierGold
	}
	return LoyaltyTierSilver
}

// GetDiscountPercent returns the discount percentage for a tier
func (t LoyaltyTier) GetDiscountPercent() int {
	config := GetLoyaltyTierConfig()
	if cfg, ok := config[t]; ok {
		return cfg.DiscountPercent
	}
	return 0
}

// LoyaltyAccount represents a customer's loyalty account
type LoyaltyAccount struct {
	ID         int64       `json:"id"`
	CustomerID int64       `json:"customer_id"`
	BranchID   int64       `json:"branch_id"`
	Points     int         `json:"points"`
	Tier       LoyaltyTier `json:"tier"`
	ExpiresAt  *time.Time  `json:"expires_at,omitempty"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

// LoyaltyTransactionType represents the type of loyalty transaction
type LoyaltyTransactionType string

const (
	LoyaltyTransactionAccrual    LoyaltyTransactionType = "accrual"    // Points earned from purchase
	LoyaltyTransactionRedemption LoyaltyTransactionType = "redemption" // Points used for discount
	LoyaltyTransactionAdjustment LoyaltyTransactionType = "adjustment" // Manual adjustment
	LoyaltyTransactionExpiry     LoyaltyTransactionType = "expiry"     // Points expired
)

// LoyaltyTransaction represents a points transaction
type LoyaltyTransaction struct {
	ID               int64                  `json:"id"`
	LoyaltyAccountID int64                  `json:"loyalty_account_id"`
	TransactionType  LoyaltyTransactionType `json:"transaction_type"`
	Points           int                    `json:"points"` // positive for accrual, negative for redemption
	BalanceAfter     int                    `json:"balance_after"`
	ReferenceType    *string                `json:"reference_type,omitempty"` // order, manual_adjustment
	ReferenceID      *int64                 `json:"reference_id,omitempty"`   // order_id for accrual
	Notes            string                 `json:"notes"`
	CreatedAt        time.Time              `json:"created_at"`
}

// LoyaltyTransactionDTO is used for creating transactions
type LoyaltyTransactionDTO struct {
	TransactionType LoyaltyTransactionType `json:"transaction_type"`
	Points          int                    `json:"points"`
	ReferenceType   *string                `json:"reference_type,omitempty"`
	ReferenceID     *int64                 `json:"reference_id,omitempty"`
	Notes           string                 `json:"notes"`
}

// LoyaltyAccountWithCustomer represents a loyalty account with customer details
type LoyaltyAccountWithCustomer struct {
	LoyaltyAccount
	CustomerName  string `json:"customer_name"`
	CustomerPhone string `json:"customer_phone"`
	CustomerEmail string `json:"customer_email"`
}

// CalculatePointsForAmount calculates points for a given purchase amount
// Rule: 1 point per Rp 10,000 spent
func CalculatePointsForAmount(amount int64) int {
	return int(amount / 10000)
}

// CalculateRedemptionValue calculates the discount value for points redemption
// Rule: 100 points = Rp 10,000 discount
func CalculateRedemptionValue(points int) int64 {
	return int64(points / 100 * 10000)
}
