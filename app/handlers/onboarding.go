package handlers

import (
	"database/sql"
	"fmt"
	"log"
	"regexp"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/config"
	"github.com/maulanashalihin/laju-go/app/middlewares"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

// OnboardingHandler handles tenant onboarding
// This allows users who just registered to create their store (tenant)
type OnboardingHandler struct {
	authService         *services.AuthService
	userService         *services.UserService
	tenantDBMgr         *services.TenantDBManager
	sessionStore        *session.Store
	inertiaService      *services.InertiaService
	subscriptionService *services.SubscriptionService
	masterDB            *sql.DB
	cfg                 *config.Config
}

// NewOnboardingHandler creates a new onboarding handler
func NewOnboardingHandler(
	authService *services.AuthService,
	userService *services.UserService,
	tenantDBMgr *services.TenantDBManager,
	sessionStore *session.Store,
	inertiaService *services.InertiaService,
	subscriptionService *services.SubscriptionService,
	masterDB *sql.DB,
	cfg *config.Config,
) *OnboardingHandler {
	return &OnboardingHandler{
		authService:         authService,
		userService:         userService,
		tenantDBMgr:         tenantDBMgr,
		sessionStore:        sessionStore,
		inertiaService:      inertiaService,
		subscriptionService: subscriptionService,
		masterDB:            masterDB,
		cfg:                 cfg,
	}
}

// OnboardingRequest represents the form data for creating a tenant
type OnboardingRequest struct {
	Name    string `json:"name" form:"name"`
	Slug    string `json:"slug" form:"slug"`
	Address string `json:"address" form:"address"`
	Phone   string `json:"phone" form:"phone"`
}

// ShowOnboardingForm displays the onboarding page
func (h *OnboardingHandler) ShowOnboardingForm(c *fiber.Ctx) error {
	// Get current user from session
	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Redirect("/login")
	}

	userID := sess.Get("user_id")
	if userID == nil {
		return c.Redirect("/login")
	}

	// Check if user already has a tenant
	var existingTenantID int64
	err = h.masterDB.QueryRow(
		"SELECT tenant_id FROM tenant_users WHERE user_id = ? LIMIT 1",
		userID,
	).Scan(&existingTenantID)

	if err == nil && existingTenantID > 0 {
		// User already has a tenant, redirect to it
		var tenantSlug string
		err = h.masterDB.QueryRow(
			"SELECT slug FROM tenants WHERE id = ?",
			existingTenantID,
		).Scan(&tenantSlug)
		if err == nil && tenantSlug != "" {
			tenantURL := middlewares.GetTenantURL(tenantSlug, h.cfg)
			return c.Redirect(tenantURL + "/pos")
		}
	}

	return h.inertiaService.Render(c, "auth/Onboarding", fiber.Map{
		"Title": "Setup Toko",
	})
}

