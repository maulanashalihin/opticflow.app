## POS Kasir Page Implementation Learnings

### Architecture
- Multi-tenant: Each tenant gets its own SQLite DB via TenantDBManager.GetDB(slug)
- Tenant slug comes from c.Locals("tenant_slug") set by TenantMiddleware
- POS routes are under `/pos` group (not `/app`) with AuthRequired + CSRF + Tenant + Trial middleware
- Sidebar links updated from `/app` to `/pos` to match route structure

### Backend Patterns
- Handlers use inertiaService.Render() for Inertia responses
- Repositories use Squirrel query builder with squirrel.StatementBuilder.PlaceholderFormat(squirrel.Question)
- Services get tenant DB via TenantDBManager, create repos per-request
- OrderService.EnsureTenantSchema() handles schema migration for existing tenant DBs (ALTER TABLE with error swallowing for existing columns)

### Frontend Patterns
- Svelte 5 with $state, $derived, $props, $effect
- AppLayout accepts show_billing_panel prop (default true) to conditionally show BillingPanel
- POS page includes its own billing panel inline (not using AppLayout's default one)
- In Svelte 5, use onclick={(e) => e.stopPropagation()} instead of onclick|stopPropagation
- svelte-ignore comments are necessary for a11y directive suppression on dropdown containers

### Key Files Created/Modified
- app/models/order.go - Order, OrderItem, Prescription, Customer models + DTOs
- app/repositories/order.repository.go - Squirrel-based order repository
- app/services/order.go - Order service with tenant DB management
- app/handlers/pos.go - POS handler (Index, CreateOrder, SearchCustomers, SearchProducts)
- app/handlers/onboarding.go - Updated tenant schema (prescriptions table, updated orders/order_items)
- frontend/src/pages/app/Pos.svelte - Full POS page with 3-panel layout
- frontend/src/layouts/AppLayout.svelte - Added show_billing_panel prop
- frontend/src/components/Sidebar.svelte - Updated nav links from /app to /pos
- routes/web.go - Added POSHandler to Handlers struct, updated setupAppRoutes signature
- main.go - Wired OrderService and POSHandler