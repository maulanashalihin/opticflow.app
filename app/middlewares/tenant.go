package middlewares

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/config"
)

// TenantMiddleware extracts tenant from subdomain and sets context
type TenantMiddleware struct {
	cfg      *config.Config
	masterDB *sql.DB
}

// NewTenantMiddleware creates a new tenant middleware
func NewTenantMiddleware(cfg *config.Config, masterDB *sql.DB) *TenantMiddleware {
	return &TenantMiddleware{cfg: cfg, masterDB: masterDB}
}

// Resolve extracts tenant from subdomain and sets context in request locals
func (m *TenantMiddleware) Resolve() fiber.Handler {
	return func(c *fiber.Ctx) error {
		host := c.Hostname()

		// Check if this is portal domain (opticflow.test or opticflow.app)
		if host == m.cfg.PortalDomain || host == m.cfg.AppDomain {
			c.Locals("is_portal", true)
			c.Locals("tenant_id", int64(0))
			c.Locals("tenant_slug", "")
			return c.Next()
		}

		// Extract slug from subdomain: {slug}.{domain}
		parts := strings.Split(host, ".")
		if len(parts) < 2 {
			return c.Status(404).SendString("Invalid subdomain")
		}

		slug := parts[0]

		// Look up tenant in master DB
		var tenantID int64
		var tenantStatus string
		err := m.masterDB.QueryRow(
			"SELECT id, status FROM tenants WHERE slug = ?",
			slug,
		).Scan(&tenantID, &tenantStatus)

		if err == sql.ErrNoRows {
			return c.Status(404).SendString("Tenant not found")
		}
		if err != nil {
			return c.Status(500).SendString("Database error")
		}

		// Check tenant status
		if tenantStatus == "suspended" {
			return c.Status(403).SendString("Tenant suspended")
		}

		// Set tenant context
		c.Locals("tenant_id", tenantID)
		c.Locals("tenant_slug", slug)
		c.Locals("is_portal", false)

		return c.Next()
	}
}

// GetTenantURL generates tenant subdomain URL
func GetTenantURL(slug string, cfg *config.Config) string {
	if cfg.IsDevelopment() {
		return fmt.Sprintf("http://%s.%s:%s", slug, cfg.AppDomain, cfg.AppPort)
	}
	return fmt.Sprintf("https://%s.%s", slug, cfg.AppDomain)
}

// GetTenantLocals retrieves tenant info from context
func GetTenantLocals(c *fiber.Ctx) (tenantID int64, tenantSlug string, isPortal bool) {
	tenantID = 0
	if id := c.Locals("tenant_id"); id != nil {
		if v, ok := id.(int64); ok {
			tenantID = v
		}
	}

	tenantSlug = ""
	if slug := c.Locals("tenant_slug"); slug != nil {
		if v, ok := slug.(string); ok {
			tenantSlug = v
		}
	}

	isPortal = false
	if portal := c.Locals("is_portal"); portal != nil {
		if v, ok := portal.(bool); ok {
			isPortal = v
		}
	}

	return
}
