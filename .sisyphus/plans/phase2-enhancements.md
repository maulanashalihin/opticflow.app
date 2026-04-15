# OpticFlow Phase 2: Feature Enhancements

## TL;DR
> **12 features** untuk enhance OpticFlow dari MVP ke production-ready SaaS
> **Parallel execution**: Wave 1-4, max 4 tasks per wave
> **Critical path**: Dashboard Analytics → Customer Recall → Prescription Timeline → PDF Invoice

---

## Context

### Original Request
User meminta semua 12 fitur enhancement yang diusulkan dalam Phase 2 planning.

### Interview Summary
- **Dashboard Analytics** (#1 priority) - Owner butuh lihat angka setiap hari
- **Customer Recall System** (#2 priority) - Revenue generator via follow-up reminders
- **Prescription Timeline** - Killer feature yang competitor ndak punya
- **PDF Invoice** - Professional invoice generation
- **Stock Alerts** - Low stock notifications
- **Barcode/QR** - Barcode generation untuk POS speed
- **Data Export** - Excel/PDF export
- **Multi-Photo** - Product photo upload
- **Supplier Management** - Supplier database + PO
- **Loyalty Program** - Points system
- **Customer Portal** - Self-service portal
- **Multi-Branch** - Multi-location support

---

## Work Objectives

### Core Objective
Transform OpticFlow dari MVP menjadi feature-complete optical shop management system yang bikin user mau bayar dan tidak pindah.

### Concrete Deliverables
12 features, organized in 4 waves of parallel execution.

### Definition of Done
- [ ] `go build ./...` passes with 0 errors
- [ ] `npm run build` passes with 0 errors
- [ ] Every feature has at least one working page/endpoint
- [ ] All new features follow existing codebase patterns

---

## Execution Strategy

### Wave 1 (Start Immediately - Analytics + Quick Wins)
- Task 1: Dashboard Analytics (chart.js, query aggregates)
- Task 2: Customer Recall System (reminders page, WA integration)
- Task 3: PDF Invoice Generator (html-pdf, professional template)
- Task 4: Stock Alert System (threshold alerts, dashboard widget)

### Wave 2 (After Wave 1 - Visual + Data)
- Task 5: Prescription Timeline (per-customer history + chart)
- Task 6: Barcode/QR Generation (product QR codes)
- Task 7: Data Export (Excel/PDF export)
- Task 8: Multi-Photo Upload (product images)

### Wave 3 (After Wave 2 - Business Logic)
- Task 9: Supplier Management (supplier CRUD + PO)
- Task 10: Loyalty Program (points system + tiers)

### Wave 4 (After Wave 3 - Expansion)
- Task 11: Customer Portal (self-service login)
- Task 12: Multi-Branch Dashboard (branch switching + comparison)

### Final Verification Wave
- Task F1: Plan compliance audit
- Task F2: Code quality review
- Task F3: Build + integration test
- Task F4: Scope fidelity check

---

## TODOs

- [x] 1. Dashboard Analytics Page

  **What to do**:
  - Create `app/handlers/analytics.go` with analytics query endpoints
  - Create `app/services/analytics.go` with business logic
  - Create `frontend/src/pages/app/Dashboard.svelte` revamp with charts
  - Add Chart.js or ApexCharts dependency
  - Create backend endpoints: `/pos/api/analytics/sales`, `/pos/api/analytics/top-products`, `/pos/api/analytics/customer-stats`
  - Show: today's revenue, weekly trend, top 5 frames, customer repeat rate, peak hours

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 1 with Tasks 2, 3, 4)
  - **Blocks**: None

  **References**:
  - `frontend/src/pages/app/Dashboard.svelte` (existing - needs revamp)
  - `app/handlers/order.go` (pattern for API handlers)
  - `app/repositories/order.repository.go` (query patterns)

  **Acceptance Criteria**:
  - [ ] Dashboard shows real data from database (today's sales, weekly trend)
  - [ ] Top 5 products chart renders
  - [ ] Customer repeat rate calculation works
  - [ ] `npm run build` passes
  - [ ] `go build ./...` passes

- [x] 2. Customer Recall System

  **What to do**:
  - Create `app/handlers/reminder.go` with reminder endpoints
  - Create `app/services/reminder.go` with recall logic (contact lens 3-month, prescription 1-year, warranty 6-month)
  - Create `frontend/src/pages/app/Reminders.svelte` - list of customers needing follow-up
  - Add WhatsApp click-to-chat button per reminder
  - Create backend endpoint to compute due reminders from order/prescription data

  **Recommended Agent Profile**:
  - **Category**: `deep`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 1 with Tasks 1, 3, 4)
  - **Blocks**: None

  **References**:
  - `frontend/src/lib/utils/whatsapp.ts` (WhatsApp helper)
  - `app/handlers/patient.go` (pattern for handler)
  - `app/repositories/patient.repository.go` (query patterns)

  **Acceptance Criteria**:
  - [ ] Reminders page shows customers needing follow-up
  - [ ] Contact lens reminder (3 months after purchase)
  - [ ] Prescription check reminder (12 months after last prescription)
  - [ ] One-click WhatsApp button per reminder
  - [ ] `npm run build` passes
  - [ ] `go build ./...` passes

- [x] 3. PDF Invoice Generator

  **What to do**:
  - Create `app/services/invoice.go` with PDF generation logic
  - Create `app/handlers/invoice.go` with download endpoint
  - Create invoice HTML template with professional styling
  - Add print/PDF button on Orders detail page
  - Support: print receipt (58mm thermal), download PDF invoice (A4), send via WhatsApp
  
  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 1 with Tasks 1, 2, 4)
  - **Blocks**: None

  **References**:
  - `app/handlers/order.go` (order data access)
  - `app/repositories/order.repository.go` (query patterns)

  **Acceptance Criteria**:
  - [ ] Invoice PDF endpoint returns valid PDF
  - [ ] Receipt print CSS for 58mm thermal
  - [ ] WhatsApp share button on invoice page
  - [ ] `go build ./...` passes

