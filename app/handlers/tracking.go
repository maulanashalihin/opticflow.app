package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/services"
)

type TrackingHandler struct {
	trackingService *services.TrackingService
	inertiaService  *services.InertiaService
}

func NewTrackingHandler(trackingService *services.TrackingService, inertiaService *services.InertiaService) *TrackingHandler {
	return &TrackingHandler{
		trackingService: trackingService,
		inertiaService:  inertiaService,
	}
}

func (h *TrackingHandler) OrderTracking(c *fiber.Ctx) error {
	invoiceNo := c.Params("invoice_no")
	if invoiceNo == "" {
		return h.inertiaService.Render(c, "Errors/NotFound", fiber.Map{
			"error": "Invoice number is required",
		})
	}

	order, err := h.trackingService.GetOrderByInvoiceNo(invoiceNo)
	if err != nil {
		return h.inertiaService.Render(c, "Errors/NotFound", fiber.Map{
			"error": "Order not found",
		})
	}

	return h.inertiaService.Render(c, "public/OrderTracking", fiber.Map{
		"order": order,
	})
}
