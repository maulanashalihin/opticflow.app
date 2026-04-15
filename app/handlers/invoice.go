package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/services"
)

type InvoiceHandler struct {
	invoiceService *services.InvoiceService
	inertiaService *services.InertiaService
}

func NewInvoiceHandler(invoiceService *services.InvoiceService, inertiaService *services.InertiaService) *InvoiceHandler {
	return &InvoiceHandler{
		invoiceService: invoiceService,
		inertiaService: inertiaService,
	}
}

func (h *InvoiceHandler) DownloadInvoice(c *fiber.Ctx) error {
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

	data, err := h.invoiceService.GetInvoiceData(slug, int64(id))
	if err != nil {
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to load invoice data",
		})
	}

	html, err := h.invoiceService.GenerateInvoiceHTML(data)
	if err != nil {
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to generate invoice",
		})
	}

	c.Set("Content-Type", "text/html")
	c.Set("X-Invoice-Number", data.Order.InvoiceNo)
	return c.SendString(html)
}

func (h *InvoiceHandler) PrintReceipt(c *fiber.Ctx) error {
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

	data, err := h.invoiceService.GetInvoiceData(slug, int64(id))
	if err != nil {
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to load receipt data",
		})
	}

	html, err := h.invoiceService.GenerateReceiptHTML(data)
	if err != nil {
		return h.inertiaService.Render(c, "Errors/ServerError", fiber.Map{
			"error": "Failed to generate receipt",
		})
	}

	c.Set("Content-Type", "text/html")
	c.Set("X-Invoice-Number", data.Order.InvoiceNo)
	return c.SendString(html)
}
