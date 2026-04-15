package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

type AlertHandler struct {
	alertService   *services.AlertService
	inertiaService *services.InertiaService
	store          *session.Store
}

func NewAlertHandler(alertService *services.AlertService, inertiaService *services.InertiaService, store *session.Store) *AlertHandler {
	return &AlertHandler{
		alertService:   alertService,
		inertiaService: inertiaService,
		store:          store,
	}
}

func (h *AlertHandler) getTenantSlug(c *fiber.Ctx) (string, error) {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
		return "", fiber.NewError(fiber.StatusBadRequest, "Tenant not found")
	}
	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return "", fiber.NewError(fiber.StatusBadRequest, "Tenant not found")
	}
	return slug, nil
}

func (h *AlertHandler) StockAlertsPage(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Redirect("/onboarding")
	}

	filterType := c.Query("type", "all")

	alerts, err := h.alertService.GetLowStockAlerts(slug, filterType)
	if err != nil {
		alerts = []models.StockAlert{}
	}

	if alerts == nil {
		alerts = []models.StockAlert{}
	}

	return h.inertiaService.Render(c, "app/StockAlerts", fiber.Map{
		"alerts":     alerts,
		"filterType": filterType,
	})
}

func (h *AlertHandler) GetAlertCount(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	count, err := h.alertService.GetAlertCount(slug)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get alert count"})
	}

	return c.JSON(fiber.Map{"count": count})
}
