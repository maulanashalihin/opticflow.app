package routes

import (
	"database/sql"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/maulanashalihin/laju-go/app/config"
	"github.com/maulanashalihin/laju-go/app/handlers"
	"github.com/maulanashalihin/laju-go/app/middlewares"
	"github.com/maulanashalihin/laju-go/app/services"
	"github.com/maulanashalihin/laju-go/app/session"
)

type Handlers struct {
	Public        *handlers.PublicHandler
	Auth          *handlers.AuthHandler
	App           *handlers.AppHandler
	Upload        *handlers.UploadHandler
	PasswordReset *handlers.PasswordResetHandler
	Onboarding    *handlers.OnboardingHandler
	Buy           *handlers.BuyHandler
	POS           *handlers.POSHandler
	Patient       *handlers.PatientHandler
	Inventory     *handlers.InventoryHandler
	Lab           *handlers.LabHandler
	Analytics     *handlers.AnalyticsHandler
	Reminder      *handlers.ReminderHandler
	Invoice       *handlers.InvoiceHandler
	Alert         *handlers.AlertHandler
	Prescription  *handlers.PrescriptionHandler
	Export        *handlers.ExportHandler
	Supplier      *handlers.SupplierHandler
	Loyalty       *handlers.LoyaltyHandler
	Tracking      *handlers.TrackingHandler
}

func SetupRoutes(app *fiber.App, handlers Handlers, store *session.Store, mailerService *services.MailerService, csrfMiddleware *middlewares.CSRFMiddleware, tenantMiddleware *middlewares.TenantMiddleware, trialMiddleware *middlewares.TrialMiddleware, userService *services.UserService) {
	// Setup static file serving
	setupStaticRoutes(app)

	// Setup public routes
	setupPublicRoutes(app, handlers.Public)

	setupTrackingRoutes(app, handlers.Tracking)

	// Setup auth routes
	setupAuthRoutes(app, handlers.Auth, handlers.PasswordReset, store, mailerService)

	// Setup onboarding routes (requires auth but no tenant)
	setupOnboardingRoutes(app, handlers.Onboarding, store)

	// Setup buy routes (requires auth)
	setupBuyRoutes(app, handlers.Buy, store)

	// Setup app routes (protected, require tenant)
	setupAppRoutes(app, handlers.App, handlers.Upload, handlers.POS, handlers.Patient, handlers.Inventory, handlers.Lab, handlers.Analytics, handlers.Reminder, handlers.Invoice, handlers.Alert, handlers.Prescription, handlers.Export, handlers.Supplier, handlers.Loyalty, store, csrfMiddleware, tenantMiddleware, trialMiddleware, userService)
}

func setupStaticRoutes(app *fiber.App) {
	app.Static("/dist", "./dist")       // Serve built frontend assets
	app.Static("/public", "./public")   // Serve public assets at /public path
	app.Static("/storage", "./storage") // Serve uploaded files (avatars, etc.)
}

func setupPublicRoutes(app *fiber.App, handler *handlers.PublicHandler) {
	app.Get("/", handler.Index)
	app.Get("/about", handler.About)
}

func setupTrackingRoutes(app *fiber.App, handler *handlers.TrackingHandler) {
	app.Get("/track/:invoice_no", handler.OrderTracking)
}