// CreateTenant handles onboarding form submission
func (h *OnboardingHandler) CreateTenant(c *fiber.Ctx) error {
	// Get current user from session
	sess, err := h.sessionStore.Get(c)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	userID := sess.Get("user_id")
	if userID == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized",
		})
	}

	// Parse form data
	var req OnboardingRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	// Validate required fields
	if req.Name == "" || req.Slug == "" {
		h.sessionStore.Flash(c, "error", "Nama toko dan slug wajib diisi")
		return c.Redirect("/onboarding")
	}

	// Normalize and validate slug
	slug := normalizeSlug(req.Slug)
	if !isValidSlug(slug) {
		h.sessionStore.Flash(c, "error", "Slug hanya boleh mengandung huruf, angka, dan tanda hubung")
		return c.Redirect("/onboarding")
	}

	// Check slug availability
	available, err := h.isSlugAvailable(slug)
	if err != nil {
		log.Printf("[Onboarding] Error checking slug availability: %v\n", err)
		h.sessionStore.Flash(c, "error", "Terjadi kesalahan, silakan coba lagi")
		return c.Redirect("/onboarding")
	}

	if !available {
		h.sessionStore.Flash(c, "error", "Slug sudah digunakan, silakan pilih yang lain")
		return c.Redirect("/onboarding")
	}

	// Check if user already has a tenant
	var existingTenantID int64
	err = h.masterDB.QueryRow(
		"SELECT tenant_id FROM users WHERE id = ?",
		userID,
	).Scan(&existingTenantID)

	if err == nil && existingTenantID > 0 {
		h.sessionStore.Flash(c, "error", "Anda sudah memiliki toko")
		return c.Redirect("/onboarding")
	}

	// Create tenant record in master DB
	tenantID, err := h.createTenantRecord(slug, req.Name, req.Address, req.Phone)
	if err != nil {
		log.Printf("[Onboarding] Error creating tenant record: %v\n", err)
		h.sessionStore.Flash(c, "error", "Gagal membuat toko, silakan coba lagi")
		return c.Redirect("/onboarding")
	}

	// Create tenant SQLite database file
	if err := h.createTenantDatabase(slug); err != nil {
		log.Printf("[Onboarding] Error creating tenant database: %v\n", err)
		// Rollback tenant record
		h.deleteTenantRecord(tenantID)
		h.sessionStore.Flash(c, "error", "Gagal membuat database toko, silakan coba lagi")
		return c.Redirect("/onboarding")
	}

	if err := h.updateTenantOwner(tenantID, userID.(int64)); err != nil {
		log.Printf("[Onboarding] Error updating tenant owner: %v\n", err)
		h.deleteTenantRecord(tenantID)
		h.sessionStore.Flash(c, "error", "Gagal mengaitkan toko dengan akun, silakan coba lagi")
		return c.Redirect("/onboarding")
	}

	if err := h.assignUserToTenant(tenantID, userID.(int64), "owner"); err != nil {
		log.Printf("[Onboarding] Error assigning user to tenant: %v\n", err)
		h.deleteTenantRecord(tenantID)
		h.sessionStore.Flash(c, "error", "Gagal mengaitkan toko dengan akun, silakan coba lagi")
		return c.Redirect("/onboarding")
	}

	sess.Set("tenant_id", tenantID)
	sess.Set("tenant_slug", slug)
	if err := sess.Save(); err != nil {
		log.Printf("[Onboarding] Error saving session: %v\n", err)
	}

	log.Printf("[Onboarding] Tenant created: id=%d, slug=%s, user=%d\n", tenantID, slug, userID)

	if err := h.subscriptionService.StartTrial(tenantID); err != nil {
		log.Printf("[Onboarding] Warning: Failed to start trial for tenant %d: %v\n", tenantID, err)
	} else {
		log.Printf("[Onboarding] Trial started for tenant %d\n", tenantID)
	}

	// Redirect to success page with slug as parameter
	return c.Redirect("/onboarding/success?slug=" + slug)
}

// ShowSuccessPage displays the success page after tenant creation
func (h *OnboardingHandler) ShowSuccessPage(c *fiber.Ctx) error {
	slug := c.Query("slug")
	if slug == "" {
		return c.Redirect("/onboarding")
	}

	// Get tenant info
	var tenantName string
	err := h.masterDB.QueryRow(
		"SELECT name FROM tenants WHERE slug = ?",
		slug,
	).Scan(&tenantName)

	if err != nil {
		return c.Redirect("/onboarding")
	}

	tenantURL := middlewares.GetTenantURL(slug, h.cfg)

	return h.inertiaService.Render(c, "auth/OnboardingSuccess", fiber.Map{
		"Title":      "Toko Berhasil Dibuat",
		"slug":       slug,
		"tenantName": tenantName,
		"tenantURL":  tenantURL,
	})
}

// CheckSlugAvailability API endpoint for real-time slug validation
func (h *OnboardingHandler) CheckSlugAvailability(c *fiber.Ctx) error {
	slug := c.Query("slug")
	if slug == "" {
		return c.JSON(fiber.Map{
			"available": false,
			"message":   "Slug tidak boleh kosong",
		})
	}

	// Normalize and validate
	slug = normalizeSlug(slug)
	if !isValidSlug(slug) {
		return c.JSON(fiber.Map{
			"available": false,
			"message":   "Slug hanya boleh mengandung huruf kecil, angka, dan tanda hubung",
		})
	}

	// Check minimum length
	if len(slug) < 3 {
		return c.JSON(fiber.Map{
			"available": false,
			"message":   "Slug minimal 3 karakter",
		})
	}

	available, err := h.isSlugAvailable(slug)
	if err != nil {
		log.Printf("[Onboarding] Error checking slug: %v\n", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"available": false,
			"message":   "Terjadi kesalahan",
		})
	}

	if available {
		return c.JSON(fiber.Map{
			"available": true,
			"message":   fmt.Sprintf("%s.%s tersedia!", slug, h.cfg.AppDomain),
		})
	}

	return c.JSON(fiber.Map{
		"available": false,
		"message":   "Slug sudah digunakan",
	})
}

