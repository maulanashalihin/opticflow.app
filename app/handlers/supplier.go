package handlers

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

type SupplierHandler struct {
	supplierService *services.SupplierService
	inertiaService  *services.InertiaService
	store           *session.Store
}

func NewSupplierHandler(supplierService *services.SupplierService, inertiaService *services.InertiaService, store *session.Store) *SupplierHandler {
	return &SupplierHandler{
		supplierService: supplierService,
		inertiaService:  inertiaService,
		store:           store,
	}
}

func (h *SupplierHandler) getTenantSlug(c *fiber.Ctx) (string, error) {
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

func (h *SupplierHandler) ListSuppliers(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Redirect("/onboarding")
	}

	if err := h.supplierService.EnsureSupplierSchema(slug); err != nil {
		log.Printf("[Supplier] Warning: failed to ensure supplier schema: %v\n", err)
	}

	search := c.Query("search", "")

	var suppliers []models.SupplierListItem
	if search != "" {
		suppliers, err = h.supplierService.SearchSuppliers(slug, search)
	} else {
		suppliers, err = h.supplierService.ListSuppliers(slug, 100, 0)
	}

	if err != nil {
		log.Printf("[Supplier] Error listing suppliers: %v\n", err)
		suppliers = []models.SupplierListItem{}
	}

	if suppliers == nil {
		suppliers = []models.SupplierListItem{}
	}

	return h.inertiaService.Render(c, "app/Suppliers", fiber.Map{
		"suppliers": suppliers,
		"search":    search,
	})
}

func (h *SupplierHandler) CreateSupplier(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	var req models.CreateSupplierRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Name is required"})
	}

	_, err = h.supplierService.CreateSupplier(slug, req)
	if err != nil {
		log.Printf("[Supplier] Error creating supplier: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create supplier"})
	}

	return c.Redirect("/app/suppliers")
}

func (h *SupplierHandler) UpdateSupplier(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid supplier ID"})
	}

	var req models.UpdateSupplierRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	supplier, err := h.supplierService.UpdateSupplier(slug, id, req)
	if err != nil {
		log.Printf("[Supplier] Error updating supplier: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update supplier"})
	}

	return c.JSON(fiber.Map{"success": true, "supplier": supplier})
}

func (h *SupplierHandler) DeleteSupplier(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid supplier ID"})
	}

	if err := h.supplierService.DeleteSupplier(slug, id); err != nil {
		log.Printf("[Supplier] Error deleting supplier: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete supplier"})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *SupplierHandler) ShowSupplierForm(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Redirect("/onboarding")
	}

	if err := h.supplierService.EnsureSupplierSchema(slug); err != nil {
		log.Printf("[Supplier] Warning: failed to ensure supplier schema: %v\n", err)
	}

	supplierID := c.Params("id")
	if supplierID != "" {
		id, err := strconv.ParseInt(supplierID, 10, 64)
		if err != nil {
			return c.Redirect("/app/suppliers")
		}

		supplier, supplierErr := h.supplierService.GetSupplierByID(slug, id)
		if supplierErr != nil {
			log.Printf("[Supplier] Error getting supplier: %v\n", supplierErr)
			return c.Redirect("/app/suppliers")
		}

		return h.inertiaService.Render(c, "app/SupplierForm", fiber.Map{
			"supplier": supplier,
			"editing":  true,
		})
	}

	return h.inertiaService.Render(c, "app/SupplierForm", fiber.Map{
		"supplier": nil,
		"editing":  false,
	})
}
