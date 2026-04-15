package handlers

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

type PatientHandler struct {
	patientService *services.PatientService
	inertiaService *services.InertiaService
	store          *session.Store
}

func NewPatientHandler(patientService *services.PatientService, inertiaService *services.InertiaService, store *session.Store) *PatientHandler {
	return &PatientHandler{
		patientService: patientService,
		inertiaService: inertiaService,
		store:          store,
	}
}

func (h *PatientHandler) getTenantSlug(c *fiber.Ctx) (string, error) {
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

func (h *PatientHandler) ListPatients(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Redirect("/onboarding")
	}

	if err := h.patientService.EnsureCustomerSchema(slug); err != nil {
		log.Printf("[Patient] Warning: failed to ensure customer schema: %v\n", err)
	}

	search := c.Query("search", "")

	var patients []models.PatientListItem
	if search != "" {
		patients, err = h.patientService.SearchPatients(slug, search)
	} else {
		patients, err = h.patientService.ListPatients(slug, 100, 0)
	}

	if err != nil {
		log.Printf("[Patient] Error listing patients: %v\n", err)
		patients = []models.PatientListItem{}
	}

	if patients == nil {
		patients = []models.PatientListItem{}
	}

	return h.inertiaService.Render(c, "app/Patients", fiber.Map{
		"patients": patients,
		"search":   search,
	})
}

func (h *PatientHandler) GetPatient(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
		return c.Redirect("/onboarding")
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Redirect("/onboarding")
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid patient ID"})
	}

	detail, err := h.patientService.GetPatientWithHistory(slug, id)
	if err != nil {
		log.Printf("[Patient] Error getting patient: %v\n", err)
		return c.Redirect("/app/patients")
	}

	return h.inertiaService.Render(c, "app/PatientDetail", fiber.Map{
		"patient":       detail.Patient,
		"prescriptions": detail.Prescriptions,
	})
}

func (h *PatientHandler) CreatePatient(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	if err := h.patientService.EnsureCustomerSchema(slug); err != nil {
		log.Printf("[Patient] Warning: failed to ensure customer schema: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to initialize database"})
	}

	var req models.CreatePatientRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Name is required"})
	}

	patient, err := h.patientService.CreatePatient(slug, req)
	if err != nil {
		log.Printf("[Patient] Error creating patient: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create patient"})
	}

	return c.Redirect("/app/patients/" + strconv.FormatInt(patient.ID, 10))
}

func (h *PatientHandler) UpdatePatient(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid patient ID"})
	}

	var req models.UpdatePatientRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	patient, err := h.patientService.UpdatePatient(slug, id, req)
	if err != nil {
		log.Printf("[Patient] Error updating patient: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update patient"})
	}

	return c.JSON(fiber.Map{"success": true, "patient": patient})
}

func (h *PatientHandler) CreatePrescription(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid patient ID"})
	}

	var req models.CreatePrescriptionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	_, err = h.patientService.CreatePrescription(slug, id, req)
	if err != nil {
		log.Printf("[Patient] Error creating prescription: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create prescription"})
	}

	return c.Redirect("/app/patients/" + strconv.FormatInt(id, 10))
}
