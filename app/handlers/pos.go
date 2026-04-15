package handlers

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/middlewares"
	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

type POSHandler struct {
	orderService   *services.OrderService
	inertiaService *services.InertiaService
	store          *session.Store
}

func NewPOSHandler(orderService *services.OrderService, inertiaService *services.InertiaService, store *session.Store) *POSHandler {
	return &POSHandler{
		orderService:   orderService,
		inertiaService: inertiaService,
		store:          store,
	}
}

func (h *POSHandler) Index(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
		return c.Redirect("/onboarding")
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Redirect("/onboarding")
	}

	if err := h.orderService.EnsureTenantSchema(slug); err != nil {
		log.Printf("[POS] Warning: failed to ensure tenant schema: %v\n", err)
	}

	invoiceNo, err := h.orderService.GetNextInvoiceNumber(slug)
	if err != nil {
		log.Printf("[POS] Warning: failed to get next invoice number: %v\n", err)
		invoiceNo = "INV-000001"
	}

	userID := c.Locals("user_id")
	userName := "Kasir"
	if userID != nil {
		if name := c.Locals("user_name"); name != nil {
			if n, ok := name.(string); ok && n != "" {
				userName = n
			}
		}
	}

	viewOnly, _, trialDaysRemaining := middlewares.GetTrialStatus(c)

	return h.inertiaService.Render(c, "app/Pos", fiber.Map{
		"nextInvoice":          invoiceNo,
		"user_name":            userName,
		"view_only":            viewOnly,
		"trial_days_remaining": trialDaysRemaining,
	})
}

func (h *POSHandler) CreateOrder(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	var req models.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	orderID, err := h.orderService.CreateOrder(slug, req)
	if err != nil {
		log.Printf("[POS] Error creating order: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create order",
		})
	}

	return c.Redirect("/app/orders/" + strconv.FormatInt(orderID, 10))
}

func (h *POSHandler) SearchCustomers(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.JSON([]models.CustomerSearchResult{})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.JSON([]models.CustomerSearchResult{})
	}

	query := c.Query("q", "")
	if query == "" {
		return c.JSON([]models.CustomerSearchResult{})
	}

	results, err := h.orderService.SearchCustomers(slug, query)
	if err != nil {
		log.Printf("[POS] Error searching customers: %v\n", err)
		return c.JSON([]models.CustomerSearchResult{})
	}

	if results == nil {
		results = []models.CustomerSearchResult{}
	}

	return c.JSON(results)
}

func (h *POSHandler) SearchProducts(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.JSON([]models.ProductSearchResult{})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.JSON([]models.ProductSearchResult{})
	}

	query := c.Query("q", "")
	if query == "" {
		return c.JSON([]models.ProductSearchResult{})
	}

	results, err := h.orderService.SearchProducts(slug, query)
	if err != nil {
		log.Printf("[POS] Error searching products: %v\n", err)
		return c.JSON([]models.ProductSearchResult{})
	}

	if results == nil {
		results = []models.ProductSearchResult{}
	}

	return c.JSON(results)
}

func (h *POSHandler) OrdersPage(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
		return c.Redirect("/onboarding")
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Redirect("/onboarding")
	}

	paymentStatus := c.Query("status", "all")
	searchQuery := c.Query("q", "")

	orders, err := h.orderService.GetOrders(slug, paymentStatus, searchQuery)
	if err != nil {
		log.Printf("[POS] Error loading orders: %v\n", err)
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to load orders",
		})
	}

	return h.inertiaService.Render(c, "app/Orders", fiber.Map{
		"orders":        orders,
		"status_filter": paymentStatus,
		"search_query":  searchQuery,
	})
}
