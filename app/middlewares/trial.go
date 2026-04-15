package middlewares

import (
	"database/sql"
	"time"

	"github.com/gofiber/fiber/v2"
)

// TrialMiddleware checks trial status and subscription for tenants
type TrialMiddleware struct {
	masterDB *sql.DB
}

// NewTrialMiddleware creates a new trial middleware
func NewTrialMiddleware(masterDB *sql.DB) *TrialMiddleware {
	return &TrialMiddleware{masterDB: masterDB}
}

// CheckTrial checks if tenant trial has expired and sets view_only flag
func (m *TrialMiddleware) CheckTrial() fiber.Handler {
	return func(c *fiber.Ctx) error {
		tenantID, ok := c.Locals("tenant_id").(int64)
		if !ok || tenantID == 0 {
			// No tenant context, skip trial check
			c.Locals("view_only", false)
			return c.Next()
		}

		// Query tenant trial_ends_at and subscription status
		var trialEndsAt sql.NullTime
		var trialStartsAt sql.NullTime
		var subscriptionStatus string
		err := m.masterDB.QueryRow(
			"SELECT trial_ends_at, trial_starts_at, subscription_status FROM tenants WHERE id = ?",
			tenantID,
		).Scan(&trialEndsAt, &trialStartsAt, &subscriptionStatus)

		if err != nil {
			// If no trial data, assume active (not view-only)
			c.Locals("view_only", false)
			return c.Next()
		}

		// Check if trial expired and no active subscription
		isViewOnly := false
		trialActive := false

		// Check if trial is active
		if trialStartsAt.Valid && trialEndsAt.Valid {
			now := time.Now()
			if now.After(trialStartsAt.Time) && now.Before(trialEndsAt.Time) {
				trialActive = true
			}
		}

		// Determine view-only mode
		if subscriptionStatus != "active" && !trialActive {
			isViewOnly = true
		}

		c.Locals("view_only", isViewOnly)
		c.Locals("trial_active", trialActive)

		if trialEndsAt.Valid {
			c.Locals("trial_ends_at", trialEndsAt.Time)
		}

		return c.Next()
	}
}

// GetTrialStatus returns trial status info from context
func GetTrialStatus(c *fiber.Ctx) (viewOnly bool, trialActive bool, trialEndsAt *time.Time) {
	viewOnly = false
	if v := c.Locals("view_only"); v != nil {
		if val, ok := v.(bool); ok {
			viewOnly = val
		}
	}

	trialActive = false
	if v := c.Locals("trial_active"); v != nil {
		if val, ok := v.(bool); ok {
			trialActive = val
		}
	}

	if v := c.Locals("trial_ends_at"); v != nil {
		if val, ok := v.(time.Time); ok {
			trialEndsAt = &val
		}
	}

	return
}