// normalizeSlug normalizes a slug to lowercase, replace spaces with hyphens
func normalizeSlug(slug string) string {
	slug = strings.ToLower(strings.TrimSpace(slug))
	slug = strings.ReplaceAll(slug, " ", "-")
	return slug
}

// isValidSlug checks if slug contains only allowed characters (alphanumeric and hyphens)
func isValidSlug(slug string) bool {
	if slug == "" {
		return false
	}
	// Must start and end with alphanumeric
	if strings.HasPrefix(slug, "-") || strings.HasSuffix(slug, "-") {
		return false
	}
	// Only allow lowercase alphanumeric and hyphens
	match, _ := regexp.MatchString("^[a-z0-9-]+$", slug)
	return match
}

// isSlugAvailable checks if a slug is available in the master DB
func (h *OnboardingHandler) isSlugAvailable(slug string) (bool, error) {
	var count int
	err := h.masterDB.QueryRow(
		"SELECT COUNT(*) FROM tenants WHERE slug = ?",
		slug,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

// createTenantRecord creates a tenant record in the master database
func (h *OnboardingHandler) createTenantRecord(slug, name, address, phone string) (int64, error) {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)

	query, args, err := psql.
		Insert("tenants").
		Columns("slug", "name", "status", "created_at", "updated_at").
		Values(slug, name, "active", time.Now(), time.Now()).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return 0, err
	}

	var tenantID int64
	err = h.masterDB.QueryRow(query, args...).Scan(&tenantID)
	if err != nil {
		return 0, err
	}

	// Note: address and phone are not in the base tenants table schema
	// These could be stored in tenant metadata or extended schema
	// For now, we'll just create the basic tenant record

	return tenantID, nil
}

