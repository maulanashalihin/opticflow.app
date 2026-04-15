package handlers

import (
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

type InventoryHandler struct {
	inventoryService *services.InventoryService
	inertiaService   *services.InertiaService
	store            *session.Store
}

func NewInventoryHandler(inventoryService *services.InventoryService, inertiaService *services.InertiaService, store *session.Store) *InventoryHandler {
	return &InventoryHandler{
		inventoryService: inventoryService,
		inertiaService:   inertiaService,
		store:            store,
	}
}

func (h *InventoryHandler) getTenantSlug(c *fiber.Ctx) (string, error) {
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

func (h *InventoryHandler) ListFrames(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Redirect("/onboarding")
	}

	if err := h.inventoryService.EnsureInventorySchema(slug); err != nil {
		log.Printf("[Inventory] Warning: failed to ensure inventory schema: %v\n", err)
	}

	search := c.Query("search", "")

	var frames []models.FrameListItem
	if search != "" {
		frames, err = h.inventoryService.SearchFrames(slug, search)
	} else {
		frames, err = h.inventoryService.ListFrames(slug, 100, 0)
	}

	if err != nil {
		log.Printf("[Inventory] Error listing frames: %v\n", err)
		frames = []models.FrameListItem{}
	}

	if frames == nil {
		frames = []models.FrameListItem{}
	}

	return h.inertiaService.Render(c, "app/Frames", fiber.Map{
		"frames": frames,
		"search": search,
	})
}

func (h *InventoryHandler) CreateFrame(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	var req models.CreateFrameRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Brand == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Brand is required"})
	}

	_, err = h.inventoryService.CreateFrame(slug, req)
	if err != nil {
		log.Printf("[Inventory] Error creating frame: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create frame"})
	}

	return c.Redirect("/app/frames")
}

func (h *InventoryHandler) UpdateFrame(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid frame ID"})
	}

	var req models.UpdateFrameRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	frame, err := h.inventoryService.UpdateFrame(slug, id, req)
	if err != nil {
		log.Printf("[Inventory] Error updating frame: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update frame"})
	}

	return c.JSON(fiber.Map{"success": true, "frame": frame})
}

func (h *InventoryHandler) DeleteFrame(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid frame ID"})
	}

	if err := h.inventoryService.DeleteFrame(slug, id); err != nil {
		log.Printf("[Inventory] Error deleting frame: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete frame"})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *InventoryHandler) ShowFrameForm(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Redirect("/onboarding")
	}

	if err := h.inventoryService.EnsureInventorySchema(slug); err != nil {
		log.Printf("[Inventory] Warning: failed to ensure inventory schema: %v\n", err)
	}

	frameID := c.Params("id")
	if frameID != "" {
		id, err := strconv.ParseInt(frameID, 10, 64)
		if err != nil {
			return c.Redirect("/app/frames")
		}

		frame, frameErr := h.inventoryService.GetFrameByID(slug, id)
		if frameErr != nil {
			log.Printf("[Inventory] Error getting frame: %v\n", frameErr)
			return c.Redirect("/app/frames")
		}

		return h.inertiaService.Render(c, "app/FrameForm", fiber.Map{
			"frame":   frame,
			"editing": true,
		})
	}

	return h.inertiaService.Render(c, "app/FrameForm", fiber.Map{
		"frame":   nil,
		"editing": false,
	})
}

func (h *InventoryHandler) ListLenses(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Redirect("/onboarding")
	}

	if err := h.inventoryService.EnsureInventorySchema(slug); err != nil {
		log.Printf("[Inventory] Warning: failed to ensure inventory schema: %v\n", err)
	}

	search := c.Query("search", "")

	var lenses []models.LensListItem
	if search != "" {
		lenses, err = h.inventoryService.SearchLenses(slug, search)
	} else {
		lenses, err = h.inventoryService.ListLenses(slug, 100, 0)
	}

	if err != nil {
		log.Printf("[Inventory] Error listing lenses: %v\n", err)
		lenses = []models.LensListItem{}
	}

	if lenses == nil {
		lenses = []models.LensListItem{}
	}

	return h.inertiaService.Render(c, "app/Lenses", fiber.Map{
		"lenses": lenses,
		"search": search,
	})
}

