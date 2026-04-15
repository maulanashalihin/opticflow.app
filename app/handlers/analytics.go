package handlers

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/services"
)

type AnalyticsHandler struct {
	analyticsService *services.AnalyticsService
}

func NewAnalyticsHandler(analyticsService *services.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{
		analyticsService: analyticsService,
	}
}

func (h *AnalyticsHandler) GetDashboardMetrics(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	metrics, err := h.analyticsService.GetDashboardMetrics(slug)
	if err != nil {
		log.Printf("[Analytics] Error getting dashboard metrics: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to load dashboard metrics",
		})
	}

	return c.JSON(metrics)
}

func (h *AnalyticsHandler) GetSalesTrend(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	days := c.Query("days", "7")
	daysInt, err := strconv.Atoi(days)
	if err != nil || daysInt < 1 || daysInt > 90 {
		daysInt = 7
	}

	trend, err := h.analyticsService.GetSalesTrend(slug, daysInt)
	if err != nil {
		log.Printf("[Analytics] Error getting sales trend: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to load sales trend",
		})
	}

	return c.JSON(trend)
}

func (h *AnalyticsHandler) GetTopProducts(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	limit := c.Query("limit", "5")
	limitInt, err := strconv.Atoi(limit)
	if err != nil || limitInt < 1 || limitInt > 20 {
		limitInt = 5
	}

	products, err := h.analyticsService.GetTopProducts(slug, limitInt)
	if err != nil {
		log.Printf("[Analytics] Error getting top products: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to load top products",
		})
	}

	return c.JSON(products)
}

func (h *AnalyticsHandler) GetCustomerRepeatRate(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	rate, err := h.analyticsService.GetCustomerRepeatRate(slug)
	if err != nil {
		log.Printf("[Analytics] Error getting customer repeat rate: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to load customer repeat rate",
		})
	}

	return c.JSON(rate)
}
