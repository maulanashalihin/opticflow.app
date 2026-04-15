package services

import (
	"database/sql"
	"time"

	"github.com/Masterminds/squirrel"
)

// SubscriptionService handles subscription and trial logic
type SubscriptionService struct {
	masterDB *sql.DB
}

// NewSubscriptionService creates a new subscription service
func NewSubscriptionService(masterDB *sql.DB) *SubscriptionService {
	return &SubscriptionService{masterDB: masterDB}
}

// GetTrialDaysRemaining calculates days remaining in trial
func (s *SubscriptionService) GetTrialDaysRemaining(tenantID int64) int {
	var trialEndsAt sql.NullTime
	err := s.masterDB.QueryRow(
		"SELECT trial_ends_at FROM tenants WHERE id = ?",
		tenantID,
	).Scan(&trialEndsAt)

	if err != nil || !trialEndsAt.Valid {
		return 0
	}

	remaining := time.Until(trialEndsAt.Time).Hours() / 24
	if remaining < 0 {
		return 0
	}
	return int(remaining)
}

// StartTrial initializes a 14-day trial for a tenant
func (s *SubscriptionService) StartTrial(tenantID int64) error {
	now := time.Now()
	trialEndsAt := now.AddDate(0, 0, 14) // 14 days trial

	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)

	query, args, err := psql.
		Update("tenants").
		Set("trial_starts_at", now).
		Set("trial_ends_at", trialEndsAt).
		Set("plan", "trial").
		Set("updated_at", now).
		Where(squirrel.Eq{"id": tenantID}).
		ToSql()

	if err != nil {
		return err
	}

	_, err = s.masterDB.Exec(query, args...)
	return err
}

// IsViewOnly checks if tenant is in view-only mode (trial expired, no subscription)
func (s *SubscriptionService) IsViewOnly(tenantID int64) (bool, error) {
	var trialEndsAt sql.NullTime
	var trialStartsAt sql.NullTime
	var subscriptionStatus string

	err := s.masterDB.QueryRow(
		"SELECT trial_ends_at, trial_starts_at, subscription_status FROM tenants WHERE id = ?",
		tenantID,
	).Scan(&trialEndsAt, &trialStartsAt, &subscriptionStatus)

	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	// If subscription is active, not view-only
	if subscriptionStatus == "active" {
		return false, nil
	}

	// Check if trial is active
	if trialStartsAt.Valid && trialEndsAt.Valid {
		now := time.Now()
		if now.After(trialStartsAt.Time) && now.Before(trialEndsAt.Time) {
			return false, nil
		}
	}

	// No active subscription and trial expired/inactive
	return true, nil
}

// GetTrialInfo returns complete trial information for a tenant
func (s *SubscriptionService) GetTrialInfo(tenantID int64) (*TrialInfo, error) {
	var trialStartsAt sql.NullTime
	var trialEndsAt sql.NullTime
	var plan string
	var subscriptionStatus string

	err := s.masterDB.QueryRow(
		"SELECT trial_starts_at, trial_ends_at, plan, subscription_status FROM tenants WHERE id = ?",
		tenantID,
	).Scan(&trialStartsAt, &trialEndsAt, &plan, &subscriptionStatus)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	info := &TrialInfo{
		Plan:               plan,
		SubscriptionStatus: subscriptionStatus,
	}

	if trialStartsAt.Valid {
		info.TrialStartsAt = &trialStartsAt.Time
	}

	if trialEndsAt.Valid {
		info.TrialEndsAt = &trialEndsAt.Time
		info.DaysRemaining = int(time.Until(trialEndsAt.Time).Hours() / 24)
		if info.DaysRemaining < 0 {
			info.DaysRemaining = 0
		}
	}

	return info, nil
}

// ActivateSubscription activates a paid subscription for a tenant
func (s *SubscriptionService) ActivateSubscription(tenantID int64, plan string) error {
	now := time.Now()

	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)

	query, args, err := psql.
		Update("tenants").
		Set("plan", plan).
		Set("subscription_status", "active").
		Set("updated_at", now).
		Where(squirrel.Eq{"id": tenantID}).
		ToSql()

	if err != nil {
		return err
	}

	_, err = s.masterDB.Exec(query, args...)
	return err
}

// TrialInfo contains trial and subscription information
type TrialInfo struct {
	TrialStartsAt      *time.Time `json:"trial_starts_at,omitempty"`
	TrialEndsAt        *time.Time `json:"trial_ends_at,omitempty"`
	DaysRemaining      int        `json:"days_remaining"`
	Plan               string     `json:"plan"`
	SubscriptionStatus string     `json:"subscription_status"`
}
