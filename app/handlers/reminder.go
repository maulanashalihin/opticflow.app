package handlers

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/models"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

type ReminderHandler struct {
	reminderService *services.ReminderService
	inertiaService  *services.InertiaService
	store           *session.Store
}

func NewReminderHandler(reminderService *services.ReminderService, inertiaService *services.InertiaService, store *session.Store) *ReminderHandler {
	return &ReminderHandler{
		reminderService: reminderService,
		inertiaService:  inertiaService,
		store:           store,
	}
}

func (h *ReminderHandler) ListReminders(c *fiber.Ctx) error {
	tenantSlug := c.Locals("tenant_slug")
	if tenantSlug == nil || tenantSlug == "" {
		return c.Redirect("/onboarding")
	}

	slug, ok := tenantSlug.(string)
	if !ok || slug == "" {
		return c.Redirect("/onboarding")
	}

	// Parse filter parameters
	filter := models.ReminderFilter{
		Type:        c.Query("type", "all"),
		SortBy:      c.Query("sort_by", "due_date"),
		SortOrder:   c.Query("sort_order", "asc"),
		IncludePast: c.Query("include_past", "false") == "true",
	}

	reminders, err := h.reminderService.GetReminders(slug, filter)
	if err != nil {
		log.Printf("[Reminder] Error getting reminders: %v\n", err)
		reminders = []models.ReminderListItem{}
	}

	if reminders == nil {
		reminders = []models.ReminderListItem{}
	}

	return h.inertiaService.Render(c, "app/Reminders", fiber.Map{
		"reminders": reminders,
		"filter":    filter,
	})
}