- [x] 4. Stock Alert System

  **What to do**:
  - Add `low_stock_threshold` column to frames/lenses tables (default 5 for frames, 10 for lenses)
  - Create `app/handlers/alert.go` with alert endpoints
  - Create `app/services/alert.go` with threshold logic
  - Create `frontend/src/pages/app/StockAlerts.svelte` - widget + page
  - Add alert badge on Dashboard and sidebar
  
  **Recommended Agent Profile**:
  - **Category**: `quick`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 1 with Tasks 1, 2, 3)
  - **Blocks**: None

  **References**:
  - `app/handlers/inventory.go` (inventory pattern)
  - `app/repositories/frame.repository.go` (frame data)
  - `app/repositories/lens.repository.go` (lens data)

  **Acceptance Criteria**:
  - [ ] Stock alerts appear when items below threshold
  - [ ] Alert badge on Dashboard
  - [ ] Alert page shows all low/out-of-stock items
  - [ ] `npm run build` passes
  - [ ] `go build ./...` passes

- [x] 5. Prescription Timeline

  **What to do**:
  - Enhance `PatientDetail.svelte` with timeline view
  - Add chart showing SPH/CYL changes over time
  - Auto-flag significant changes ("Meningkat signifikan")
  - Export prescription as PDF
  - Backend: endpoint to get prescription history for a customer

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 2 with Tasks 6, 7, 8)
  - **Blocks**: None

  **References**:
  - `frontend/src/pages/app/PatientDetail.svelte` (existing page to enhance)
  - `app/repositories/patient.repository.go` (patient data)

  **Acceptance Criteria**:
  - [ ] Timeline view shows all prescriptions chronologically
  - [ ] Chart displays SPH/CYL trend
  - [ ] Significant changes flagged
  - [ ] `npm run build` passes

- [x] 6. Barcode/QR Generation

  **What to do**:
  - Add QR code generation for each product (frame/lens)
  - Create `frontend/src/lib/utils/barcode.ts` utility
  - Add "Generate QR" button on product pages
  - QR code encodes: product ID + name for quick POS lookup
  - Future: scan QR at POS to add to cart

  **Recommended Agent Profile**:
  - **Category**: `quick`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 2 with Tasks 5, 7, 8)
  - **Blocks**: None

  **Acceptance Criteria**:
  - [ ] QR code generates per product
  - [ ] Print label functionality works
  - [ ] `npm run build` passes

- [x] 7. Data Export (Excel/PDF)

  **What to do**:
  - Create `app/handlers/export.go` with export endpoints
  - Create `app/services/export.go` with data formatting
  - Add Excel export to customers list, orders list, inventory list
  - Add PDF export for prescriptions
  - Frontend: "Export" button on each list page

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 2 with Tasks 5, 6, 8)
  - **Blocks**: None

  **Acceptance Criteria**:
  - [ ] Export customers to Excel works
  - [ ] Export orders to Excel works
  - [ ] Export prescriptions to PDF works
  - [ ] `go build ./...` passes

- [x] 8. Multi-Photo Upload for Products

  **What to do**:
  - Add `images` JSON column to frames table
  - Create upload endpoint for product photos
  - Create `frontend/src/components/ImageUpload.svelte` component
  - Add photo gallery to FrameForm and Frames pages
  - Auto-resize and compress images on upload

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 2 with Tasks 5, 6, 7)
  - **Blocks**: None

  **Acceptance Criteria**:
  - [ ] Multiple photos upload per frame
  - [ ] Image gallery on product page
  - [ ] Image compression works
  - [ ] `npm run build` passes

- [x] 9. Supplier Management

  **What to do**:
  - Create migration: `suppliers` table
  - Create `app/models/supplier.go`
  - Create `app/handlers/supplier.go`
  - Create `app/services/supplier.go`
  - Create `app/repositories/supplier.repository.go`
  - Create `frontend/src/pages/app/Suppliers.svelte` - CRUD page
  - Link suppliers to frames/lenses (brand → supplier mapping)

  **Recommended Agent Profile**:
  - **Category**: `deep`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 3 with Task 10)
  - **Blocks**: None

  **Acceptance Criteria**:
  - [ ] Suppliers CRUD works (create, read, update, delete)
  - [ ] Supplier page shows purchase history
  - [ ] `go build ./...` passes
  - [ ] `npm run build` passes

