package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/services"
)

type LabHandler struct {
	labService     *services.LabService
	inertiaService *services.InertiaService
}

func NewLabHandler(labService *services.LabService, inertiaService *services.InertiaService) *LabHandler {
	return &LabHandler{
		labService:     labService,
		inertiaService: inertiaService,
	}
}

func (h *LabHandler) LabTrackingPage(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return h.inertiaService.Render(c, "Errors/NotFound", fiber.Map{
			"error": "Tenant not found",
		})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return h.inertiaService.Render(c, "Errors/NotFound", fiber.Map{
			"error": "Tenant not found",
		})
	}

	statusFilter := c.Query("status", "all")
	searchQuery := c.Query("q", "")

	orders, err := h.labService.GetLabOrders(slug, statusFilter, searchQuery)
	if err != nil {
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to load lab orders",
		})
	}

	return h.inertiaService.Render(c, "app/LabTracking", fiber.Map{
		"orders":        orders,
		"status_filter": statusFilter,
		"search_query":  searchQuery,
	})
}

func (h *LabHandler) LabOrderDetail(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return h.inertiaService.Render(c, "Errors/NotFound", fiber.Map{
			"error": "Tenant not found",
		})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return h.inertiaService.Render(c, "Errors/NotFound", fiber.Map{
			"error": "Tenant not found",
		})
	}

	id, err := c.ParamsInt("id")
	if err != nil {
		return h.inertiaService.Render(c, "Errors/NotFound", fiber.Map{
			"error": "Invalid order ID",
		})
	}

	order, err := h.labService.GetLabOrderDetail(slug, int64(id))
	if err != nil {
		return h.inertiaService.Render(c, "Errors/NotFound", fiber.Map{
			"error": "Order not found",
		})
	}

	return h.inertiaService.Render(c, "app/LabOrderDetail", fiber.Map{
		"order": order,
	})
}

func (h *LabHandler) AdvanceLabStatus(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Tenant not found",
		})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Tenant not found",
		})
	}

	var req struct {
		OrderID int64  `json:"order_id"`
		Action  string `json:"action"`
		Status  string `json:"status"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Invalid request body",
		})
	}

	if req.OrderID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Order ID is required",
		})
	}

	var newStatus string
	if req.Action == "set" {
		validStatuses := map[string]bool{
			"pending":       true,
			"in_progress":   true,
			"quality_check": true,
			"ready":         true,
		}
		if !validStatuses[req.Status] {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": "Invalid status. Must be: pending, in_progress, quality_check, or ready",
			})
		}
		newStatus = req.Status
	} else {
		var err error
		newStatus, err = h.labService.AdvanceLabStatus(slug, req.OrderID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"message": err.Error(),
			})
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Lab status updated successfully",
		"status":  newStatus,
	})
}

func (h *LabHandler) GetLabOrders(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Tenant not found",
		})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"success": false,
			"message": "Tenant not found",
		})
	}

	statusFilter := c.Query("status", "all")
	searchQuery := c.Query("q", "")

	orders, err := h.labService.GetLabOrders(slug, statusFilter, searchQuery)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"success": false,
			"message": "Failed to fetch lab orders",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    orders,
	})
}
