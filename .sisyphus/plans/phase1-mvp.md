# OpticFlow Phase 1 MVP — Vertical SaaS POS for Optical Shops

## TL;DR

> **Quick Summary**: Build OpticFlow, a multi-tenant vertical SaaS POS for Indonesian optical shops, on top of the existing Go Fiber + Svelte 5 + Inertia.js + SQLite boilerplate. Strip boilerplate branding, add tenant resolution middleware, master+tenant DB architecture, onboarding flow, paywall/trial system, and the full POS app (kasir, inventory, CRM pasien, lab tracking) in Bahasa Indonesia with dark/light mode.
> 
> **Deliverables**:
> - Multi-tenant middleware + master/tenant DB architecture
> - Rebranded auth (OpticFlow, teal/navy/amber) with onboarding wizard
> - Hard paywall (/buy) + 14-day trial + view-only after expiry
> - POS kasir 3-panel layout (per design.html)
> - Inventory: Frame CRUD + Lens SPH×CYL matrix grid
> - CRM: Patient search + prescription history
> - Lab order tracking (4 statuses)
> - Receipt printing (browser thermal)
> - Dark/light mode throughout
> - Bahasa Indonesia UI
> 
> **Estimated Effort**: Large (8-10 focused work sessions)
> **Parallel Execution**: YES — 5 waves
> **Critical Path**: Task 1 (Multi-tenant infra) → Task 4 (Auth rebuild) → Task 8/9/10 (POS pages) → Task 13 (Paywall) → Task 14 (Integration) → F1-F4

---

## Context

### Original Request
Build OpticFlow — a vertical SaaS POS for Indonesian optical shops. The existing Go Fiber + Svelte 5 + Inertia.js + SQLite boilerplate (Laju Go) needs to be transformed into a multi-tenant optical POS application with onboarding, paywall, trial system, and full POS functionality.

### Interview Summary
**Key Discussions**:
- Architecture: Multi-tenant with master DB + per-tenant SQLite files, subdomain-based routing
- Customer journey: Landing → Register → Onboarding → /buy (hard paywall) → 14-day trial → tenant app
- All UI: Inertia.js + Svelte 5 + TailwindCSS, Bahasa Indonesia, dark/light mode required
- Design reference: design.html (Teal/Navy/Amber, Plus Jakarta Sans, Lucide icons, 3-panel POS)
- Auth: Rebuild auth files for multi-tenant, keep Google OAuth
- Onboarding: Medium (store name, slug, address, phone)
- Payment: Manual transfer + admin approve (no gateway in Phase 1)
- Trial expiry: View-only (no new transactions) + upgrade banner
- Landing page: Minimal, focus on app first

