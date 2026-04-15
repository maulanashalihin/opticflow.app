package handlers

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/services"
)

type PrescriptionHandler struct {
	prescriptionService *services.PrescriptionService
}

func NewPrescriptionHandler(prescriptionService *services.PrescriptionService) *PrescriptionHandler {
	return &PrescriptionHandler{
		prescriptionService: prescriptionService,
	}
}

// GetPrescriptionHistory returns JSON list of prescriptions for a customer
// GET /app/api/patients/:id/prescriptions
func (h *PrescriptionHandler) GetPrescriptionHistory(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	customerID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid customer ID"})
	}

	prescriptions, err := h.prescriptionService.GetPrescriptionHistory(slug, customerID)
	if err != nil {
		log.Printf("[Prescription] Error getting prescription history: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to get prescription history"})
	}

	if prescriptions == nil {
		prescriptions = []models.Prescription{}
	}

	// Get significant changes (delta > 0.5)
	significantChanges := h.prescriptionService.GetSignificantChanges(prescriptions)

	// Build response with change markers
	type PrescriptionResponse struct {
		models.Prescription
		HasSignificantChange bool `json:"has_significant_change"`
	}

	response := make([]PrescriptionResponse, len(prescriptions))
	significantMap := make(map[int64]bool)
	for _, p := range significantChanges {
		significantMap[p.ID] = true
	}

	for i, p := range prescriptions {
		response[i] = PrescriptionResponse{
			Prescription:         p,
			HasSignificantChange: significantMap[p.ID],
		}
	}

	return c.JSON(response)
}
