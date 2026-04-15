package handlers

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

type LoyaltyHandler struct {
	loyaltyService *services.LoyaltyService
	inertiaService *services.InertiaService
	store          *session.Store
}

func NewLoyaltyHandler(loyaltyService *services.LoyaltyService, inertiaService *services.InertiaService, store *session.Store) *LoyaltyHandler {
	return &LoyaltyHandler{
		loyaltyService: loyaltyService,
		inertiaService: inertiaService,
		store:          store,
	}
}

func (h *LoyaltyHandler) ListAccounts(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
		return c.Redirect("/onboarding")
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Redirect("/onboarding")
	}

	search := c.Query("search", "")
	limit := 100
	offset := 0

	accounts, err := h.loyaltyService.GetAllAccounts(slug, limit, offset, search)
	if err != nil {
		log.Printf("[Loyalty] Error listing accounts: %v\n", err)
		accounts = []models.LoyaltyAccountWithCustomer{}
	}

	if accounts == nil {
		accounts = []models.LoyaltyAccountWithCustomer{}
	}

	count, _ := h.loyaltyService.CountAccounts(slug)

	return h.inertiaService.Render(c, "app/Loyalty", fiber.Map{
		"accounts": accounts,
		"search":   search,
		"count":    count,
	})
}

func (h *LoyaltyHandler) GetAccount(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
		return c.Redirect("/onboarding")
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Redirect("/onboarding")
	}

	customerID, err := strconv.ParseInt(c.Params("customer_id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid customer ID"})
	}

	account, err := h.loyaltyService.GetAccountWithCustomer(slug, customerID)
	if err != nil {
		log.Printf("[Loyalty] Error getting account: %v\n", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Loyalty account not found"})
	}

	transactions, err := h.loyaltyService.GetTransactions(slug, account.ID, 50, 0)
	if err != nil {
		log.Printf("[Loyalty] Error getting transactions: %v\n", err)
		transactions = []models.LoyaltyTransaction{}
	}

	if transactions == nil {
		transactions = []models.LoyaltyTransaction{}
	}

	return c.JSON(fiber.Map{
		"account":      account,
		"transactions": transactions,
	})
}

func (h *LoyaltyHandler) AdjustPoints(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	customerID, err := strconv.ParseInt(c.Params("customer_id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid customer ID"})
	}

	var req struct {
		Points int    `json:"points"`
		Notes  string `json:"notes"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Points == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Points adjustment must be non-zero"})
	}

	if err := h.loyaltyService.AdjustPoints(slug, customerID, req.Points, req.Notes); err != nil {
		log.Printf("[Loyalty] Error adjusting points: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *LoyaltyHandler) RedeemPoints(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	customerID, err := strconv.ParseInt(c.Params("customer_id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid customer ID"})
	}

	var req struct {
		Points int `json:"points"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	discountValue, err := h.loyaltyService.RedeemPoints(slug, customerID, req.Points)
	if err != nil {
		log.Printf("[Loyalty] Error redeeming points: %v\n", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success":        true,
		"discount_value": discountValue,
	})
}

func (h *LoyaltyHandler) GetTierDiscount(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.JSON(fiber.Map{"discount_percent": 0, "discount_amount": 0})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.JSON(fiber.Map{"discount_percent": 0, "discount_amount": 0})
	}

	customerID, err := strconv.ParseInt(c.Query("customer_id"), 10, 64)
	if err != nil {
		return c.JSON(fiber.Map{"discount_percent": 0, "discount_amount": 0})
	}

	total, err := strconv.ParseInt(c.Query("total"), 10, 64)
	if err != nil {
		total = 0
	}

	discountPercent, err := h.loyaltyService.GetTierDiscountPercent(slug, customerID)
	if err != nil {
		log.Printf("[Loyalty] Error getting tier discount: %v\n", err)
		discountPercent = 0
	}

	discountAmount, _ := h.loyaltyService.CalculateTierDiscount(slug, customerID, total)

	tier := ""
	if account, err := h.loyaltyService.GetAccountByCustomerID(slug, customerID); err == nil && account != nil {
		tier = string(account.Tier)
	}

	return c.JSON(fiber.Map{
		"discount_percent": discountPercent,
		"discount_amount":  discountAmount,
		"tier":             tier,
	})
}
