package main

import (
	"database/sql"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/html/v2"
	"github.com/maulanashalihin/laju-go/app/config"
	"github.com/maulanashalihin/laju-go/app/handlers"
	"github.com/maulanashalihin/laju-go/app/middlewares"
	"github.com/maulanashalihin/laju-go/app/repositories"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
	"github.com/maulanashalihin/laju-go/routes"
	"github.com/pressly/goose/v3"

	_ "modernc.org/sqlite"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := initDatabase(cfg.DBPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := runMigrations(db, "./migrations"); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)

	// Initialize session store with database backend
	sessionStore := session.New(sessionRepo)

	// Initialize services
	authService := services.NewAuthService(userRepo, services.AuthServiceConfig{
		SessionSecret:      cfg.SessionSecret,
		GoogleClientID:     cfg.GoogleClientID,
		GoogleClientSecret: cfg.GoogleClientSecret,
		GoogleRedirectURL:  cfg.GoogleRedirectURL,
	})
	userService := services.NewUserService(userRepo)

	// Initialize Tenant DB Manager for multi-tenant support
	tenantDBMgr := services.NewTenantDBManager()

	// Initialize Asset service (for production builds with hashed filenames)
	assetService := services.NewAssetService("./dist/.vite/manifest.json", ".vite-port")

	// Initialize Inertia service (auto-detects Vite from .vite-port)
	inertiaService := services.NewInertiaService(assetService, sessionStore)

	// Initialize subscription service
	subscriptionService := services.NewSubscriptionService(db)

	// Initialize tenant middleware
	tenantMiddleware := middlewares.NewTenantMiddleware(cfg, db)

	// Initialize trial middleware
	trialMiddleware := middlewares.NewTrialMiddleware(db)

	// Initialize Loyalty service
	loyaltyService := services.NewLoyaltyService(tenantDBMgr)

	log.Println("🔄 Starting tenant database migrations...")
	migrator := services.NewTenantMigrator(tenantDBMgr)
	if err := migrator.MigrateAllTenants(); err != nil {
		log.Printf("⚠️  Some tenant migrations failed: %v\n", err)
	}
	log.Println("✅ Tenant migrations completed")

	// Setup routes
	routeHandlers := routes.Handlers{
		Public:       handlers.NewPublicHandler(authService, userService, inertiaService, assetService),
		Auth:         handlers.NewAuthHandler(authService, userService, sessionStore, inertiaService, db, cfg),
		App:          handlers.NewAppHandler(userService, sessionStore, inertiaService),
		Upload:       handlers.NewUploadHandler(sessionStore, userService),
		Buy:          routes.SetupBuyHandler(sessionStore, inertiaService, subscriptionService, db),
		POS:          handlers.NewPOSHandler(services.NewOrderService(tenantDBMgr, loyaltyService), inertiaService, sessionStore),
		Patient:      handlers.NewPatientHandler(services.NewPatientService(tenantDBMgr), inertiaService, sessionStore),
		Inventory:    handlers.NewInventoryHandler(services.NewInventoryService(tenantDBMgr), inertiaService, sessionStore),
		Lab:          handlers.NewLabHandler(services.NewLabService(tenantDBMgr), inertiaService),
		Analytics:    handlers.NewAnalyticsHandler(services.NewAnalyticsService(tenantDBMgr)),
		Reminder:     handlers.NewReminderHandler(services.NewReminderService(tenantDBMgr), inertiaService, sessionStore),
		Invoice:      handlers.NewInvoiceHandler(services.NewInvoiceService(tenantDBMgr), inertiaService),
		Alert:        handlers.NewAlertHandler(services.NewAlertService(tenantDBMgr), inertiaService, sessionStore),
		Prescription: handlers.NewPrescriptionHandler(services.NewPrescriptionService(tenantDBMgr)),
		Export:       handlers.NewExportHandler(services.NewExportService(tenantDBMgr), inertiaService),
		Supplier:     handlers.NewSupplierHandler(services.NewSupplierService(tenantDBMgr), inertiaService, sessionStore),
		Loyalty:      handlers.NewLoyaltyHandler(loyaltyService, inertiaService, sessionStore),
		Tracking:     handlers.NewTrackingHandler(services.NewTrackingService(db), inertiaService),
	}

	// Setup CSRF middleware
	csrfMiddleware := routes.SetupCSRFMiddleware(sessionStore, cfg.SessionSecret)

	// Setup mailer service
	mailerService := routes.SetupMailerService(
		cfg.SMTPHost,
		cfg.SMTPPort,
		cfg.SMTPUser,
		cfg.SMTPPass,
		cfg.FromEmail,
		cfg.FromName,
	)

	// Setup password reset handler
	appURL := routes.GetAppURL(cfg.AppPort, cfg.AppEnv)
	passwordResetHandler := routes.SetupPasswordResetHandler(
		mailerService,
		userService,
		sessionStore,
		inertiaService,
		appURL,
	)
	routeHandlers.PasswordReset = passwordResetHandler

	// Setup onboarding handler
	onboardingHandler := routes.SetupOnboardingHandler(
		authService,
		userService,
		tenantDBMgr,
		sessionStore,
		inertiaService,
		subscriptionService,
		db,
		cfg,
	)
	routeHandlers.Onboarding = onboardingHandler

	// Initialize Fiber app
	engine := html.New("./templates", ".html")
	app := fiber.New(fiber.Config{
		AppName:      "Laju",
		ErrorHandler: customErrorHandler,
		Views:        engine,
	})

	// Global middleware
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			return true // Allow all origins in development
		},
		AllowCredentials: true,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-Inertia, X-Inertia-Version, X-Requested-With",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// Setup routes (includes static file serving)
	routes.SetupRoutes(app, routeHandlers, sessionStore, mailerService, csrfMiddleware, tenantMiddleware, trialMiddleware, userService)

	// Start server
	log.Printf("Starting server on port %s", cfg.AppPort)
	if err := app.Listen(":" + cfg.AppPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// initDatabase initializes the SQLite database with optimized settings
func initDatabase(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// Configure connection pooling
	db.SetMaxOpenConns(15)                 // Maximum number of open connections (optimized for SQLite single-instance)
	db.SetMaxIdleConns(5)                  // Maximum number of idle connections
	db.SetConnMaxLifetime(5 * time.Minute) // Maximum lifetime for a connection

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, err
	}

	// Optimize SQLite for production (WAL mode for better concurrency)
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		return nil, err
	}

	// Balance between durability and performance
	if _, err := db.Exec("PRAGMA synchronous = NORMAL"); err != nil {
		return nil, err
	}

	// Set cache size to 16MB (negative value = KB) - optimized for Vultr HF 1-2GB RAM
	if _, err := db.Exec("PRAGMA cache_size = -16000"); err != nil {
		return nil, err
	}

	// Enable memory-mapped I/O for NVMe performance (256MB)
	if _, err := db.Exec("PRAGMA mmap_size = 268435456"); err != nil {
		return nil, err
	}

	// Store temporary tables in memory for better performance
	if _, err := db.Exec("PRAGMA temp_store = MEMORY"); err != nil {
		return nil, err
	}

	// Set busy timeout to 5 seconds (wait for locks instead of failing immediately)
	if _, err := db.Exec("PRAGMA busy_timeout = 5000"); err != nil {
		return nil, err
	}

	// Set WAL autocheckpoint to 1000 pages (default, but explicit is better)
	if _, err := db.Exec("PRAGMA wal_autocheckpoint = 1000"); err != nil {
		return nil, err
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Log database optimization status
	logDatabaseOptimizations(db)

	return db, nil
}

