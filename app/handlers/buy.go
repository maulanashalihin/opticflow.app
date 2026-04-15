package handlers

import (
	"database/sql"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

// BuyHandler handles pricing and payment flow
type BuyHandler struct {
	sessionStore        *session.Store
	inertiaService      *services.InertiaService
	subscriptionService *services.SubscriptionService
	masterDB            *sql.DB
}

// NewBuyHandler creates a new buy handler
func NewBuyHandler(
	sessionStore *session.Store,
	inertiaService *services.InertiaService,
	subscriptionService *services.SubscriptionService,
	masterDB *sql.DB,
) *BuyHandler {
	return &BuyHandler{
		sessionStore:        sessionStore,
		inertiaService:      inertiaService,
		subscriptionService: subscriptionService,
		masterDB:            masterDB,
	}
}

// ShowBuyPage renders the pricing/buy page
func (h *BuyHandler) ShowBuyPage(c *fiber.Ctx) error {
	// Get user info from session
	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Redirect("/login")
	}

	userID := sess.Get("user_id")
	if userID == nil {
		return c.Redirect("/login")
	}

	// Get tenant info for this user
	var tenantID int64
	var tenantSlug string
	err = h.masterDB.QueryRow(
		"SELECT t.id, t.slug FROM tenants t JOIN tenant_users tu ON tu.tenant_id = t.id WHERE tu.user_id = ? LIMIT 1",
		userID,
	).Scan(&tenantID, &tenantSlug)

	if err != nil {
		// User doesn't have a tenant yet, redirect to onboarding
		return c.Redirect("/onboarding")
	}

	// Get trial info
	trialInfo, _ := h.subscriptionService.GetTrialInfo(tenantID)

	return h.inertiaService.Render(c, "buy/BuyPage", fiber.Map{
		"title":       "Pilih Paket - OpticFlow",
		"trial_info":  trialInfo,
		"tenant_slug": tenantSlug,
	})
}

// StartTrial starts a 14-day trial for the current user's tenant
func (h *BuyHandler) StartTrial(c *fiber.Ctx) error {
	// Get user info from session
	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	userID := sess.Get("user_id")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Get tenant ID for this user
	var tenantID int64
	err = h.masterDB.QueryRow(
		"SELECT tenant_id FROM users WHERE id = ?",
		userID,
	).Scan(&tenantID)

	if err != nil || tenantID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No tenant found",
		})
	}

	// Start the trial
	if err := h.subscriptionService.StartTrial(tenantID); err != nil {
		log.Printf("[Buy] Error starting trial: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to start trial",
		})
	}

	log.Printf("[Buy] Trial started for tenant %d\n", tenantID)

	// Redirect to tenant dashboard
	return c.Redirect("/pos")
}

// ConfirmPayment handles manual payment confirmation
func (h *BuyHandler) ConfirmPayment(c *fiber.Ctx) error {
	// Get user info from session
	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	userID := sess.Get("user_id")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Parse request
	var req struct {
		Plan           string `json:"plan"`
		PaymentMethod  string `json:"payment_method"`
		AccountName    string `json:"account_name"`
		TransferAmount int    `json:"transfer_amount"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate required fields
	if req.Plan == "" || req.PaymentMethod == "" || req.AccountName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "All fields are required",
		})
	}

	// For now, just log the payment confirmation (manual process)
	log.Printf("[Buy] Payment confirmation received: user=%v, plan=%s, method=%s, account=%s, amount=%d\n",
		userID, req.Plan, req.PaymentMethod, req.AccountName, req.TransferAmount)

	// TODO: Store payment confirmation in database
	// TODO: Send notification to admin

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Konfirmasi pembayaran diterima. Tim kami akan memverifikasi dalam 1x24 jam.",
	})
}

// GetTrialStatus returns current trial status for the user's tenant
func (h *BuyHandler) GetTrialStatus(c *fiber.Ctx) error {
	// Get user info from session
	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	userID := sess.Get("user_id")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Get tenant ID for this user
	var tenantID int64
	err = h.masterDB.QueryRow(
		"SELECT tenant_id FROM users WHERE id = ?",
		userID,
	).Scan(&tenantID)

	if err != nil || tenantID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "No tenant found",
		})
	}

	// Get trial info
	trialInfo, err := h.subscriptionService.GetTrialInfo(tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to get trial info",
		})
	}

	isViewOnly, _ := h.subscriptionService.IsViewOnly(tenantID)

	return c.JSON(fiber.Map{
		"trial_info": trialInfo,
		"view_only":  isViewOnly,
	})
}