**Research Findings**:
- Current boilerplate has 2 DB tables (users, sessions), 6 frontend pages, zero multi-tenant support
- Session struct stores only `{UserID, Email, Role}` — no tenant context
- DarkModeToggle component already exists
- In-memory password reset tokens and rate limiters (lost on restart)
- Hardcoded redirects to `/app`, `/login` everywhere
- Design mismatch: app.css uses orange (#f97316), design.html uses teal (#14b8a6)
- No layout system — Header.svelte imported directly into each page

### Metis Review
**Identified Gaps** (addressed):
- **Subdomain dev setup**: Will use `/etc/hosts` with `*.opticflow.test` + custom middleware for dev
- **Session domain**: Must set `Domain=.opticflow.app` for subdomain auth — addressed in middleware task
- **Inertia + subdomains**: Subdomain transitions must be full page redirects, not Inertia navigations — documented as guardrail
- **Tenant DB pool**: On-demand open/close with idle timeout, not permanent pool per tenant — addressed in infra task
- **Google OAuth**: Always redirect to portal domain, then redirect to tenant subdomain — documented in auth task
- **SPH/CYL ranges**: Standard ranges with 0.25 increments, sparse storage (only populated cells) — addressed in inventory task
- **User ↔ tenant**: Phase 1 assumes 1 user = 1 tenant (simplest model). Multi-tenant users deferred to Phase 2
- **Invoice format**: `INV-{YYMM}-{0001}` auto-generated per tenant — addressed in POS task
- **View-only after trial**: Block create/update/delete actions, allow read — addressed in paywall task

---

## Work Objectives

### Core Objective
Transform the Laju Go boilerplate into OpticFlow — a multi-tenant vertical SaaS POS for Indonesian optical shops — with full Phase 1 MVP functionality.

### Concrete Deliverables
- Multi-tenant middleware resolving `{slug}.opticflow.app` to tenant DB
- Master DB schema: `users`, `tenants`, `subscriptions` tables
- Tenant DB schema: `customers`, `prescriptions`, `orders`, `order_items`, `frames`, `lenses`, `lens_variants`, `payments`
- Rebranded register/login pages (OpticFlow, teal/navy, dark/light)
- Onboarding wizard: nama toko, slug, alamat, no telepon
- /buy paywall page with pricing cards (Starter Rp99K, Pro Rp149K)
- Trial system: 14 days full access → view-only + upgrade banner
- POS kasir page (3-panel: sidebar, main content, billing panel)
- Patient CRM: search, detail, prescription history
- Inventory: Frame CRUD, Lens matrix grid (SPH×CYL)
- Lab order tracking: 4 status workflow
- Receipt printing: thermal 58mm format via browser
- Dark/light mode toggle throughout

### Definition of Done
- [ ] `npm run build` succeeds with 0 errors
- [ ] `go build ./...` succeeds with 0 errors
- [ ] Subdomain routing works: `{slug}.opticflow.test:8080/pos` serves tenant app
- [ ] Portal routing works: `opticflow.test:8080/` serves landing, `opticflow.test:8080/register` serves auth
- [ ] Register → onboarding → tenant DB created → redirect to `{slug}.opticflow.test/pos`
- [ ] /buy page shows pricing, manual transfer instructions
- [ ] Expired trial = view-only mode with upgrade banner
- [ ] POS page renders with 3-panel layout matching design.html visual style
- [ ] Customer CRUD works within tenant DB (no cross-tenant data leak)
- [ ] Lens matrix grid accepts SPH/CYL values with 0.25 step
- [ ] Lab order status can be advanced through all 4 states
- [ ] Dark mode toggle works on all pages
- [ ] All UI in Bahasa Indonesia

### Must Have
- Multi-tenant architecture (master DB + per-tenant SQLite)
- Subdomain-based tenant resolution
- Auth with Google OAuth (portal → redirect to tenant)
- Onboarding wizard
- Hard paywall + 14-day trial
- POS kasir (3-panel)
- Frame CRUD + Lens matrix
- Patient CRM + prescription
- Lab tracking (4 statuses)
- Dark/light mode
- Bahasa Indonesia UI

### Must NOT Have (Guardrails)
- NO payment gateway integration (Midtrans/Xendit) — manual transfer only
- NO WhatsApp integration — Phase 2
- NO RBAC beyond basic owner role — Phase 2
- NO financial reports/analytics — Phase 3
- NO multi-branch per tenant — one tenant = one shop
- NO real-time features (WebSocket, SSE) — Inertia polling only
- NO premature optimization for 500+ tenants — start simple, add LRU eviction later
- NO renaming Go module path from `laju-go` — import paths will break
- NO over-engineering tenant DB pool — open/close on-demand with idle timeout
- NO Inertia client-side navigation across subdomain boundaries — always full page redirect

---

## Verification Strategy

> **ZERO HUMAN INTERVENTION** — ALL verification is agent-executed. No exceptions.

### Test Decision
- **Infrastructure exists**: NO (no test files, but vitest + testing-library installed)
- **Automated tests**: NO (this is MVP, speed priority. Agent QA scenarios suffice.)
- **Framework**: none
- **If tests added later**: follow existing vitest + @testing-library/svelte setup

### QA Policy
Every task MUST include agent-executed QA scenarios.
Evidence saved to `.sisyphus/evidence/task-{N}-{scenario-slug}.{ext}`.

- **Frontend/UI**: Use Playwright (playwright skill) — Navigate, interact, assert DOM, screenshot
- **Backend API**: Use Bash (curl) — Send requests, assert status + response fields
- **Database**: Use Bash (sqlite3) — Query DBs, assert data presence
- **Build verification**: Use Bash — `go build ./...` and `npm run build` must succeed

---

## Execution Strategy

### Parallel Execution Waves

```
Wave 1 (Foundation — must complete first, blocks everything):
├── Task 1: Multi-tenant infra (middleware, DB manager, session scoping) [deep]
├── Task 2: Master DB schema + migrations [quick]
├── Task 3: Brand swap + color system (teal/navy/amber, dark/light mode) [quick]
└── Task 4: Auth rebuild (register, login, Google OAuth, onboarding) [deep] — depends: T1, T2

Wave 2 (Core app — parallel after Wave 1):
├── Task 5: Svelte layout system (AppLayout, PublicLayout, sidebar, header) [visual-engineering]
├── Task 6: Landing page (minimal, OpticFlow-branded) [quick]
├── Task 7: Paywall + trial system (/buy page, trial middleware, view-only mode) [deep] — depends: T4
├── Task 8: POS kasir page (3-panel layout, customer search, cart, billing) [visual-engineering] — depends: T5
└── Task 9: Patient CRM page (search, detail, prescription form) [visual-engineering] — depends: T5

Wave 3 (Domain features — parallel after Wave 2):
├── Task 10: Inventory pages (Frame CRUD, Lens matrix grid SPH×CYL) [visual-engineering] — depends: T5
├── Task 11: Lab tracking page (order list, status changes, detail view) [unspecified-high] — depends: T8
├── Task 12: Receipt printing (thermal 58mm CSS, browser print) [quick] — depends: T8
└── Task 13: Tenant DB schema + backend CRUD APIs (frames, lenses, customers, orders, prescriptions) [deep] — depends: T1, T2

Wave 4 (Integration + Polish — after core features):
├── Task 14: End-to-end flow integration (register → onboarding → POS → checkout) [deep] — depends: T7, T8, T13
├── Task 15: Dark/light mode implementation across all pages [visual-engineering] — depends: T3, T5
└── Task 16: Indonesian language pass (all UI strings to Bahasa Indonesia) [unspecified-high] — depends: T5-T12

Wave FINAL (After ALL tasks — 4 parallel reviews, then user okay):
├── F1: Plan compliance audit (oracle)
├── F2: Code quality review (unspecified-high)
├── F3: Real manual QA (unspecified-high + playwright)
└── F4: Scope fidelity check (deep)
→ Present results → Get explicit user okay

Critical Path: T1 → T4 → T7, T1+T2 → T13 → T14
Parallel Speedup: ~55% faster than sequential
Max Concurrent: 5 (Waves 2 & 3)
```

### Dependency Matrix

| Task | Depends On | Blocks |
|------|-----------|--------|
| T1 | — | T4, T7, T13 |
| T2 | — | T4, T13 |
| T3 | — | T15 |
| T4 | T1, T2 | T7 |
| T5 | — | T8, T9, T10 |
| T6 | — | — |
| T7 | T4 | T14 |
| T8 | T5 | T11, T12 |
| T9 | T5 | T16 |
| T10 | T5 | T16 |
| T11 | T8 | T14 |
| T12 | T8 | — |
| T13 | T1, T2 | T14 |
| T14 | T7, T8, T13 | F1-F4 |
| T15 | T3, T5 | F1-F4 |
| T16 | T5-T12 | F1-F4 |

### Agent Dispatch Summary

- **Wave 1**: 4 — T1 `deep`, T2 `quick`, T3 `quick`, T4 `deep`
- **Wave 2**: 5 — T5 `visual-engineering`, T6 `quick`, T7 `deep`, T8 `visual-engineering`, T9 `visual-engineering`
- **Wave 3**: 4 — T10 `visual-engineering`, T11 `unspecified-high`, T12 `quick`, T13 `deep`
- **Wave 4**: 3 — T14 `deep`, T15 `visual-engineering`, T16 `unspecified-high`
- **FINAL**: 4 — F1 `oracle`, F2 `unspecified-high`, F3 `unspecified-high`, F4 `deep`

---

## TODOs

- [x] 1. Multi-tenant Infrastructure (middleware, DB manager, session scoping) ✅ COMPLETED

  **What to do**:
  - Create `app/middlewares/tenant.go`: Fiber middleware that extracts tenant slug from Host header (`{slug}.opticflow.app` or `{slug}.opticflow.test` for dev), loads tenant from master DB, sets `tenant_slug` and `*sql.DB` in `c.Locals()`. Invalid/missing slug → redirect to portal domain or 404.
  - Create `app/services/tenant_db.go`: `TenantDBManager` struct that opens/closes tenant SQLite DBs on-demand. Store `*sql.DB` connections in a map with mutex. Add idle timeout (5 min) to close unused connections. Method `GetDB(slug string) (*sql.DB, error)` returns tenant DB, creates it if not exists.
  - Add `tenant_slug` and `tenant_id` to `SessionData` struct in `app/session/session.go`. Update session get/set to include tenant context.
  - Create `app/config/config.go` additions: `APP_DOMAIN` (default `opticflow.test` for dev) and `PORTAL_DOMAIN` config from env.
  - Update `main.go`: Add `APP_DOMAIN` and `PORTAL_DOMAIN` to config. Wire tenant middleware into Fiber app chain before auth middleware.
  - Create `data/tenants/` directory with `.gitkeep`.
  - Create helper function `GetTenantURL(slug, path string) string` that generates proper subdomain URLs for production vs development.

  **Must NOT do**:
  - Do NOT build connection pool with LRU eviction yet — start simple
  - Do NOT rename Go module path from `laju-go`
  - Do NOT add RBAC or multi-tenant user support
  - Do NOT build WebSocket or SSE features

  **Recommended Agent Profile**:
  - **Category**: `deep`
  - **Skills**: []
  - **Reason**: Architecture decision with multi-file changes across Go middleware, services, session, and config. Requires careful understanding of Fiber middleware chain and SQLite connection management.

  **Parallelization**:
  - **Can Run In Parallel**: YES (with T2, T3 — they don't depend on each other, but T4 depends on this)
  - **Parallel Group**: Wave 1
  - **Blocks**: T4 (auth rebuild), T7 (paywall), T13 (backend CRUD)
  - **Blocked By**: None

  **References**:
  **Pattern References**:
  - `app/middlewares/auth.go:11-18` — Existing middleware pattern (AuthRequired, AdminRequired, Guest functions)
  - `app/session/session.go` — Current session struct and store implementation
  - `app/config/config.go` — Current config loading pattern (env vars)
  - `main.go:45-92` — Dependency injection wiring pattern
  - `routes/web.go:21-33` — Route setup and middleware application pattern

  **API/Type References**:
  - `app/session/session.go:SessionData` — Current struct that needs `tenant_slug` and `tenant_id` fields
  - `main.go:29-32` — DB initialization pattern to replicate per-tenant

  **Acceptance Criteria**:

  - [ ] Tenant middleware correctly resolves slug from `Host` header
  - [ ] Invalid subdomain returns redirect/404 as appropriate
  - [ ] TenantDBManager opens DB file at `data/tenants/{slug}.db` on first access
  - [ ] Session includes `tenant_slug` field
  - [ ] `go build ./...` succeeds

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Valid tenant subdomain resolves correctly
    Tool: Bash (curl)
    Preconditions: Server running on port 8080, test tenant DB exists at data/tenants/test-optik.db
    Steps:
      1. curl -s -o /dev/null -w "%{http_code}" -H "Host: test-optik.localhost" http://localhost:8080/pos
      2. Assert status code is 200 or 302 (authenticated redirect)
    Expected Result: Tenant subdomain resolves without error
    Failure Indicators: 404, 500, or redirect to portal domain
    Evidence: .sisyphus/evidence/task-1-tenant-resolve.txt

  Scenario: Invalid subdomain redirects to portal
    Tool: Bash (curl)
    Preconditions: Server running, no tenant DB for "nonexistent"
    Steps:
      1. curl -s -o /dev/null -w "%{http_code}" -H "Host: nonexistent.localhost" http://localhost:8080/
      2. Assert response is redirect to portal or 404
    Expected Result: Invalid tenant doesn't crash the server
    Failure Indicators: 500 error, panic, stack trace in logs
    Evidence: .sisyphus/evidence/task-1-invalid-tenant.txt

  Scenario: TenantDBManager opens and caches tenant DB
    Tool: Bash (sqlite3)
    Preconditions: Tenant "test-optik" registered in master DB
    Steps:
      1. Make request with Host: test-optik.localhost
      2. Check that data/tenants/test-optik.db file exists: `ls -la data/tenants/test-optik.db`
      3. Verify tables exist: `sqlite3 data/tenants/test-optik.db ".tables"`
    Expected Result: Tenant DB file created with proper schema
    Failure Indicators: File not found, empty DB, missing tables
    Evidence: .sisyphus/evidence/task-1-tenant-db-created.txt
  ```

  **Commit**: YES
  - Message: `feat(infra): add multi-tenant middleware and tenant DB manager`
  - Files: `app/middlewares/tenant.go`, `app/services/tenant_db.go`, `app/session/session.go`, `app/config/config.go`, `main.go`
  - Pre-commit: `go build ./...`

- [x] 2. Master DB Schema + Migrations ✅ COMPLETED

  **What to do**:
  - Create new Goose migration files in `migrations/`:
    - `0003_create_tenants_table.sql`: `tenants` table (id, name, slug UNIQUE, address, phone, owner_id REF users, status, plan, trial_starts_at, trial_ends_at, created_at, updated_at)
    - `0004_create_subscriptions_table.sql`: `subscriptions` table (id, tenant_id REF tenants, plan, status, started_at, expires_at, created_at)
    - Update `0001_create_users_table.sql`: Add `tenant_id` column (nullable, for future multi-tenant users in Phase 2). For Phase 1, each user belongs to one tenant.
  - Update `main.go` `runMigrations` to apply master DB migrations to `data/master.db` (not the old `data/app.db`). Keep backward compat by checking if `data/app.db` exists and migrating it.
  - Create empty `data/tenants/` directory with `.gitkeep`.

  **Must NOT do**:
  - Do NOT add multi-tenant user relationships (junction table) yet — Phase 2
  - Do NOT modify existing migration files (create new ones instead)
  - Do NOT add RBAC tables — Phase 2

  **Recommended Agent Profile**:
  - **Category**: `quick`
  - **Skills**: []
  - **Reason**: Straightforward SQL migration creation following existing pattern.

  **Parallelization**:
  - **Can Run In Parallel**: YES (with T1, T3)
  - **Parallel Group**: Wave 1
  - **Blocks**: T4 (auth rebuild needs tenant table), T13 (backend CRUD needs schema)
  - **Blocked By**: None

  **References**:
  **Pattern References**:
  - `migrations/0001_create_users_table.sql` — Existing Goose migration pattern (`-- +goose Up` / `-- +goose Down` markers)
  - `migrations/0002_create_sessions_table.sql` — Session table pattern
  - `main.go:228-239` — Migration runner pattern

  **Acceptance Criteria**:

  - [ ] `goose -dir migrations sqlite data/master.db up` runs without error
  - [ ] Tenants table has columns: id, name, slug (unique), address, phone, owner_id, status, plan, trial_starts_at, trial_ends_at
  - [ ] Subscriptions table has columns: id, tenant_id, plan, status, started_at, expires_at
  - [ ] Users table has new nullable `tenant_id` column
  - [ ] `data/tenants/` directory exists with `.gitkeep`

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Master DB migrations apply successfully
    Tool: Bash (goose + sqlite3)
    Preconditions: Goose installed, fresh data/master.db
    Steps:
      1. Run: goose -dir migrations sqlite data/master.db up
      2. Run: goose -dir migrations sqlite data/master.db status
      3. Check tables: sqlite3 data/master.db ".tables"
    Expected Result: All migrations applied, tables: users, sessions, tenants, subscriptions
    Failure Indicators: Migration error, missing table
    Evidence: .sisyphus/evidence/task-2-migrations.txt

  Scenario: Tenant slug uniqueness enforced
    Tool: Bash (sqlite3)
    Preconditions: Master DB with migrations applied
    Steps:
      1. Insert tenant: sqlite3 data/master.db "INSERT INTO tenants (name, slug, status) VALUES ('Test Optik', 'test-optik', 'trial');"
      2. Try duplicate slug: sqlite3 data/master.db "INSERT INTO tenants (name, slug, status) VALUES ('Another', 'test-optik', 'trial');" 2>&1
    Expected Result: Second insert fails with UNIQUE constraint error
    Failure Indicators: Second insert succeeds (slug not unique)
    Evidence: .sisyphus/evidence/task-2-slug-unique.txt
  ```

  **Commit**: YES
  - Message: `feat(db): add master DB schema and migration files`
  - Files: `migrations/0003_create_tenants_table.sql`, `migrations/0004_create_subscriptions_table.sql`
  - Pre-commit: `goose -dir migrations sqlite data/master.db status`

- [x] 3. Brand Swap + Color System (teal/navy/amber, dark/light mode foundation) ✅ COMPLETED

  **What to do**:
  - Replace orange brand colors in `frontend/src/app.css` with OpticFlow teal/navy/amber palette from `design.html`:
    - Primary: teal-500 (#14b8a6), teal-600 (#0d9488), teal-700 (#0f766e), teal-900 (#134e4a)
    - Secondary: navy-800 (#1e293b), navy-900 (#0f172a)
    - Accent: amber-500, amber-600, amber-700
  - Add dark mode CSS custom properties foundation using Tailwind `dark:` variant classes.
  - Replace all "Laju" / "VeloStack" text occurrences in frontend with "OpticFlow" / "OptiFlow".
  - Replace `<title>` tags in `templates/index.html` and `templates/inertia.html` with "OpticFlow".
  - Update SVG logo placeholder (the Laju logo) to use teal gradient instead of orange.
  - Add `Plus Jakarta Sans` font import to `frontend/src/app.css` (Google Fonts or self-hosted).
  - Replace all `orange-*` Tailwind classes in existing Svelte components with `teal-*` equivalents.
  - Replace "Sign In" → "Masuk", "Sign Up" → "Daftar", and other key English UI strings with Bahasa Indonesia equivalents (full i18n pass in T16, this task does branding + colors only).
  - Ensure `DarkModeToggle.svelte` is wired up to toggle `dark` class on `<html>` element and persist to `localStorage`.

  **Must NOT do**:
  - Do NOT redesign the entire UI yet — just colors, branding, and dark mode foundation
  - Do NOT create new pages (that's Wave 2+)
  - Do NOT remove functional components (DarkModeToggle, helpers, etc.)

  **Recommended Agent Profile**:
  - **Category**: `quick`
  - **Skills**: []
  - **Reason**: Color-and-text replacement across existing files. No complex logic.

  **Parallelization**:
  - **Can Run In Parallel**: YES (with T1, T2)
  - **Parallel Group**: Wave 1
  - **Blocks**: T15 (full dark/light mode pass)
  - **Blocked By**: None

  **References**:
  **Pattern References**:
  - `design.html:14-33` — Teal/Navy/Amber color palette definition via tailwind.config
  - `design.html:58-60` — Body classes: `bg-slate-50 text-slate-800` (light mode) with `dark:bg-slate-900 dark:text-slate-200` pattern
  - `frontend/src/components/DarkModeToggle.svelte` — Existing dark mode component
  - `frontend/src/app.css` — Current CSS entry (needs tailwind v4 @theme changes)

  **Acceptance Criteria**:

  - [ ] `npm run build` succeeds
  - [ ] No occurrences of "Laju" or "VeloStack" in frontend Svelte files
  - [ ] Design tokens match teal/navy/amber from design.html
  - [ ] DarkModeToggle switches `dark` class on `<html>` element
  - [ ] Plus Jakarta Sans font loads correctly

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Brand swap complete — no Laju/VeloStack references in source
    Tool: Bash (grep)
    Preconditions: Source code updated
    Steps:
      1. grep -r "Laju" frontend/src/ --include="*.svelte" --include="*.ts" --include="*.js" -l
      2. grep -r "VeloStack" frontend/src/ --include="*.svelte" --include="*.ts" --include="*.js" -l
      3. grep -r "orange-" frontend/src/pages/ --include="*.svelte" -l | head -5
    Expected Result: No Laju/VeloStack references. Orange classes replaced with teal equivalents.
    Failure Indicators: Files still containing old branding
    Evidence: .sisyphus/evidence/task-3-brand-swap.txt

  Scenario: Theme colors match design reference
    Tool: Playwright (playwright skill)
    Preconditions: Dev server running on localhost:8080
    Steps:
      1. Navigate to http://localhost:8080/login
      2. Take screenshot of login page
      3. Verify primary button color is teal (not orange)
    Expected Result: Teal color scheme visible
    Failure Indicators: Orange colors visible anywhere
    Evidence: .sisyphus/evidence/task-3-theme-colors.png
  ```

  **Commit**: YES
  - Message: `feat(ui): rebrand to OpticFlow teal/navy and dark/light mode tokens`
  - Files: `frontend/src/app.css`, all `.svelte` files with color changes, `templates/index.html`, `templates/inertia.html`
  - Pre-commit: `npm run build`

- [x] 4. Auth Rebuild (register, login, Google OAuth, onboarding) ✅ COMPLETED

  **What to do**:
  - **Empty and rebuild** `app/handlers/auth.go`: Multi-tenant auth with onboarding flow.
  - New routes in `routes/web.go`:
    - Portal routes (no subdomain): `GET /` (landing), `GET /register`, `POST /register`, `GET /login`, `POST /login`, `GET /auth/google`, `GET /auth/google/callback`, `GET /onboarding` (after register, before tenant created), `POST /onboarding` (create tenant + redirect to subdomain), `GET /buy` (paywall page)
    - Tenant routes (with subdomain): `GET /pos` (POS dashboard), all app routes
  - Register flow: Email/password → create user in master DB → redirect to `/onboarding` (not `/app`)
  - Onboarding flow: User fills store name, chooses slug, enters address & phone → validate slug availability → create tenant record in master DB → create tenant SQLite DB → redirect to `{slug}.{domain}/pos`
  - Google OAuth: Always callback to portal domain (`opticflow.app/auth/google/callback`) → look up user → if user has tenant: redirect to `{slug}.{domain}/pos` → if no tenant: redirect to `/onboarding`
  - Login flow: Auth → check if user has tenant → if yes: redirect to `{slug}.{domain}/pos` → if no: redirect to `/onboarding`
  - Session: Store `tenant_slug` and `tenant_id` in session data. On every request to tenant app, validate session tenant matches request host.
  - Rebuild `frontend/src/pages/auth/Register.svelte`: OpticFlow branding, teal colors, "Daftar" instead of "Create account", Bahasa Indonesia. Include Google OAuth button.
  - Rebuild `frontend/src/pages/auth/Login.svelte`: OpticFlow branding, "Masuk".
  - Create `frontend/src/pages/auth/Onboarding.svelte`: Multi-step form (store name → slug auto-generate → address & phone → create store button). Slug validation via `fetchWithCsrf('/api/check-slug')`.
  - Create `app/handlers/onboarding.go`: Handle onboarding form, create tenant, create tenant DB, redirect.
  - Add slug availability check endpoint: `GET /api/check-slug?slug=xxx` → returns `{available: true/false}`.

  **Must NOT do**:
  - Do NOT build the full onboarding wizard with logo upload (Phase 2)
  - Do NOT add RBAC — single owner role for Phase 1
  - Do NOT modify Google OAuth configuration mechanism (keep env vars)

  **Recommended Agent Profile**:
  - **Category**: `deep`
  - **Skills**: []
  - **Reason**: Multi-file auth rebuild touching handlers, routes, session, and 3 Svelte pages. Requires careful understanding of the multi-tenant routing and redirect flow.

  **Parallelization**:
  - **Can Run In Parallel**: NO — depends on T1 (multi-tenant infra) and T2 (master DB schema)
  - **Parallel Group**: Wave 1 (starts after T1+T2)
  - **Blocks**: T7 (paywall)
  - **Blocked By**: T1, T2

  **References**:
  **Pattern References**:
  - `app/handlers/auth.go:27-34` — Existing auth handler constructor pattern
  - `app/handlers/auth.go:37-41` — Inertia render pattern (`inertiaService.Render(c, "auth/Login", props)`)
  - `app/handlers/auth.go:51-74` — Register handler pattern (form parsing, error handling, session creation, redirect)
  - `app/services/auth.go` — Existing auth service (register, login, Google OAuth)
  - `routes/web.go:46-73` — Existing route setup pattern with middleware (Guest, AuthRequired)

  **API/Type References**:
  - `app/session/session.go` — Session struct to add tenant_slug, tenant_id
  - `app/models/dto.go` — DTO pattern for request/response structs

  **Acceptance Criteria**:

  - [ ] Register creates user in master DB, redirects to `/onboarding`
  - [ ] Onboarding creates tenant, creates tenant DB file, redirects to `{slug}.{domain}/pos`
  - [ ] Login checks tenant, redirects to correct subdomain
  - [ ] Google OAuth callback works on portal domain, redirects to tenant subdomain
  - [ ] Slug availability check endpoint works: `/api/check-slug?slug=xxx`
  - [ ] Session contains `tenant_slug` after login
  - [ ] `go build ./...` succeeds
  - [ ] `npm run build` succeeds

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Full register → onboarding → tenant creation flow
    Tool: Bash (curl)
    Preconditions: Server running, clean DB
    Steps:
      1. POST /register with name, email, password
      2. Assert redirect to /onboarding
      3. POST /onboarding with store_name, slug, address, phone
      4. Assert redirect to {slug}.{domain}/pos
      5. Check data/tenants/{slug}.db exists
      6. Check master DB tenants table has new row
    Expected Result: User registered, tenant created, DB file created
    Failure Indicators: Missing DB file, missing tenant row, wrong redirect
    Evidence: .sisyphus/evidence/task-4-register-onboard.txt

  Scenario: Duplicate slug rejection
    Tool: Bash (curl)
    Preconditions: Tenant "test-optik" already exists
    Steps:
      1. GET /api/check-slug?slug=test-optik
      2. Assert JSON response {"available": false}
      3. POST /onboarding with slug="test-optik"
      4. Assert error response with slug unavailable message
    Expected Result: Duplicate slug properly rejected
    Failure Indicators: Slug accepted despite collision
    Evidence: .sisyphus/evidence/task-4-slug-check.txt

  Scenario: Login redirects to correct tenant subdomain
    Tool: Bash (curl)
    Preconditions: User with tenant "test-optik" registered
    Steps:
      1. POST /login with email, password
      2. Assert redirect Location header contains "test-optik." subdomain
    Expected Result: Correct subdomain redirect
    Failure Indicators: Redirect to /app (old behavior), no subdomain
    Evidence: .sisyphus/evidence/task-4-login-redirect.txt

  Scenario: Invalid login shows error
    Tool: Bash (curl)
    Preconditions: Server running
    Steps:
      1. POST /login with wrong password
      2. Assert flash error message in response
    Expected Result: Error message displayed
    Failure Indicators: 500 error, no error feedback
    Evidence: .sisyphus/evidence/task-4-login-error.txt
  ```

  **Commit**: YES
  - Message: `feat(auth): rebuild auth for multi-tenant with onboarding flow`
  - Files: `app/handlers/auth.go`, `app/handlers/onboarding.go`, `routes/web.go`, `app/services/auth.go`, `app/session/session.go`, `frontend/src/pages/auth/Register.svelte`, `frontend/src/pages/auth/Login.svelte`, `frontend/src/pages/auth/Onboarding.svelte`
  - Pre-commit: `go build ./... && npm run build`

- Pre-commit: `go build ./... && npm run build`

- [x] 5. Svelte Layout System (AppLayout, PublicLayout, sidebar, header) ✅ COMPLETED

  **What to do**:
  - Create `frontend/src/layouts/AppLayout.svelte`: 3-section layout (sidebar nav, main content area, optional billing panel) matching `design.html` visual structure.
    - Sidebar: Collapsible (73px collapsed, 256px expanded) with OpticFlow logo, nav items (Kasir, Pasien, Stok Lensa, Pesanan Lab), user profile at bottom.
    - Header: Sticky top bar with page title, clock, invoice counter.
    - Dark mode: Full `dark:` variant support on all elements.
  - Create `frontend/src/layouts/PublicLayout.svelte`: Minimal layout for landing, auth, onboarding, and paywall pages. Full-width, no sidebar.
  - Create `frontend/src/components/Sidebar.svelte`: Left navigation panel with Lucide icons, active state highlighting, collapsible behavior. Nav items: Monitor (Kasir), Users (Pasien), LayoutGrid (Stok Lensa), ListTodo (Pesanan Lab).
  - Create `frontend/src/components/BillingPanel.svelte`: Right-side billing panel from `design.html` — subtotal, discount, total, payment type toggle (DP/Lunas), DP amount input, remaining balance, payment method buttons, notes textarea, action buttons (Cetak Struk, Simpan & Masuk Lab).
  - Remove `frontend/src/components/Header.svelte` (replaced by layout system).
  - Wire Inertia `createInertiaApp()` in `frontend/src/main.ts` to use layout resolution based on route (portal routes → PublicLayout, tenant routes → AppLayout).

  **Must NOT do**:
  - Do NOT implement the full POS functionality yet (just layout shell)
  - Do NOT remove functional existing components (DarkModeToggle, Button, Input)
  - Do NOT add routes that don't have handlers yet

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`/frontend-ui-ux`]
  - **Reason**: Layout system with responsive design, dark mode, and pixel-alignment with design.html reference. Requires UI/UX skill.

  **Parallelization**:
  - **Can Run In Parallel**: YES (no dependency on T1-T4)
  - **Parallel Group**: Wave 2
  - **Blocks**: T8 (POS page), T9 (CRM), T10 (Inventory), T15 (dark mode pass)
  - **Blocked By**: None (can use mock/placeholder data)

  **References**:
  **Pattern References**:
  - `design.html:61-144` — Sidebar layout, nav items, user profile section
  - `design.html:146-410` — Main content area with patient data, prescription, items
  - `design.html:413-556` — Billing panel layout (subtotal, discount, total, payment toggle, DP input, payment methods, notes, action buttons)
  - `frontend/src/components/Header.svelte` — Current header component (to be replaced by layout system)
  - `frontend/src/components/DarkModeToggle.svelte` — Existing dark mode toggle to integrate into sidebar

  **Acceptance Criteria**:

  - [ ] AppLayout renders 3-panel (sidebar, main, billing) matching design.html proportions
  - [ ] Sidebar collapses correctly on narrow screens
  - [ ] PublicLayout renders full-width with no sidebar
  - [ ] `npm run build` succeeds
  - [ ] Layout components use teal/navy/amber from design.html

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: AppLayout renders 3-panel structure
    Tool: Playwright (playwright skill)
    Preconditions: Dev server running, any tenant route reachable
    Steps:
      1. Navigate to tenant app URL (http://test-optik.localhost:8080/pos)
      2. Login if needed
      3. Assert sidebar exists with width ~256px (expanded) or ~73px (collapsed)
      4. Assert main content area exists
      5. Assert billing panel exists with width ~320px
      6. Take screenshot
    Expected Result: 3-panel layout matches design.html visual structure
    Failure Indicators: Layout broken, panels overlapping, wrong proportions
    Evidence: .sisyphus/evidence/task-5-app-layout.png

  Scenario: Dark mode toggle works in layout
    Tool: Playwright (playwright skill)
    Preconditions: App running, logged in
    Steps:
      1. Click dark mode toggle in sidebar
      2. Assert <html> element has class "dark"
      3. Assert background colors changed to dark variants
      4. Click again to toggle back to light
      5. Assert <html> element does NOT have class "dark"
    Expected Result: Smooth dark/light transition
    Failure Indicators: No visual change, class not toggling
    Evidence: .sisyphus/evidence/task-5-dark-mode-toggle.png
  ```

  **Commit**: YES
  - Message: `feat(ui): add Svelte layout system with sidebar and header`
  - Files: `frontend/src/layouts/AppLayout.svelte`, `frontend/src/layouts/PublicLayout.svelte`, `frontend/src/components/Sidebar.svelte`, `frontend/src/components/BillingPanel.svelte`, `frontend/src/main.ts`
  - Pre-commit: `npm run build`

- [x] 6. Landing Page (minimal, OpticFlow-branded) ✅ COMPLETED

  **What to do**:
  - Replace `templates/index.html` content with OpticFlow branding: Teal/navy color scheme, "Fokus Jualan Lensa, Bukan Pusing Ngurus Stok" tagline, feature highlights (POS Kasir, Manajemen Stok, Rekam Medis, Lab Tracking), CTA button "Mulai Gratis" linking to `/register`.
  - Replace the dynamic `{{.ViteServerURL}}` / `{{.MainCSS}}` template logic (keep this working for dev/prod).
  - Update `app/handlers/public.go` Index handler to render the OpticFlow landing page.
  - Page should be fully responsive and support dark mode via Tailwind `dark:` classes.
  - Use Lucide icons (already installed) for feature cards.
  - Include pricing section with Starter (Rp 99.000/bln) and Pro (Rp 149.000/bln) cards — these link to `/register`, not `/buy` (paywall is separate flow).

  **Must NOT do**:
  - Do NOT over-invest in landing page — minimal is fine
  - Do NOT add JavaScript animations beyond basic Tailwind transitions
  - Do NOT create separate Svelte components for the landing page (keep as template)

  **Recommended Agent Profile**:
  - **Category**: `quick`
  - **Skills**: []
  - **Reason**: Template replacement with branding. Straightforward HTML/CSS.

  **Parallelization**:
  - **Can Run In Parallel**: YES
  - **Parallel Group**: Wave 2
  - **Blocks**: None
  - **Blocked By**: None

  **References**:
  **Pattern References**:
  - `templates/index.html` — Current landing page template with Vite integration pattern
  - `design.html:13-34` — OpticFlow color palette (teal, navy, amber)
  - `app/handlers/public.go` — Current Index handler pattern

  **Acceptance Criteria**:

  - [ ] Landing page renders at `GET /` with OpticFlow branding
  - [ ] No "Laju" or "VeloStack" text on landing page
  - [ ] CTA "Mulai Gratis" button links to `/register`
  - [ ] Pricing section shows Starter and Pro plans
  - [ ] Dark mode works on landing page

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Landing page renders with OpticFlow branding
    Tool: Bash (curl)
    Preconditions: Server running
    Steps:
      1. curl -s http://localhost:8080/ | grep -c "OpticFlow"
      2. curl -s http://localhost:8080/ | grep -c "Laju\|VeloStack"
      3. curl -s http://localhost:8080/ | grep -c "Mulai Gratis"
    Expected Result: OpticFlow found (>=1), Laju/VeloStack found (0), CTA found (>=1)
    Failure Indicators: Old branding present, missing CTA
    Evidence: .sisyphus/evidence/task-6-landing.txt
  ```

  **Commit**: YES
  - Message: `feat(pages): add minimal OpticFlow landing page`
  - Files: `templates/index.html`, `app/handlers/public.go`
  - Pre-commit: `go build ./...`

- [x] 7. Paywall + Trial System (/buy page, trial middleware, view-only mode) ✅ COMPLETED

  **What to do**:
  - Create `app/middlewares/trial.go`: Fiber middleware that checks tenant's `trial_ends_at` and `subscription_status`. If trial expired → set `c.Locals("view_only", true)`. If subscription active → pass through.
  - Create `frontend/src/pages/buy/BuyPage.svelte`: Paywall page with:
    - Pricing cards (Starter Rp 99.000/bln, Pro Rp 149.000/bln) in teal/navy branding
    - Manual transfer instructions (BCA account number, confirmation steps)
    - "Coba Gratis 14 Hari" (Try Free 14 Days) secondary button
    - Dark mode support
  - Create `app/handlers/buy.go`: Handler for `/buy` page rendering and `/buy/confirm` POST for manual payment confirmation.
  - Add trial logic to onboarding: when tenant is created, set `trial_ends_at` to 14 days from now.
  - Implement view-only mode UI: When `view_only` is true in Inertia props, render upgrade banner at top of every page and disable all create/edit/delete buttons (gray out + tooltip "Upgrade untuk mengaktifkan").
  - Add `SubscriptionService` in `app/services/subscription.go`: Check trial status, calculate remaining days, handle manual payment confirmation.

  **Must NOT do**:
  - Do NOT integrate payment gateway (Midtrans/Xendit) — manual only
  - Do NOT build admin dashboard for payment approval — that's manually updating DB for MVP
  - Do NOT build invoice/billing history — Phase 2

  **Recommended Agent Profile**:
  - **Category**: `deep`
  - **Skills**: []
  - **Reason**: Cross-cutting middleware + service + page + trial logic. Requires coordination across Go middleware, handler, Svelte page, and Inertia props.

  **Parallelization**:
  - **Can Run In Parallel**: NO
  - **Parallel Group**: Wave 2
  - **Blocks**: T14 (integration)
  - **Blocked By**: T4 (auth rebuild needed for tenant context)

  **References**:
  **Pattern References**:
  - `app/middlewares/auth.go` — Existing middleware pattern (AuthRequired function)
  - `app/middlewares/rate-limit.go` — Middleware storing state in Fiber context
  - `app/handlers/public.go` — Handler pattern for page rendering

  **Acceptance Criteria**:

  - [ ] `/buy` page renders pricing cards with manual transfer instructions
  - [ ] Trial middleware correctly sets `view_only` flag for expired tenants
  - [ ] New tenants get 14-day trial period
  - [ ] View-only mode shows upgrade banner and disables action buttons
  - [ ] `go build ./...` succeeds

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: New tenant has 14-day trial
    Tool: Bash (sqlite3)
    Preconditions: New tenant created via onboarding
    Steps:
      1. sqlite3 data/master.db "SELECT trial_ends_at FROM tenants WHERE slug='test-optik';"
      2. Calculate diff from created_at
    Expected Result: trial_ends_at is approximately 14 days after created_at
    Failure Indicators: trial_ends_at is NULL or same as created_at
    Evidence: .sisyphus/evidence/task-7-trial-period.txt

  Scenario: Expired trial shows view-only mode
    Tool: Playwright (playwright skill)
    Preconditions: Tenant with expired trial
    Steps:
      1. Update tenant trial_ends_at to past date via sqlite3
      2. Navigate to /pos
      3. Assert upgrade banner is visible
      4. Assert "Tambah Transaksi" button is disabled/grayed
    Expected Result: View-only mode active with upgrade CTA
    Failure Indicators: Full access despite expired trial
    Evidence: .sisyphus/evidence/task-7-view-only.png

  Scenario: Buy page renders pricing
    Tool: Bash (curl)
    Preconditions: Server running
    Steps:
      1. curl -s http://localhost:8080/buy | grep -c "Rp 99.000"
      2. curl -s http://localhost:8080/buy | grep -c "Starter"
    Expected Result: Pricing content found
    Failure Indicators: Buy page returns 404 or no pricing
    Evidence: .sisyphus/evidence/task-7-buy-page.txt
  ```

  **Commit**: YES
  - Message: `feat(paywall): add /buy page, trial system, and view-only middleware`
  - Files: `app/middlewares/trial.go`, `app/handlers/buy.go`, `app/services/subscription.go`, `frontend/src/pages/buy/BuyPage.svelte`
  - Pre-commit: `go build ./...`

- [x] 8. POS Kasir Page (3-panel layout, customer search, cart, billing) ✅ COMPLETED

  **What to do**:
  - Create `frontend/src/pages/app/Pos.svelte`: Full POS page matching `design.html` with AppLayout.
    - **Left section (main content)**: Patient data card, prescription form (OD/OS with SPH/CYL/Axis/PD), frame & lens item list with search.
    - **Right section (billing panel)**: Use `BillingPanel.svelte` component. Subtotal, discount, total, payment type toggle (DP/Lunas), DP amount input, remaining balance, payment method (Tunai/QRIS/Transfer), notes, action buttons.
    - **Data flow**: Customer search → select/create patient → fill prescription → add frame/lens items → calculate total → choose payment → submit order.
  - Create backend API endpoints for POS:
    - `GET /pos` — render POS page with Inertia (current invoice counter, lab statuses)
    - `POST /pos/orders` — create new order with items, prescription, payment info
    - `GET /pos/orders/:id` — order detail view
  - Create `app/handlers/pos.go`: POS handler with create order, get order, list orders.
  - Create `app/services/order.go`: Order service with business logic (calculate total, handle DP/paid status, generate invoice number).
  - Create `app/repositories/order.repository.go`: Order repository with Squirrel queries for orders, order_items, payments.
  - Implement invoice number format: `INV-{YYMM}-{0001}` (auto-increment per tenant per month).

  **Must NOT do**:
  - Do NOT implement WhatsApp notification (Phase 2)
  - Do NOT build price recommendation engine / lens configurator (Phase 2)
  - Do NOT add RBAC — single role access for Phase 1

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`/frontend-ui-ux`]
  - **Reason**: Complex 3-panel UI with interactive state management (cart, search, prescription form, billing). Requires strong UI/UX skills.

  **Parallelization**:
  - **Can Run In Parallel**: NO — depends on T5 (layout system)
  - **Parallel Group**: Wave 2
  - **Blocks**: T11 (lab tracking), T12 (receipt), T14 (integration)
  - **Blocked By**: T5

  **References**:
  **Pattern References**:
  - `design.html:146-410` — Main content area: patient card, prescription form (OD/OS with SPH/CYL/Axis inputs), frame & lens items
  - `design.html:413-556` — Billing panel: subtotal, discount, total, DP toggle, payment methods, notes, action buttons
  - `app/handlers/app.go` — Existing handler pattern (Dashboard, Profile methods)
  - `app/services/user.go` — Service pattern with repository dependency injection

  **Acceptance Criteria**:

  - [ ] POS page renders with 3-panel layout matching design.html
  - [ ] Customer search works with fuzzy matching
  - [ ] Prescription form accepts SPH/CYL/Axis/PD for OD and OS
  - [ ] Items can be added/removed from cart
  - [ ] Billing panel shows subtotal, discount, total with DP/Lunas toggle
  - [ ] Order creation via POST /pos/orders works
  - [ ] Invoice number auto-generated per tenant per month
  - [ ] `npm run build` succeeds

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: POS page loads with all three panels
    Tool: Playwright (playwright skill)
    Preconditions: Logged in as tenant user, test data in tenant DB
    Steps:
      1. Navigate to /pos
      2. Assert sidebar is visible with nav items
      3. Assert main content has patient search input
      4. Assert billing panel has "Tagihan" header
      5. Assert DP/Lunas toggle is visible
      6. Take screenshot
    Expected Result: 3-panel layout renders correctly
    Failure Indicators: Missing panels, layout broken, wrong proportions
    Evidence: .sisyphus/evidence/task-8-pos-layout.png

  Scenario: Create order with DP payment
    Tool: Bash (curl)
    Preconditions: Server running, customer and items exist in tenant DB
    Steps:
      1. POST /pos/orders with customer_id, items, payment_type=dp, dp_amount=50000
      2. Assert 302 redirect to order detail
      3. Check tenant DB for new order record
    Expected Result: Order created with correct totals and payment status
    Failure Indicators: 500 error, missing order record, wrong totals
    Evidence: .sisyphus/evidence/task-8-create-order.txt

  Scenario: Prescription form accepts decimal values
    Tool: Playwright (playwright skill)
    Preconditions: POS page loaded
    Steps:
      1. Click on SPH field for OD right eye
      2. Type -1.50 (step=0.25)
      3. Assert field accepts and displays -1.50
      4. Type 0.25 in CYL field
      5. Assert field displays 0.25
    Expected Result: Decimal prescription values work correctly
    Failure Indicators: Values rounded, rejected, or formatted incorrectly
    Evidence: .sisyphus/evidence/task-8-prescription-input.png
  ```

  **Commit**: YES
  - Message: `feat(pos): add POS kasir page with 3-panel layout and order creation`
  - Files: `frontend/src/pages/app/Pos.svelte`, `app/handlers/pos.go`, `app/services/order.go`, `app/repositories/order.repository.go`
  - Pre-commit: `go build ./... && npm run build`

- [x] 9. Patient CRM Page (search, detail, prescription form) ✅ COMPLETED

  **What to do**:
  - Create `frontend/src/pages/app/Patients.svelte`: Patient list page with search bar, patient cards showing name + phone + member since date, "Tambah Pasien" button.
  - Create `frontend/src/pages/app/PatientDetail.svelte`: Patient detail view showing:
    - Patient info card (name, phone, member since)
    - Prescription history list (date, OD/OS values, linked order)
    - "Tambah Resep" button to create new prescription
  - Create backend APIs:
    - `GET /pos/patients` — list patients with fuzzy search (name or phone)
    - `GET /pos/patients/:id` — patient detail with prescription history
    - `POST /pos/patients` — create new patient
    - `PUT /pos/patients/:id` — update patient info
    - `POST /pos/patients/:id/prescriptions` — create new prescription
  - Create `app/handlers/patient.go`: Patient handler.
  - Create `app/services/patient.go`: Patient service with search (fuzzy matching via SQL LIKE).
  - Create `app/repositories/patient.repository.go`: Patient repository with Squirrel queries.
  - Implement fuzzy search: `WHERE name LIKE ? OR phone LIKE ?` with `%query%` pattern. Go-based filtering for accent-insensitive search can be added later.

  **Must NOT do**:
  - Do NOT build appointment scheduling (Phase 2+)
  - Do NOT add email field to patients (phone is primary per PRD)
  - Do NOT build WhatsApp notification for prescription reminders (Phase 2)

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`/frontend-ui-ux`]
  - **Reason**: Patient search UI with fuzzy matching display and prescription history view. Requires UX consideration.

  **Parallelization**:
  - **Can Run In Parallel**: YES (with T8, T10 — different pages)
  - **Parallel Group**: Wave 2
  - **Blocks**: T16 (i18n pass)
  - **Blocked By**: T5

  **References**:
  **Pattern References**:
  - `design.html:166-200` — Patient data card layout (avatar, name, phone, member since)
  - `app/handlers/auth.go:37-41` — Handler rendering pattern

  **Acceptance Criteria**:

  - [ ] Patient list renders with search functionality
  - [ ] Fuzzy search finds patients by name or phone
  - [ ] Patient detail shows prescription history
  - [ ] New patient can be created via form
  - [ ] Prescription can be added to existing patient
  - [ ] `go build ./...` succeeds

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Patient search returns results
    Tool: Bash (curl + sqlite3)
    Preconditions: Test patients in tenant DB
    Steps:
      1. Insert test patient: sqlite3 data/tenants/test-optik.db "INSERT INTO customers (name, phone) VALUES ('Budi Santoso', '081234567890');"
      2. GET /pos/patients?search=budi
      3. Assert JSON response contains "Budi Santoso"
    Expected Result: Patient found via name search
    Failure Indicators: Empty results, 500 error
    Evidence: .sisyphus/evidence/task-9-patient-search.txt

  Scenario: Create new patient
    Tool: Bash (curl)
    Preconditions: Server running, authenticated
    Steps:
      1. POST /pos/patients with {name: "Rina Sari", phone: "082345678901"}
      2. Assert 200/302 response
      3. sqlite3 data/tenants/test-optik.db "SELECT name FROM customers WHERE phone='082345678901';"
    Expected Result: New patient in database
    Failure Indicators: 500 error, missing record
    Evidence: .sisyphus/evidence/task-9-create-patient.txt
  ```

  **Commit**: YES
  - Message: `feat(crm): add patient search, detail, and prescription pages`
  - Files: `frontend/src/pages/app/Patients.svelte`, `frontend/src/pages/app/PatientDetail.svelte`, `app/handlers/patient.go`, `app/services/patient.go`, `app/repositories/patient.repository.go`
  - Pre-commit: `go build ./... && npm run build`

- Pre-commit: `go build ./... && npm run build`

- [ ] 10. Inventory Pages (Frame CRUD, Lens matrix grid SPH×CYL)

  **What to do**:
  - Create `frontend/src/pages/app/Frames.svelte`: Frame list page with search, filter, and "Tambah Frame" button. Frame card shows brand, model, color, price, stock count.
  - Create `frontend/src/pages/app/FrameForm.svelte`: Create/edit frame form — brand, model, color, price, stock.
  - Create `frontend/src/pages/app/Lenses.svelte`: Lens inventory page with lens type list (brand, type, base_price). Click into a lens type to see its SPH×CYL matrix grid.
  - Create `frontend/src/pages/app/LensMatrix.svelte`: **The core lens matrix UI** — grid/table where rows = SPH values (-20.00 to +20.00, step 0.25) and columns = CYL values (-6.00 to +6.00, step 0.25). Each cell shows stock count, editable. Use sparse rendering — only show rows/cols that have data or are near existing values. Allow adding new cells (new SPH/CYL combinations). Each cell is an input showing stock number, editable inline.
  - Create backend APIs:
    - `GET /pos/frames` — list frames, `POST /pos/frames` — create, `PUT /pos/frames/:id` — update, `DELETE /pos/frames/:id` — delete
    - `GET /pos/lenses` — list lens types, `POST /pos/lenses` — create lens type
    - `GET /pos/lenses/:id/variants` — get matrix data for a lens type
    - `PUT /pos/lenses/:id/variants` — update stock for specific SPH/CYL cells
  - Create `app/handlers/inventory.go`: Frame + Lens handler.
  - Create `app/services/inventory.go`: Inventory service.
  - Create `app/repositories/frame.repository.go`: Frame repository.
  - Create `app/repositories/lens.repository.go`: Lens + lens_variant repository.

  **Must NOT do**:
  - Do NOT build lens configurator / paket pricing (Phase 2)
  - Do NOT add coating/tint/index options to lenses (Phase 2 extension)
  - Do NOT implement barcode scanning (future feature)

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`/frontend-ui-ux`]
  - **Reason**: Complex matrix grid UI with inline editing. The SPH×CYL grid is the most unique UI component in the entire app.

  **Parallelization**:
  - **Can Run In Parallel**: YES (with T9, T11)
  - **Parallel Group**: Wave 3
  - **Blocks**: T16 (i18n pass)
  - **Blocked By**: T5

  **References**:
  **Pattern References**:
  - `design.html:166-200` — Card/table layout pattern for data display
  - PRD Section 3 "Lensa: UI Input menggunakan Matriks Grid (Baris untuk SPH, Kolom untuk CYL)"
  - PRD Section 5 — `lens_variants` table schema: `(lens_id, sph_value, cyl_value, stock)`

  **Acceptance Criteria**:

  - [ ] Frame CRUD works (create, list, update, delete)
  - [ ] Lens type list shows brand, type, base price
  - [ ] Lens matrix grid renders SPH rows × CYL columns
  - [ ] Matrix cells are editable (stock count can be changed inline)
  - [ ] New SPH/CYL combinations can be added to the matrix
  - [ ] `go build ./...` succeeds

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Create frame and list it
    Tool: Bash (curl)
    Preconditions: Server running, authenticated tenant user
    Steps:
      1. POST /pos/frames with {brand: "Ray-Ban", model: "Clubmaster", color: "Hitam Gold", price: 1200000, stock: 5}
      2. GET /pos/frames
      3. Assert response includes "Ray-Ban Clubmaster"
    Expected Result: Frame created and listed
    Failure Indicators: 500 error, missing frame in list
    Evidence: .sisyphus/evidence/task-10-frame-crud.txt

  Scenario: Lens matrix grid renders and updates
    Tool: Playwright (playwright skill)
    Preconditions: Lens type created with variants
    Steps:
      1. Navigate to lens detail page
      2. Assert matrix grid is visible with SPH row labels and CYL column labels
      3. Click on a cell with stock value
      4. Change value to 10
      5. Assert value persists after save
    Expected Result: Matrix grid editable and saves correctly
    Failure Indicators: Grid not rendering, values not saving
    Evidence: .sisyphus/evidence/task-10-lens-matrix.png
  ```

  **Commit**: YES
  - Message: `feat(inventory): add frame CRUD and lens matrix grid pages`
  - Files: `frontend/src/pages/app/Frames.svelte`, `frontend/src/pages/app/FrameForm.svelte`, `frontend/src/pages/app/Lenses.svelte`, `frontend/src/pages/app/LensMatrix.svelte`, `app/handlers/inventory.go`, `app/services/inventory.go`, `app/repositories/frame.repository.go`, `app/repositories/lens.repository.go`
  - Pre-commit: `go build ./... && npm run build`

- [ ] 11. Lab Tracking Page (order list, status changes, detail view)

  **What to do**:
  - Create `frontend/src/pages/app/LabOrders.svelte`: Order list page with status filter tabs (Semua, Menunggu Lab, Sedang Diproses, Siap Diambil, Selesai). Order cards show: invoice number, customer name, items summary, status badge (color-coded), date.
  - Create `frontend/src/pages/app/LabOrderDetail.svelte`: Order detail page showing full order info, prescription data, items, payment status, lab status timeline. Status change buttons (e.g., "Mulai Proses" → "Tandai Siap" → "Tandai Selesai").
  - Create backend APIs:
    - `GET /pos/orders` — list orders with status filter, search by invoice/customer
    - `GET /pos/orders/:id` — order detail
    - `PUT /pos/orders/:id/status` — update lab status (WAITING → PROCESSING → READY → DELIVERED)
  - Order statuses as constants: `MENUNGGU_LAB`, `SEDANG_DIPROSES`, `SIAP_DIAMBIL`, `SELESAI`
  - Status badges use color coding: MENUNGGU=amber, DIPROSES=blue, SIAP=teal, SELESAI=green

  **Must NOT do**:
  - Do NOT build WhatsApp notification on status change (Phase 2)
  - Do NOT build custom status workflow (stick to 4 statuses)
  - Do NOT add SLA timers or due date reminders (Phase 3)

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
  - **Skills**: []
  - **Reason**: Status workflow with proper state transitions. Requires business logic understanding.

  **Parallelization**:
  - **Can Run In Parallel**: NO — depends on T8 (order creation must exist first)
  - **Parallel Group**: Wave 3
  - **Blocks**: T14 (integration)
  - **Blocked By**: T8

  **References**:
  **Pattern References**:
  - PRD Section 3 — Lab Status: `Menunggu Lab` → `Sedang Diproses` → `Siap Diambil` → `Selesai`
  - `design.html:540-555` — Action button pattern ("Simpan & Masuk Lab")

  **Acceptance Criteria**:

  - [ ] Order list page renders with status filter tabs
  - [ ] Orders can be filtered by status
  - [ ] Status changes follow proper workflow (WAITING → PROCESSING → READY → DELIVERED)
  - [ ] Status badges are color-coded
  - [ ] Order detail shows prescription, items, and payment info

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Advance order status through workflow
    Tool: Bash (curl)
    Preconditions: Order exists with status MENUNGGU_LAB
    Steps:
      1. PUT /pos/orders/1/status with {status: "SEDANG_DIPROSES"}
      2. Assert status updated
      3. PUT /pos/orders/1/status with {status: "SIAP_DIAMBIL"}
      4. Assert status updated
      5. PUT /pos/orders/1/status with {status: "SELESAI"}
      6. Assert status updated
    Expected Result: Each status transition succeeds
    Failure Indicators: Invalid transition, 500 error
    Evidence: .sisyphus/evidence/task-11-status-workflow.txt

  Scenario: Invalid status transition rejected
    Tool: Bash (curl)
    Preconditions: Order exists with status MENUNGGU_LAB
    Steps:
      1. PUT /pos/orders/1/status with {status: "SELESAI"} (skipping steps)
      2. Assert 400 error with message about invalid transition
    Expected Result: Cannot skip status steps
    Failure Indicators: Status skipped successfully
    Evidence: .sisyphus/evidence/task-11-invalid-transition.txt
  ```

  **Commit**: YES
  - Message: `feat(lab): add order tracking and status workflow pages`
  - Files: `frontend/src/pages/app/LabOrders.svelte`, `frontend/src/pages/app/LabOrderDetail.svelte`, `app/handlers/pos.go` (update)
  - Pre-commit: `go build ./... && npm run build`

- [ ] 12. Receipt Printing (thermal 58mm CSS, browser print)

  **What to do**:
  - Create `frontend/src/components/ReceiptTemplate.svelte`: Thermal receipt template (58mm width) with:
    - Store name, address, phone (from tenant data)
    - Invoice number, date/time
    - Customer name
    - Items list (frame + lens, qty, price)
    - Prescription values (OD/OS)
    - Subtotal, discount, total, DP paid, remaining
    - Payment method
    - Footer ("Terima kasih" + store info)
  - Add print CSS with `@media print` rules:
    - 58mm width (≈ 2.28 inches / 216px at 96dpi)
    - Monospace font for prices
    - Hide non-printable elements (navigation, billing panel buttons)
    - Page break before receipt
  - Add "Cetak Struk" button in POS billing panel and order detail that triggers `window.print()` or opens receipt in new printable window.
  - Ensure dark mode doesn't affect print output (receipt always prints light).

  **Must NOT do**:
  - Do NOT integrate ESC/POS commands or thermal printer SDK — browser printing only
  - Do NOT add receipt customization (logo upload, custom footer) — Phase 2
  - Do NOT add QR code to receipt — Phase 2

  **Recommended Agent Profile**:
  - **Category**: `quick`
  - **Skills**: []
  - **Reason**: CSS-heavy but straightforward. Receipt template + print styles.

  **Parallelization**:
  - **Can Run In Parallel**: YES (independent component)
  - **Parallel Group**: Wave 3
  - **Blocks**: None
  - **Blocked By**: T8 (needs order data for receipt)

  **References**:
  **Pattern References**:
  - `design.html:540-548` — Receipt print button ("Cetak Struk")
  - `design.html:551-555` — Primary action button ("Simpan & Masuk Lab")

  **Acceptance Criteria**:

  - [ ] Receipt template renders with order data
  - [ ] Print CSS hides navigation and non-receipt elements
  - [ ] Receipt is 58mm width in print mode
  - [ ] Receipt prints correctly from both POS and order detail pages
  - [ ] Dark mode does not affect print output

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Receipt renders with correct structure
    Tool: Playwright (playwright skill)
    Preconditions: Order created in POS
    Steps:
      1. Navigate to order detail page
      2. Click "Cetak Struk" button
      3. Assert receipt template is visible
      4. Verify receipt contains: store name, invoice no, items, totals
    Expected Result: Receipt displays complete order info
    Failure Indicators: Missing sections, broken layout
    Evidence: .sisyphus/evidence/task-12-receipt-render.png

  Scenario: Print CSS hides non-receipt elements
    Tool: Playwright (playwright skill)
    Preconditions: Receipt template visible
    Steps:
      1. Use browser print preview
      2. Assert sidebar, header, billing controls are hidden in print mode
      3. Assert receipt content is visible in print mode
    Expected Result: Clean receipt for printing
    Failure Indicators: Navigation visible in print
    Evidence: .sisyphus/evidence/task-12-print-css.txt
  ```

  **Commit**: YES
  - Message: `feat(print): add thermal receipt printing with 58mm CSS template`
  - Files: `frontend/src/components/ReceiptTemplate.svelte`, `frontend/src/app.css` (print styles)
  - Pre-commit: `npm run build`

- [ ] 13. Tenant DB Schema + Backend CRUD APIs (frames, lenses, customers, orders, prescriptions)

  **What to do**:
  - Create tenant DB Goose migrations in new directory `migrations/tenant/`:
    - `0001_create_customers_table.sql`: (id, name, phone UNIQUE, created_at, updated_at)
    - `0002_create_prescriptions_table.sql`: (id, customer_id REF customers, sph_od REAL, cyl_od REAL, axis_od INTEGER, pd_od REAL, sph_os REAL, cyl_os REAL, axis_os INTEGER, pd_os REAL, created_at)
    - `0003_create_frames_table.sql`: (id, brand TEXT, model TEXT, color TEXT, price REAL, stock INTEGER DEFAULT 0, created_at, updated_at)
    - `0004_create_lenses_table.sql`: (id, brand TEXT, type TEXT, base_price REAL, created_at, updated_at)
    - `0005_create_lens_variants_table.sql`: (id, lens_id REF lenses, sph_value REAL, cyl_value REAL, stock INTEGER DEFAULT 0, created_at) + INDEX on (lens_id, sph_value, cyl_value)
    - `0006_create_orders_table.sql`: (id, invoice_no TEXT UNIQUE, customer_id REF customers, total_amount REAL, dp_amount REAL DEFAULT 0, payment_status TEXT DEFAULT 'UNPAID', lab_status TEXT DEFAULT 'MENUNGGU_LAB', notes TEXT, created_at, updated_at)
    - `0007_create_order_items_table.sql`: (id, order_id REF orders, item_type TEXT ('frame' or 'lens'), item_id INTEGER, prescription_id INTEGER NULLABLE REF prescriptions, quantity INTEGER DEFAULT 1, price REAL, created_at)
    - `0008_create_payments_table.sql`: (id, order_id REF orders, amount REAL, method TEXT ('tunai'/'qris'/'transfer'), payment_type TEXT ('dp'/'pelunasan'), created_at)
  - Create `app/services/tenant_migration.go`: Function that runs tenant migrations on a tenant DB file. Called during onboarding when creating new tenant.
  - Update `app/services/tenant_db.go`: After creating tenant DB file, run tenant migrations automatically.
  - Create backend CRUD handler/service/repository for each domain:
    - `app/handlers/inventory.go` — frames + lenses (already started in T10)
    - `app/handlers/patient.go` — customers + prescriptions (already started in T9)
    - `app/handlers/pos.go` — orders + items + payments (already started in T8)
  - Ensure all APIs are tenant-scoped — every query uses the tenant DB connection from `c.Locals("tenant_db")`, NOT the master DB.

  **Must NOT do**:
  - Do NOT add audit logging tables (Phase 2)
  - Do NOT add soft-delete columns (deleted_at) to tenant tables — hard delete is fine for MVP
  - Do NOT add tax/currency conversion columns — all amounts in Rp, no tax calculation

  **Recommended Agent Profile**:
  - **Category**: `deep`
  - **Skills**: []
  - **Reason**: Database schema design across 8 tables with foreign keys, indexes, and Squirrel query builders. Requires careful data modeling.

  **Parallelization**:
  - **Can Run In Parallel**: NO — depends on T1 (tenant infra) and T2 (master DB schema)
  - **Parallel Group**: Wave 3
  - **Blocks**: T14 (integration)
  - **Blocked By**: T1, T2

  **References**:
  **Pattern References**:
  - `migrations/0001_create_users_table.sql` — Goose migration pattern with Up/Down markers
  - `app/repositories/user.repository.go` — Squirrel query builder pattern
  - PRD Section 5 — Database schema for customers, prescriptions, lenses, lens_variants, orders

  **Acceptance Criteria**:

  - [ ] All 8 tenant migration files exist in `migrations/tenant/`
  - [ ] `goose -dir migrations/tenant sqlite data/tenants/test-optik.db up` runs without error
  - [ ] All tenant tables exist: customers, prescriptions, frames, lenses, lens_variants, orders, order_items, payments
  - [ ] Tenant DB is automatically migrated during onboarding
  - [ ] All API endpoints use tenant-scoped DB connection
  - [ ] `go build ./...` succeeds

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Tenant migrations apply correctly
    Tool: Bash (goose + sqlite3)
    Preconditions: Empty test-optik.db file
    Steps:
      1. Run: goose -dir migrations/tenant sqlite data/tenants/test-optik.db up
      2. Run: sqlite3 data/tenants/test-optik.db ".tables"
      3. Run: sqlite3 data/tenants/test-optik.db ".schema lens_variants"
    Expected Result: All 8 tables created, lens_variants has index on (lens_id, sph_value, cyl_value)
    Failure Indicators: Missing tables, wrong schema
    Evidence: .sisyphus/evidence/task-13-tenant-schema.txt

  Scenario: Onboarding auto-migrates tenant DB
    Tool: Bash (sqlite3)
    Preconditions: New onboarding creates tenant with slug "new-optik"
    Steps:
      1. Complete onboarding flow (via curl)
      2. Check: ls data/tenants/new-optik.db
      3. sqlite3 data/tenants/new-optik.db ".tables"
    Expected Result: Tenant DB created with all tables
    Failure Indicators: DB file missing, tables missing
    Evidence: .sisyphus/evidence/task-13-auto-migrate.txt

  Scenario: CRUD APIs are tenant-scoped
    Tool: Bash (curl)
    Preconditions: Two tenants with different data
    Steps:
      1. Create item in tenant A: curl -H "Host: tenant-a.localhost" -X POST /pos/frames ...
      2. List items in tenant B: curl -H "Host: tenant-b.localhost" /pos/frames
      3. Assert tenant B cannot see tenant A's data
    Expected Result: Complete data isolation between tenants
    Failure Indicators: Cross-tenant data leak
    Evidence: .sisyphus/evidence/task-13-tenant-isolation.txt
  ```

  **Commit**: YES
  - Message: `feat(api): add tenant-scoped CRUD backend APIs and DB schema`
  - Files: `migrations/tenant/*.sql`, `app/services/tenant_migration.go`, `app/repositories/frame.repository.go`, `app/repositories/lens.repository.go`, `app/repositories/patient.repository.go`, `app/repositories/order.repository.go`
  - Pre-commit: `go build ./...`

- [ ] 14. End-to-End Flow Integration (register → onboarding → POS → checkout)

  **What to do**:
  - Wire all routes together in `routes/web.go`:
    - Portal routes: `/`, `/login`, `/register`, `/onboarding`, `/buy`, `/auth/google`, `/auth/google/callback`
    - Tenant routes (under `/{slug}.domain/`): `/pos`, `/pos/orders`, `/pos/patients`, `/pos/patients/:id`, `/pos/frames`, `/pos/lenses`, `/pos/orders/:id`
  - Ensure subdomain redirects work:
    - After register → `/onboarding`
    - After onboarding → `{slug}.{domain}/pos`
    - After login → `{slug}.{domain}/pos`
    - After Google OAuth callback → `{slug}.{domain}/pos` or `/onboarding`
  - Test complete flow: register → create tenant → redirect to POS → create customer → create order → view order → advance lab status → print receipt.
  - Fix any integration issues between pages (data flow, redirects, session persistence across subdomains).
  - Ensure CSRF tokens work across subdomain transitions (portal → tenant requires proper cookie domain).

  **Must NOT do**:
  - Do NOT add features not specified in Phase 1
  - Do NOT build automation scripts or E2E test suites (validation is manual QA)

  **Recommended Agent Profile**:
  - **Category**: `deep`
  - **Skills**: []
  - **Reason**: Cross-cutting integration work. Requires understanding of all components.

  **Parallelization**:
  - **Can Run In Parallel**: NO — depends on T7, T8, T13
  - **Parallel Group**: Wave 4
  - **Blocks**: F1-F4 (final verification)
  - **Blocked By**: T7, T8, T13

  **References**:
  **Pattern References**:
  - `routes/web.go` — Current route setup (single file, all routes)
  - `main.go:60-92` — Handler wiring pattern
  - `app/services/inertia.go` — Inertia render pattern

  **Acceptance Criteria**:

  - [ ] Complete register → onboarding → POS flow works end-to-end
  - [ ] Subdomain redirects are correct in all auth flows
  - [ ] CSRF tokens work across portal and tenant domains
  - [ ] Session persists across subdomain boundaries
  - [ ] All tenant routes require authentication and active subscription/trial

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Full register-to-POS flow
    Tool: Playwright (playwright skill)
    Preconditions: Clean DB, server running
    Steps:
      1. Navigate to /register
      2. Fill name, email, password → submit
      3. Assert redirect to /onboarding
      4. Fill store name, slug, address, phone → submit
      5. Assert redirect to {slug}.{domain}/pos
      6. Assert POS page loads with sidebar and billing panel
      7. Create a new customer
      8. Add a frame item to cart
      9. Fill prescription (SPH -1.50, CYL -0.50, Axis 180)
      10. Set payment type to DP, enter DP amount
      11. Submit order
      12. Assert order detail page shows correct info
    Expected Result: Complete flow works without errors
    Failure Indicators: Any step fails, wrong redirect, data missing
    Evidence: .sisyphus/evidence/task-14-e2e-flow.png

  Scenario: Cross-tenant data isolation
    Tool: Bash (curl)
    Preconditions: Two tenants with data
    Steps:
      1. Create order in tenant A: curl -H "Host: tenant-a.localhost" -X POST /pos/orders ...
      2. List orders in tenant B: curl -H "Host: tenant-b.localhost" /pos/orders
      3. Assert tenant B sees only their own orders
    Expected Result: No cross-tenant data leak
    Failure Indicators: Tenant B sees tenant A's data
    Evidence: .sisyphus/evidence/task-14-isolation.txt
  ```

  **Commit**: YES
  - Message: `feat(integration): wire all routes and verify end-to-end flow`
  - Files: `routes/web.go`, `main.go`, `app/middlewares/tenant.go` (updates)
  - Pre-commit: `go build ./... && npm run build`

- [ ] 15. Dark/Light Mode Implementation Across All Pages

  **What to do**:
  - Audit all pages for dark mode support:
    - POS page, Patient pages, Inventory pages, Lab tracking, Login, Register, Onboarding, Buy page, Landing page
  - Ensure every component uses Tailwind `dark:` variants for:
    - Backgrounds: `bg-white dark:bg-slate-900`
    - Text: `text-slate-800 dark:text-slate-200`
    - Borders: `border-slate-200 dark:border-slate-700`
    - Inputs: `bg-slate-50 dark:bg-slate-800` etc.
  - Verify `DarkModeToggle.svelte` persists preference to `localStorage` and applies `dark` class to `<html>` element.
  - Add `class="dark"` to `<html>` in `templates/inertia.html` when dark mode is preferred.
  - Ensure print styles always use light mode (receipts should not print dark).
  - Ensure the toggle is accessible in the sidebar (for AppLayout) and header/footer (for PublicLayout).

  **Must NOT do**:
  - Do NOT build a custom theme system (colors per tenant) — just dark/light
  - Do NOT use CSS custom properties for colors — use Tailwind `dark:` variants exclusively

  **Recommended Agent Profile**:
  - **Category**: `visual-engineering`
  - **Skills**: [`/frontend-ui-ux`]
  - **Reason**: Systematic dark mode pass across all pages. Requires attention to visual detail.

  **Parallelization**:
  - **Can Run In Parallel**: NO — depends on all pages being built (T3 + T5)
  - **Parallel Group**: Wave 4
  - **Blocks**: F1-F4
  - **Blocked By**: T3, T5

  **References**:
  **Pattern References**:
  - `frontend/src/components/DarkModeToggle.svelte` — Existing dark mode toggle
  - `design.html:58-60` — Light mode body classes: `bg-slate-50 text-slate-800`
  - Tailwind CSS v4 dark mode documentation

  **Acceptance Criteria**:

  - [ ] All pages render correctly in both light and dark mode
  - [ ] Dark mode preference persists across page loads via localStorage
  - [ ] Toggle is accessible from sidebar (AppLayout) and auth pages (PublicLayout)
  - [ ] Print styles always use light mode
  - [ ] No "flash of wrong theme" on page load

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: Dark mode renders correctly on all pages
    Tool: Playwright (playwright skill)
    Preconditions: All pages built and accessible
    Steps:
      1. Toggle dark mode ON
      2. Visit /pos — assert dark background, light text
      3. Visit /pos/patients — assert dark styling
      4. Visit /pos/frames — assert dark styling
      5. Visit /login — assert dark styling
      6. Take screenshots of each page in dark mode
    Expected Result: All pages render dark theme correctly
    Failure Indicators: White backgrounds, unreadable text, inconsistent styling
    Evidence: .sisyphus/evidence/task-15-dark-mode-screenshots/

  Scenario: Dark mode persists after refresh
    Tool: Playwright (playwright skill)
    Preconditions: Dark mode toggle available
    Steps:
      1. Toggle dark mode ON
      2. Refresh page
      3. Assert dark mode is still active
    Expected Result: Theme persists
    Failure Indicators: Theme reverts to light after refresh
    Evidence: .sisyphus/evidence/task-15-theme-persist.png
  ```

  **Commit**: YES
  - Message: `feat(ui): implement dark/light mode across all pages`
  - Files: All `.svelte` pages and components, `templates/inertia.html`
  - Pre-commit: `npm run build`

- [ ] 16. Indonesian Language Pass (all UI strings to Bahasa Indonesia)

  **What to do**:
  - Convert all English UI strings to Bahasa Indonesia across all Svelte pages and components:
    - Login: "Sign In" → "Masuk", "Email" → "Email", "Password" → "Kata Sandi", etc.
    - Register: "Create account" → "Daftar", "Full Name" → "Nama Lengkap", etc.
    - Onboarding: "Store Name" → "Nama Toko", "Address" → "Alamat", "Phone" → "No. Telepon", etc.
    - POS: all labels, button text, status text in Bahasa
    - Patients: "Patients" → "Pasien", "Search" → "Cari", etc.
    - Inventory: "Frames" → "Frame", "Lenses" → "Lensa", "Stock" → "Stok", etc.
    - Lab: status labels already in Bahasa (MENUNGGU_LAB, etc.) — ensure UI displays: "Menunggu Lab", "Sedang Diproses", "Siap Diambil", "Selesai"
    - Buy page: pricing in Rupiah, "Start Free Trial" → "Coba Gratis 14 Hari"
  - Replace existing i18n JSON files (`frontend/src/lib/i18n/en.json` and `id.json`) with OpticFlow-specific strings.
  - Set default locale to `id` (Bahasa Indonesia).
  - Update error messages in Go handlers to Bahasa Indonesia.

  **Must NOT do**:
  - Do NOT build a full i18n system with locale switching — default to Bahasa Indonesia only
  - Do NOT translate developer-facing log messages or error codes — only user-facing strings
  - Do NOT add English as a second language toggle — Phase 2 can add this

  **Recommended Agent Profile**:
  - **Category**: `unspecified-high`
  - **Skills**: []
  - **Reason**: Systematic string replacement across many files. Tedious but important for Indonesian users.

  **Parallelization**:
  - **Can Run In Parallel**: NO — depends on all pages being built
  - **Parallel Group**: Wave 4
  - **Blocks**: F1-F4
  - **Blocked By**: T5-T12 (all pages must be built first)

  **References**:
  **Pattern References**:
  - `frontend/src/lib/i18n/en.json` — Existing English translations (boilerplate)
  - `frontend/src/lib/i18n/id.json` — Existing Indonesian translations (boilerplate)
  - `frontend/src/lib/i18n/translation.js` — Translation mechanism

  **Acceptance Criteria**:

  - [ ] All user-facing strings in Svelte components are in Bahasa Indonesia
  - [ ] All user-facing error messages in Go handlers are in Bahasa Indonesia
  - [ ] No English text visible in production UI (except brand name "OpticFlow" and technical terms)
  - [ ] `npm run build` succeeds

  **QA Scenarios (MANDATORY)**:

  ```
  Scenario: No English strings in UI
    Tool: Bash (grep)
    Preconditions: All pages built
    Steps:
      1. grep -r "Sign In\|Sign Up\|Create account\|Login\|Password\|Submit" frontend/src/pages/ --include="*.svelte" -l
      2. Assert no results (all replaced with Bahasa Indonesia)
    Expected Result: No English UI strings found
    Failure Indicators: English strings still present
    Evidence: .sisyphus/evidence/task-16-i18n-check.txt

  Scenario: Error messages in Bahasa Indonesia
    Tool: Bash (curl)
    Preconditions: Server running
    Steps:
      1. POST /register with duplicate email
      2. Assert error message is in Bahasa Indonesia (e.g., "Email sudah terdaftar")
    Expected Result: Error displayed in Bahasa Indonesia
    Failure Indicators: English error message
    Evidence: .sisyphus/evidence/task-16-error-id.txt
  ```

  **Commit**: YES
  - Message: `feat(i18n): convert all UI strings to Bahasa Indonesia`
  - Files: All `.svelte` pages, `app/handlers/*.go` (error messages), `frontend/src/lib/i18n/*.json`
  - Pre-commit: `go build ./... && npm run build`

---

## Final Verification Wave

> 4 review agents run in PARALLEL. ALL must APPROVE. Present consolidated results to user and get explicit "okay" before completing.
>
> **Do NOT auto-proceed after verification. Wait for user's explicit approval before marking work complete.**
> **Never mark F1-F4 as checked before getting user's okay.** Rejection or user feedback -> fix -> re-run -> present again -> wait for okay.

- [ ] F1. **Plan Compliance Audit** — `oracle`
  Read the plan end-to-end. For each "Must Have": verify implementation exists (read file, run command). For each "Must NOT Have": search codebase for forbidden patterns — reject with file:line if found. Check evidence files exist in .sisyphus/evidence/. Compare deliverables against plan.
  Output: `Must Have [N/N] | Must NOT Have [N/N] | Tasks [N/N] | VERDICT: APPROVE/REJECT`

- [ ] F2. **Code Quality Review** — `unspecified-high`
  Run `go build ./...` + `npm run build`. Review all changed files for: `as any`/`@ts-ignore`, empty catches, console.log in prod, commented-out code, unused imports. Check AI slop: excessive comments, over-abstraction, generic names. Verify no boilerplate branding leaks (Laju, VeloStack, orange colors).
  Output: `Build [PASS/FAIL] | Lint [PASS/FAIL] | Files [N clean/N issues] | VERDICT`

- [ ] F3. **Real Manual QA** — `unspecified-high` (+ `playwright` skill)
  Start from clean state. Execute EVERY QA scenario from EVERY task. Test cross-tenant isolation (data in tenant A not visible in tenant B). Test trial expiry behavior. Test dark/light mode toggle. Test subdomain routing. Save to `.sisyphus/evidence/final-qa/`.
  Output: `Scenarios [N/N pass] | Integration [N/N] | Edge Cases [N tested] | VERDICT`

- [ ] F4. **Scope Fidelity Check** — `deep`
  For each task: read "What to do", read actual diff. Verify 1:1 — everything in spec was built, nothing beyond spec was built. Check "Must NOT do" compliance. Detect: no payment gateway, no WhatsApp, no RBAC, no financial reports, no multi-branch, no WebSocket. Flag unaccounted changes.
  Output: `Tasks [N/N compliant] | Contamination [CLEAN/N issues] | Unaccounted [CLEAN/N files] | VERDICT`

---

## Commit Strategy

- **T1**: `feat(infra): add multi-tenant middleware and tenant DB manager` - multi-tenant files, go build
- **T2**: `feat(db): add master DB schema and migration files` - migration files, goose status
- **T3**: `feat(ui): rebrand to OpticFlow teal/navy and dark/light mode tokens` - css, tailwind config
- **T4**: `feat(auth): rebuild auth for multi-tenant with onboarding flow` - auth files, onboarding
- **T5**: `feat(ui): add Svelte layout system with sidebar and header` - layout components
- **T6**: `feat(pages): add minimal OpticFlow landing page` - landing page
- **T7**: `feat(paywall): add /buy page, trial system, and view-only middleware` - paywall, trial
- **T8**: `feat(pos): add POS kasir 3-panel layout page` - pos page, components
- **T9**: `feat(crm): add patient search and prescription pages` - patient pages
- **T10**: `feat(inventory): add frame CRUD and lens matrix grid pages` - inventory pages
- **T11**: `feat(lab): add order tracking and status workflow pages` - lab tracking
- **T12**: `feat(print): add thermal receipt printing CSS and template` - print template
- **T13**: `feat(api): add tenant-scoped CRUD backend APIs` - handlers, services, repos
- **T14**: `feat(integration): end-to-end flow from register to checkout` - integration fixes
- **T15**: `feat(ui): implement dark/light mode across all pages` - dark mode
- **T16**: `feat(i18n): convert all UI strings to Bahasa Indonesia` - i18n strings

---

## Success Criteria

### Verification Commands
```bash
go build ./...                          # Expected: success, 0 errors
npm run build                           # Expected: success, 0 errors
goose -dir migrations sqlite data/master.db status  # Expected: all migrations applied
curl -s http://localhost:8080/            # Expected: 200 (landing page)
curl -s -H "Host: test.opticflow.test" http://localhost:8080/pos  # Expected: 200 (tenant app)
```

### Final Checklist
- [ ] All "Must Have" present
- [ ] All "Must NOT Have" absent
- [ ] Multi-tenant data isolation verified
- [ ] Subdomain routing works in dev
- [ ] Dark/light mode toggle works on all pages
- [ ] All UI in Bahasa Indonesia
- [ ] No boilerplate branding leaks (Laju, VeloStack, orange)