- [x] 10. Loyalty Program

  **What to do**:
  - Create migration: `loyalty_accounts` + `loyalty_transactions` tables
  - Create models, handlers, services, repositories
  - Create `frontend/src/pages/app/Loyalty.svelte` - loyalty management page
  - Auto-accrue points on order completion (1 point per Rp 10.000)
  - Tiers: Silver (0), Gold (5.000), Platinum (15.000)
  - Apply discount at POS based on tier

  **Recommended Agent Profile**:
  - **Category**: `deep`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 3 with Task 9)
  - **Blocks**: None

  **Acceptance Criteria**:
  - [ ] Points auto-accrued on order completion
  - [ ] Tier system works (Silver/Gold/Platinum)
  - [ ] Discount applied at POS based on tier
  - [ ] `go build ./...` passes
  - [ ] `npm run build` passes

- [x] 11. Public Order Tracking Page

  **What to do**:
  - Create public route `/track/:invoice_no` (no auth required)
  - Create `app/handlers/tracking.go` with public tracking endpoint
  - Create `app/services/tracking.go` with order lookup logic
  - Create `frontend/src/pages/public/OrderTracking.svelte` - clean, branded page
  - Show: order status progress bar, order details, estimated completion, WhatsApp contact button
  - Shareable via WhatsApp: "Cek status order Anda: https://toko.opticflow.app/track/INV-042567"
  - No login required - just invoice number

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 4 with Task 12)
  - **Blocks**: None

  **References**:
  - `app/handlers/order.go` (order data access pattern)
  - `app/repositories/order.repository.go` (query patterns)
  - `frontend/src/pages/app/LabOrderDetail.svelte` (status progress UI pattern)

  **Acceptance Criteria**:
  - [ ] Public URL `/track/INV-XXXXXX` works without login
  - [ ] Shows order status progress bar (pending → in_progress → quality_check → ready)
  - [ ] Shows order details (items, total, customer name)
  - [ ] WhatsApp button to contact store
  - [ ] Works on mobile (responsive)
  - [ ] `npm run build` passes
  - [ ] `go build ./...` passes

- [x] 12. Branch-Ready Schema (Migration Only, No UI)

  **What to do**:
  - Create migration: `branches` table (id, name, slug, address, phone, is_headquarters, is_active)
  - Seed default branch: id=1, name="Cabang Utama", is_headquarters=1
  - Add `branch_id` column to: orders, frames, lenses, order_items, prescriptions, patients (DEFAULT 1)
  - Create migration: `stock_transfers` table (for future stock movement between branches)
  - Add BranchID to Fiber context defaults (middleware sets branch_id=1 if not set)
  - NO branch switcher UI yet - just data structure ready for future activation
  - All existing data automatically assigned to branch_id=1 (cabang utama)

  **Why "Schema Only":**
  - 95% toko optik Indonesia = 1 cabang dulu
  - Adding branch_id NOW = easy migration (all existing data gets branch_id=1)
  - Adding branch_id LATER = painful migration (must retrofit all queries)
  - UI/switcher can be added later when demand exists

  **Recommended Agent Profile**:
  - **Category**: `quick`
  - **Skills**: []

  **Parallelization**:
  - **Can Run In Parallel**: YES (Wave 4 with Task 11)
  - **Blocks**: None

  **References**:
  - `migrations/` (existing migration pattern)
  - `app/services/tenant_db.go` (tenant DB pattern for reference)
  - `app/middlewares/tenant.go` (middleware pattern for context)

  **Acceptance Criteria**:
  - [ ] `branches` table created with seed data (cabang utama)
  - [ ] `branch_id` column added to orders, frames, lenses, order_items, prescriptions, patients
  - [ ] All existing data has branch_id=1
  - [ ] `stock_transfers` table created (empty, ready for future)
  - [ ] Middleware sets default branch_id in context
  - [ ] `go build ./...` passes
  - [ ] `npm run db:migrate` runs without error

---

## Final Verification Wave

- [x] F1. Plan Compliance Audit
- [x] F2. Code Quality Review
- [x] F3. Build + Integration Test
- [x] F4. Scope Fidelity Check

---

## Commit Strategy

- 1: `feat(analytics): dashboard analytics page with charts`
- 2: `feat(reminders): customer recall system with WA integration`
- 3: `feat(invoice): PDF invoice generation`
- 4: `feat(alerts): stock alert system`
- 5: `feat(prescriptions): timeline view with charts`
- 6: `feat(barcode): QR code generation for products`
- 7: `feat(export): data export to Excel/PDF`
- 8: `feat(photos): multi-photo upload for products`
- 9: `feat(suppliers): supplier management CRUD`
- 10: `feat(loyalty): points-based loyalty program`
- 11: `feat(portal): customer self-service portal`
- 12: `feat(branches): multi-branch dashboard`

## Success Criteria

- [ ] All 12 features have working pages/endpoints
- [ ] `go build ./...` passes
- [ ] `npm run build` passes
- [ ] No regressions in existing features