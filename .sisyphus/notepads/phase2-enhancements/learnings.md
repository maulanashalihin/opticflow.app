# Stock Alert System - Implementation Learnings

## Pattern Used

### Backend Architecture (Following Existing Conventions)

**Repository Layer** (`app/repositories/alert.repository.go`):
- Uses Squirrel query builder for SQL construction
- Returns `models.StockAlert` struct with type discrimination (frame/lens)
- Queries both `frames` table and `lens_variants` table
- Provides count function for dashboard badge

**Service Layer** (`app/services/alert.go`):
- Manages tenant DB connections via `TenantDBManager`
- Implements threshold logic:
  - Frames: threshold = 5 (default)
  - Lenses: threshold = 10 (default)
- Sets alert status: "critical" (stock=0) or "low" (stock≤threshold)
- Supports filtering by type (all/frames/lenses)

**Handler Layer** (`app/handlers/alert.go`):
- Follows existing handler pattern with `getTenantSlug()` helper
- Two endpoints:
  - `StockAlertsPage` - renders Inertia page with alert list
  - `GetAlertCount` - JSON API for dashboard badge

**Model** (`app/models/inventory.go`):
- Added `StockAlert` struct with fields:
  - `Type`: "frame" or "lens"
  - `Name`: computed display name
  - `Status`: "critical" or "low"
  - `Threshold`: applied threshold value

### Frontend Pattern (Svelte 5)

**StockAlerts.svelte**:
- Uses Inertia router for filter navigation
- Dynamic icon selection based on alert type/status
- Filter buttons with active state styling
- Empty state when no alerts
- Fly animations for list items

**Dashboard.svelte Update**:
- Added `alertCount` state
- Fetches count via `/app/api/alerts/count` on load
- Clickable metric card linking to `/app/stock-alerts`
- Color-coded based on count (red if > 0, teal if 0)

### Route Registration

**routes/web.go**:
- Added `Alert` handler to `Handlers` struct
- Updated `setupAppRoutes` signature
- Registered two routes:
  - `GET /app/stock-alerts` - page render
  - `GET /app/api/alerts/count` - JSON API

**main.go**:
- Wired dependency injection:
  ```go
  Alert: handlers.NewAlertHandler(
    services.NewAlertService(tenantDBMgr),
    inertiaService,
    sessionStore,
  )
  ```

## Key Implementation Details

1. **Threshold Constants**: Defined in service layer (`DefaultFrameThreshold=5`, `DefaultLensThreshold=10`)

2. **Status Logic**: 
   - Critical: stock == 0
   - Low: stock > 0 && stock <= threshold

3. **Lens Variant Handling**: Lens alerts are per-variant (SPH/CYL combination), not per-lens-type

4. **Inertia Pattern**: Alert page follows existing Inertia pattern - initial HTML load, subsequent JSON navigation

5. **Dashboard Integration**: Alert count fetched in parallel with other analytics data via `Promise.all()`

## Files Created/Modified

**Created**:
- `app/repositories/alert.repository.go`
- `app/services/alert.go`
- `app/handlers/alert.go`
- `frontend/src/pages/app/StockAlerts.svelte`

**Modified**:
- `app/models/inventory.go` (added StockAlert model)
- `frontend/src/pages/app/Dashboard.svelte` (added alert badge)
- `routes/web.go` (added routes)
- `main.go` (wired dependencies)

## Build Verification

- ✅ `go build ./...` succeeds
- ✅ `npm run build` succeeds
- ✅ No LSP errors in new Go files
- ⚠️ StockAlerts.svelte has LSP warning (Svelte 5 syntax false positive)