func (h *InventoryHandler) CreateLens(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	var req models.CreateLensRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Brand == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Brand is required"})
	}

	_, err = h.inventoryService.CreateLens(slug, req)
	if err != nil {
		log.Printf("[Inventory] Error creating lens: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create lens"})
	}

	return c.Redirect("/app/lenses")
}

func (h *InventoryHandler) UpdateLens(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid lens ID"})
	}

	var req models.UpdateLensRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	lens, err := h.inventoryService.UpdateLens(slug, id, req)
	if err != nil {
		log.Printf("[Inventory] Error updating lens: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update lens"})
	}

	return c.JSON(fiber.Map{"success": true, "lens": lens})
}

func (h *InventoryHandler) DeleteLens(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid lens ID"})
	}

	if err := h.inventoryService.DeleteLens(slug, id); err != nil {
		log.Printf("[Inventory] Error deleting lens: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete lens"})
	}

	return c.JSON(fiber.Map{"success": true})
}

func (h *InventoryHandler) GetLensVariants(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid lens ID"})
	}

	lens, lensErr := h.inventoryService.GetLensByID(slug, id)
	if lensErr != nil {
		log.Printf("[Inventory] Error getting lens: %v\n", lensErr)
		return c.Redirect("/app/lenses")
	}

	variants, variantsErr := h.inventoryService.GetLensVariants(slug, id)
	if variantsErr != nil {
		log.Printf("[Inventory] Error getting lens variants: %v\n", variantsErr)
		variants = []models.LensVariant{}
	}

	if variants == nil {
		variants = []models.LensVariant{}
	}

	return h.inertiaService.Render(c, "app/LensMatrix", fiber.Map{
		"lens":     lens,
		"variants": variants,
	})
}

func (h *InventoryHandler) UpdateLensVariants(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid lens ID"})
	}

	var req models.UpdateLensVariantsRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	variants, err := h.inventoryService.UpdateLensVariants(slug, id, req.Variants)
	if err != nil {
		log.Printf("[Inventory] Error updating lens variants: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update lens variants"})
	}

	return c.JSON(fiber.Map{"success": true, "variants": variants})
}

func (h *InventoryHandler) UploadFrameImage(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	frameID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid frame ID"})
	}

	form, err := c.MultipartForm()
	if err != nil {
		log.Printf("[Inventory] Failed to parse multipart form: %v\n", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to parse form"})
	}

	files := form.File["file"]
	if len(files) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "No file uploaded"})
	}

	file := files[0]
	fileData, err := file.Open()
	if err != nil {
		log.Printf("[Inventory] Failed to open file: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to open file"})
	}
	defer fileData.Close()

	buffer := make([]byte, file.Size)
	_, err = fileData.Read(buffer)
	if err != nil {
		log.Printf("[Inventory] Failed to read file: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read file"})
	}

	contentType := file.Header.Get("Content-Type")

	imageURL, err := h.inventoryService.UploadFrameImage(slug, frameID, buffer, file.Filename, contentType)
	if err != nil {
		log.Printf("[Inventory] Error uploading image: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.inventoryService.AddFrameImage(slug, frameID, imageURL); err != nil {
		log.Printf("[Inventory] Error adding image to frame: %v\n", err)
		h.inventoryService.DeleteFrameImageFile(imageURL)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to add image to frame"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"url":     imageURL,
		"message": "Image uploaded successfully",
	})
}

func (h *InventoryHandler) DeleteFrameImage(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	frameID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid frame ID"})
	}

	imageURL := c.Query("image")
	if imageURL == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Image URL required"})
	}

	if err := h.inventoryService.RemoveFrameImage(slug, frameID, imageURL); err != nil {
		log.Printf("[Inventory] Error removing image from frame: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to remove image from frame"})
	}

	if err := h.inventoryService.DeleteFrameImageFile(imageURL); err != nil {
		log.Printf("[Inventory] Error deleting image file: %v\n", err)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Image deleted successfully",
	})
}

func (h *InventoryHandler) ReorderFrameImages(c *fiber.Ctx) error {
	slug, err := h.getTenantSlug(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant not found"})
	}

	frameID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid frame ID"})
	}

	var req struct {
		Images []string `json:"images"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.inventoryService.ReorderFrameImages(slug, frameID, req.Images); err != nil {
		log.Printf("[Inventory] Error reordering images: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to reorder images"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Images reordered successfully",
	})
}
