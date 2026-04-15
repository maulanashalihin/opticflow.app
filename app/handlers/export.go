package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/services"
)

type ExportHandler struct {
	exportService  *services.ExportService
	inertiaService *services.InertiaService
}

func NewExportHandler(exportService *services.ExportService, inertiaService *services.InertiaService) *ExportHandler {
	return &ExportHandler{
		exportService:  exportService,
		inertiaService: inertiaService,
	}
}

func (h *ExportHandler) ExportPatients(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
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

	searchQuery := c.Query("search", "")

	data, filename, err := h.exportService.ExportPatientsToExcel(slug, searchQuery)
	if err != nil {
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to export patients",
		})
	}

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return c.Send(data)
}

func (h *ExportHandler) ExportOrders(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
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

	paymentStatus := c.Query("status", "")
	searchQuery := c.Query("q", "")

	data, filename, err := h.exportService.ExportOrdersToExcel(slug, paymentStatus, searchQuery)
	if err != nil {
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to export orders",
		})
	}

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return c.Send(data)
}

func (h *ExportHandler) ExportFrames(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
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

	data, filename, err := h.exportService.ExportFramesToExcel(slug)
	if err != nil {
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to export frames",
		})
	}

	c.Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return c.Send(data)
}

func (h *ExportHandler) ExportPrescription(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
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
			"error": "Invalid prescription ID",
		})
	}

	html, err := h.exportService.GeneratePrescriptionHTML(slug, int64(id))
	if err != nil {
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to generate prescription",
		})
	}

	c.Set("Content-Type", "text/html")
	c.Set("X-Prescription-ID", c.Params("id"))
	return c.SendString(html)
}