// deleteTenantRecord deletes a tenant record (used for rollback)
func (h *OnboardingHandler) deleteTenantRecord(tenantID int64) error {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)

	query, args, err := psql.
		Delete("tenants").
		Where(squirrel.Eq{"id": tenantID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = h.masterDB.Exec(query, args...)
	return err
}

// createTenantDatabase creates the tenant-specific SQLite database
func (h *OnboardingHandler) createTenantDatabase(slug string) error {
	// Get DB connection (this creates the file if it doesn't exist)
	db, err := h.tenantDBMgr.GetDB(slug)
	if err != nil {
		return fmt.Errorf("failed to get tenant DB: %w", err)
	}

	// Run tenant migrations
	if err := h.runTenantMigrations(db, slug); err != nil {
		return fmt.Errorf("failed to run tenant migrations: %w", err)
	}

	return nil
}

// runTenantMigrations runs the initial schema for a tenant database
func (h *OnboardingHandler) runTenantMigrations(db *sql.DB, slug string) error {
	// Basic tenant schema - products, categories, orders, etc.
	// This is a simplified version - in production, use proper migration files

	schema := `
-- Products table
CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    sku TEXT UNIQUE,
    barcode TEXT,
    description TEXT,
    price INTEGER NOT NULL DEFAULT 0,
    cost INTEGER DEFAULT 0,
    stock INTEGER DEFAULT 0,
    min_stock INTEGER DEFAULT 0,
    category_id INTEGER,
    image TEXT,
    is_active BOOLEAN DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_products_sku ON products(sku);
CREATE INDEX IF NOT EXISTS idx_products_category ON products(category_id);

-- Categories table
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    color TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Customers table
CREATE TABLE IF NOT EXISTS customers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT,
    phone TEXT,
    address TEXT,
    notes TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Orders table
CREATE TABLE IF NOT EXISTS orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    invoice_no TEXT NOT NULL UNIQUE,
    customer_id INTEGER,
    total_amount INTEGER NOT NULL DEFAULT 0,
    discount INTEGER DEFAULT 0,
    final_total INTEGER NOT NULL DEFAULT 0,
    dp_amount INTEGER DEFAULT 0,
    payment_status TEXT DEFAULT 'lunas',
    payment_method TEXT DEFAULT 'tunai',
    lab_status TEXT DEFAULT 'MENUNGGU_LAB',
    notes TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (customer_id) REFERENCES customers(id)
);

CREATE INDEX IF NOT EXISTS idx_orders_invoice ON orders(invoice_no);
CREATE INDEX IF NOT EXISTS idx_orders_customer ON orders(customer_id);

-- Order items table
CREATE TABLE IF NOT EXISTS order_items (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    order_id INTEGER NOT NULL,
    item_type TEXT DEFAULT 'frame',
    item_id INTEGER,
    item_name TEXT DEFAULT '',
    variant TEXT DEFAULT '',
    quantity INTEGER NOT NULL DEFAULT 1,
    price INTEGER NOT NULL DEFAULT 0,
    prescription_id INTEGER,
    FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_order_items_order ON order_items(order_id);

-- Prescriptions table
CREATE TABLE IF NOT EXISTS prescriptions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_id INTEGER,
    sph_od TEXT DEFAULT '',
    cyl_od TEXT DEFAULT '',
    axis_od TEXT DEFAULT '',
    pd_od TEXT DEFAULT '',
    sph_os TEXT DEFAULT '',
    cyl_os TEXT DEFAULT '',
    axis_os TEXT DEFAULT '',
    pd_os TEXT DEFAULT '',
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Settings table
CREATE TABLE IF NOT EXISTS settings (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    key TEXT NOT NULL UNIQUE,
    value TEXT,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Frames table
CREATE TABLE IF NOT EXISTS frames (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    brand TEXT NOT NULL,
    model TEXT NOT NULL DEFAULT '',
    color TEXT NOT NULL DEFAULT '',
    price INTEGER NOT NULL DEFAULT 0,
    stock INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Lenses table
CREATE TABLE IF NOT EXISTS lenses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    brand TEXT NOT NULL,
    lens_type TEXT NOT NULL DEFAULT '',
    base_price INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Lens variants table (SPH/CYL combinations)
CREATE TABLE IF NOT EXISTS lens_variants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    lens_id INTEGER NOT NULL,
    sph REAL NOT NULL DEFAULT 0,
    cyl REAL NOT NULL DEFAULT 0,
    stock INTEGER NOT NULL DEFAULT 0,
    FOREIGN KEY (lens_id) REFERENCES lenses(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_lens_variants_lens ON lens_variants(lens_id);
CREATE INDEX IF NOT EXISTS idx_lens_variants_sph_cyl ON lens_variants(lens_id, sph, cyl);

-- Insert default settings
INSERT OR IGNORE INTO settings (key, value) VALUES 
    ('store_name', ?),
    ('currency', 'IDR'),
    ('tax_rate', '0');
`

	_, err := db.Exec(schema, slug)
	if err != nil {
		return err
	}

	log.Printf("[Onboarding] Tenant migrations completed for: %s\n", slug)
	return nil
}

func (h *OnboardingHandler) updateTenantOwner(tenantID, userID int64) error {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)

	query, args, err := psql.
		Update("tenants").
		Set("owner_id", userID).
		Set("updated_at", time.Now()).
		Where(squirrel.Eq{"id": tenantID}).
		ToSql()
	if err != nil {
		return err
	}

	_, err = h.masterDB.Exec(query, args...)
	return err
}

func (h *OnboardingHandler) assignUserToTenant(tenantID, userID int64, role string) error {
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)

	query, args, err := psql.
		Insert("tenant_users").
		Columns("tenant_id", "user_id", "role", "joined_at").
		Values(tenantID, userID, role, time.Now()).
		ToSql()
	if err != nil {
		return err
	}

	_, err = h.masterDB.Exec(query, args...)
	return err
}
