# App Pages

**Generated:** 2026-04-11
**Location:** `frontend/src/pages/app/`
**Purpose:** Core application UI components for authenticated tenant users

## OVERVIEW
18 Svelte 5 pages handling POS, patient management, inventory (frames/lenses), lab tracking, and admin settings.

## WHERE TO LOOK
| Feature | Files | Notes |
|---------|-------|-------|
| Point of Sale | `Pos.svelte` | Cart management, customer selection, WhatsApp receipt |
| Patient Management | `Patients.svelte`, `PatientDetail.svelte` | CRUD + lifetime prescription history |
| Inventory - Frames | `Frames.svelte`, `FrameForm.svelte` | Standard product CRUD with image upload |
| Inventory - Lenses | `Lenses.svelte`, `LensMatrix.svelte` | SPH/CYL matrix grid for variant stock |
| Lab Operations | `LabOrderDetail.svelte`, `LabTracking.svelte` | Status tracking, order details |
| Loyalty Program | `Loyalty.svelte` | Tier management, points redemption |
| Admin | `Roles.svelte`, `Profile.svelte`, `Reminders.svelte` | RBAC, user settings, automated reminders |
| Dashboard | `Dashboard.svelte` | Revenue metrics, sales trends (Chart.js) |
| Suppliers | `Suppliers.svelte`, `SupplierForm.svelte` | Supplier CRUD |
| Orders | `Orders.svelte` | Order list view |
| Stock Alerts | `StockAlerts.svelte` | Low inventory notifications |

## CONVENTIONS
- **State Management:** Use `$state()` for reactive state, `$derived()` for computed values, `$props()` for component inputs
- **Form Submissions:** Inline `getCsrfToken()` helper for PUT/PATCH requests; `router.visit()` for navigation
- **Icons:** All icons from `lucide-svelte`
- **Transitions:** Use `fly` from `svelte/transition` for animations
- **Props Pattern:** Destructure with defaults: `let { prop = defaultValue }: Props = $props()`
- **Chart.js:** Registered via `registerables` in Dashboard

## ANTI-PATTERNS
- **Missing CSRF:** PUT/PATCH requests without `X-CSRF-Token` header will fail silently
- **Direct Fetch:** Use `router.visit()` for navigation, `fetch()` only for same-page updates
- **Matrix Mutations:** In `LensMatrix.svelte`, always clone variants array before modifying to trigger reactivity