func setupAuthRoutes(app *fiber.App, authHandler *handlers.AuthHandler, passwordResetHandler *handlers.PasswordResetHandler, store *session.Store, mailerService *services.MailerService) {
	// Login routes (with Guest middleware)
	app.Get("/login", middlewares.Guest(store), authHandler.ShowLoginForm)
	app.Post("/login", middlewares.Guest(store), authHandler.Login, middlewares.AuthRateLimit.Limit())

	// Register routes (with Guest middleware)
	app.Get("/register", middlewares.Guest(store), authHandler.ShowRegisterForm)
	app.Post("/register", middlewares.Guest(store), authHandler.Register, middlewares.AuthRateLimit.Limit())

	// OAuth routes
	app.Get("/auth/google", authHandler.GoogleLogin)
	app.Get("/auth/google/callback", authHandler.GoogleCallback)

	// Logout (requires auth)
	app.Post("/logout", middlewares.AuthRequired(store), authHandler.Logout)

	// API: Get current user
	app.Get("/api/me", middlewares.AuthRequired(store), authHandler.Me)

	// API: Get user avatar (proxied from external URL)
	app.Get("/api/avatar/:id", authHandler.GetAvatar)

	// Password reset routes
	app.Get("/forgot-password", passwordResetHandler.ShowForgotPasswordForm)
	app.Post("/forgot-password", passwordResetHandler.SendResetLink, middlewares.PasswordResetRateLimit.Limit())
	app.Get("/reset-password/:token", passwordResetHandler.ShowResetPasswordForm)
	app.Post("/reset-password/:token", passwordResetHandler.ResetPassword)
}

func setupOnboardingRoutes(app *fiber.App, onboardingHandler *handlers.OnboardingHandler, store *session.Store) {
	// Onboarding (requires auth but no tenant yet)
	app.Get("/onboarding", middlewares.AuthRequired(store), onboardingHandler.ShowOnboardingForm)
	app.Post("/onboarding", middlewares.AuthRequired(store), onboardingHandler.CreateTenant)

	// Success page after creating tenant
	app.Get("/onboarding/success", middlewares.AuthRequired(store), onboardingHandler.ShowSuccessPage)

	// API: Check slug availability
	app.Get("/api/check-slug", onboardingHandler.CheckSlugAvailability)
}

func setupBuyRoutes(app *fiber.App, buyHandler *handlers.BuyHandler, store *session.Store) {
	// Buy/Pricing page (requires auth)
	app.Get("/buy", middlewares.AuthRequired(store), buyHandler.ShowBuyPage)
	app.Post("/buy/trial", middlewares.AuthRequired(store), buyHandler.StartTrial)
	app.Post("/buy/confirm", middlewares.AuthRequired(store), buyHandler.ConfirmPayment)

	// API: Get trial status
	app.Get("/api/trial-status", middlewares.AuthRequired(store), buyHandler.GetTrialStatus)
}