// logDatabaseOptimizations logs the current SQLite optimization settings
func logDatabaseOptimizations(db *sql.DB) {
	var journalMode, synchronous string
	var cacheSize, busyTimeout, mmapSize, walAutocheckpoint int

	// Query current settings
	err := db.QueryRow("PRAGMA journal_mode").Scan(&journalMode)
	if err != nil {
		log.Printf("Warning: Could not verify journal_mode: %v", err)
	}

	err = db.QueryRow("PRAGMA synchronous").Scan(&synchronous)
	if err != nil {
		log.Printf("Warning: Could not verify synchronous: %v", err)
	}

	err = db.QueryRow("PRAGMA cache_size").Scan(&cacheSize)
	if err != nil {
		log.Printf("Warning: Could not verify cache_size: %v", err)
	}

	err = db.QueryRow("PRAGMA busy_timeout").Scan(&busyTimeout)
	if err != nil {
		log.Printf("Warning: Could not verify busy_timeout: %v", err)
	}

	err = db.QueryRow("PRAGMA mmap_size").Scan(&mmapSize)
	if err != nil {
		log.Printf("Warning: Could not verify mmap_size: %v", err)
	}

	err = db.QueryRow("PRAGMA wal_autocheckpoint").Scan(&walAutocheckpoint)
	if err != nil {
		log.Printf("Warning: Could not verify wal_autocheckpoint: %v", err)
	}

	log.Printf("SQLite optimizations: journal_mode=%s, synchronous=%s, cache_size=%dKB, mmap_size=%dKB, wal_autocheckpoint=%d, busy_timeout=%dms",
		journalMode, synchronous, cacheSize, mmapSize, walAutocheckpoint, busyTimeout)
}

// runMigrations runs database migrations
func runMigrations(db *sql.DB, migrationsDir string) error {
	goose.SetBaseFS(nil)
	if err := goose.SetDialect("sqlite"); err != nil {
		return err
	}

	if err := goose.Up(db, migrationsDir); err != nil {
		return err
	}

	return nil
}

// customErrorHandler handles Fiber errors
func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
	}

	// For Inertia requests, return JSON
	if c.Get("X-Inertia") == "true" {
		return c.Status(code).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Set Content-Type: application/json; charset=utf-8
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)

	// Return custom error page
	return c.Status(code).JSON(fiber.Map{
		"error": err.Error(),
	})
}