func setupAppRoutes(app *fiber.App, appHandler *handlers.AppHandler, uploadHandler *handlers.UploadHandler, posHandler *handlers.POSHandler, patientHandler *handlers.PatientHandler, inventoryHandler *handlers.InventoryHandler, labHandler *handlers.LabHandler, analyticsHandler *handlers.AnalyticsHandler, reminderHandler *handlers.ReminderHandler, invoiceHandler *handlers.InvoiceHandler, alertHandler *handlers.AlertHandler, prescriptionHandler *handlers.PrescriptionHandler, exportHandler *handlers.ExportHandler, supplierHandler *handlers.SupplierHandler, loyaltyHandler *handlers.LoyaltyHandler, store *session.Store, csrfMiddleware *middlewares.CSRFMiddleware, tenantMiddleware *middlewares.TenantMiddleware, trialMiddleware *middlewares.TrialMiddleware, userService *services.UserService) {
	// Protected tenant routes with CSRF protection
	// These routes require both authentication AND tenant subdomain
	protected := app.Group("/app", middlewares.AuthRequired(store))
	protected.Use(csrfMiddleware.Protect())
	protected.Use(tenantMiddleware.Resolve())
	protected.Use(trialMiddleware.CheckTrial())
	protected.Use(middlewares.ShareUser(store, userService))

	// Dashboard
	protected.Get("/dashboard", appHandler.Dashboard)

	// Analytics API routes
	protected.Get("/api/analytics/metrics", analyticsHandler.GetDashboardMetrics)
	protected.Get("/api/analytics/sales-trend", analyticsHandler.GetSalesTrend)
	protected.Get("/api/analytics/top-products", analyticsHandler.GetTopProducts)
	protected.Get("/api/analytics/customer-repeat-rate", analyticsHandler.GetCustomerRepeatRate)

	pos := app.Group("/app/pos", middlewares.AuthRequired(store))
	pos.Use(csrfMiddleware.Protect())
	pos.Use(tenantMiddleware.Resolve())
	pos.Use(trialMiddleware.CheckTrial())

	// POS Dashboard (main POS page)
	pos.Get("/", posHandler.Index)

	// POS Order creation
	pos.Post("/orders", posHandler.CreateOrder)

	// POS Orders page
	pos.Get("/orders", posHandler.OrdersPage)

	pos.Get("/api/customers", posHandler.SearchCustomers)
	pos.Get("/api/products", posHandler.SearchProducts)

	// Patient routes
	protected.Get("/patients", patientHandler.ListPatients)
	protected.Get("/patients/:id", patientHandler.GetPatient)
	protected.Post("/patients", patientHandler.CreatePatient)
	protected.Put("/patients/:id", patientHandler.UpdatePatient)
	protected.Post("/patients/:id/prescriptions", patientHandler.CreatePrescription)

	// Reminder routes
	protected.Get("/reminders", reminderHandler.ListReminders)

	// Inventory routes - Frames
	protected.Get("/frames", inventoryHandler.ListFrames)
	protected.Get("/frames/new", inventoryHandler.ShowFrameForm)
	protected.Get("/frames/:id/edit", inventoryHandler.ShowFrameForm)
	protected.Post("/frames", inventoryHandler.CreateFrame)
	protected.Put("/frames/:id", inventoryHandler.UpdateFrame)
	protected.Delete("/frames/:id", inventoryHandler.DeleteFrame)

	protected.Post("/frames/:id/images", inventoryHandler.UploadFrameImage)
	protected.Delete("/frames/:id/images", inventoryHandler.DeleteFrameImage)
	protected.Put("/frames/:id/images/reorder", inventoryHandler.ReorderFrameImages)

	// Inventory routes - Lenses
	protected.Get("/lenses", inventoryHandler.ListLenses)
	protected.Post("/lenses", inventoryHandler.CreateLens)
	protected.Put("/lenses/:id", inventoryHandler.UpdateLens)
	protected.Delete("/lenses/:id", inventoryHandler.DeleteLens)

	// Inventory routes - Lens Variants (Matrix)
	protected.Get("/lenses/:id/variants", inventoryHandler.GetLensVariants)
	protected.Put("/lenses/:id/variants", inventoryHandler.UpdateLensVariants)

	// Lab Tracking routes
	protected.Get("/lab", labHandler.LabTrackingPage)
	protected.Get("/lab/:id", labHandler.LabOrderDetail)
	protected.Post("/lab/advance-status", labHandler.AdvanceLabStatus)
	protected.Get("/api/lab-orders", labHandler.GetLabOrders)

	protected.Get("/invoices/:id/download", invoiceHandler.DownloadInvoice)
	protected.Get("/invoices/:id/receipt", invoiceHandler.PrintReceipt)

	// Stock Alert routes
	protected.Get("/stock-alerts", alertHandler.StockAlertsPage)
	protected.Get("/api/alerts/count", alertHandler.GetAlertCount)

	// Prescription API routes
	protected.Get("/api/patients/:id/prescriptions", prescriptionHandler.GetPrescriptionHistory)

	// Export routes
	protected.Get("/export/patients", exportHandler.ExportPatients)
	protected.Get("/export/orders", exportHandler.ExportOrders)
	protected.Get("/export/frames", exportHandler.ExportFrames)
	protected.Get("/export/prescriptions/:id", exportHandler.ExportPrescription)

	// Supplier routes
	protected.Get("/suppliers", supplierHandler.ListSuppliers)
	protected.Get("/suppliers/new", supplierHandler.ShowSupplierForm)
	protected.Get("/suppliers/:id/edit", supplierHandler.ShowSupplierForm)
	protected.Post("/suppliers", supplierHandler.CreateSupplier)
	protected.Put("/suppliers/:id", supplierHandler.UpdateSupplier)
	protected.Delete("/suppliers/:id", supplierHandler.DeleteSupplier)

	// Loyalty routes
	protected.Get("/loyalty", loyaltyHandler.ListAccounts)
	protected.Get("/api/loyalty/:customer_id", loyaltyHandler.GetAccount)
	protected.Post("/api/loyalty/:customer_id/adjust", loyaltyHandler.AdjustPoints)
	protected.Post("/api/loyalty/:customer_id/redeem", loyaltyHandler.RedeemPoints)
	protected.Get("/api/loyalty/discount", loyaltyHandler.GetTierDiscount)

	protected.Get("/profile", appHandler.Profile)
	protected.Put("/profile", appHandler.UpdateProfile)
	protected.Put("/profile/password", appHandler.UpdatePassword)

	// Upload (tenant-scoped)
	protected.Post("/upload", uploadHandler.Upload)

	// Admin-only routes (tenant-scoped)
	admin := app.Group("/admin", middlewares.AdminRequired(store))
	admin.Use(tenantMiddleware.Resolve())
	admin.Use(trialMiddleware.CheckTrial())
	admin.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Admin dashboard",
		})
	})
}

// SetupCSRFMiddleware sets up the CSRF middleware
func SetupCSRFMiddleware(store *session.Store, secret string) *middlewares.CSRFMiddleware {
	config := middlewares.DefaultCSRFConfig(secret)
	config.Secure = false // Set to true in production with HTTPS
	config.SameSite = "Lax"
	return middlewares.NewCSRFMiddleware(store, config)
}

// SetupMailerService sets up the mailer service
func SetupMailerService(smtpHost string, smtpPort int, smtpUser, smtpPass, fromEmail, fromName string) *services.MailerService {
	return services.NewMailerService(smtpHost, smtpPort, smtpUser, smtpPass, fromEmail, fromName)
}

// SetupPasswordResetHandler sets up the password reset handler
func SetupPasswordResetHandler(
	mailerService *services.MailerService,
	userService *services.UserService,
	store *session.Store,
	inertiaService *services.InertiaService,
	appURL string,
) *handlers.PasswordResetHandler {
	return handlers.NewPasswordResetHandler(
		mailerService,
		userService,
		store,
		inertiaService,
		appURL,
	)
}

// GetAppURL returns the application URL based on environment
func GetAppURL(appPort string, appEnv string) string {
	if appEnv == "production" {
		return "https://yourdomain.com"
	}
	return fmt.Sprintf("http://localhost:%s", appPort)
}

// SetupOnboardingHandler sets up the onboarding handler
func SetupOnboardingHandler(
	authService *services.AuthService,
	userService *services.UserService,
	tenantDBMgr *services.TenantDBManager,
	sessionStore *session.Store,
	inertiaService *services.InertiaService,
	subscriptionService *services.SubscriptionService,
	masterDB *sql.DB,
	cfg *config.Config,
) *handlers.OnboardingHandler {
	return handlers.NewOnboardingHandler(
		authService,
		userService,
		tenantDBMgr,
		sessionStore,
		inertiaService,
		subscriptionService,
		masterDB,
		cfg,
	)
}

// SetupBuyHandler sets up the buy handler
func SetupBuyHandler(
	sessionStore *session.Store,
	inertiaService *services.InertiaService,
	subscriptionService *services.SubscriptionService,
	masterDB *sql.DB,
) *handlers.BuyHandler {
	return handlers.NewBuyHandler(
		sessionStore,
		inertiaService,
		subscriptionService,
		masterDB,
	)
}

// SetupTrialMiddleware sets up the trial middleware
func SetupTrialMiddleware(masterDB *sql.DB) *middlewares.TrialMiddleware {
	return middlewares.NewTrialMiddleware(masterDB)
}
