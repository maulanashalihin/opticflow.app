# PROJECT KNOWLEDGE BASE

**Generated:** 2026-04-11
**Project:** OpticFlow (Laju Go)
**Stack:** Go Fiber v2 + Svelte 5 + Inertia.js 3 + SQLite

## OVERVIEW
OpticFlow is a high-performance SaaS POS & Management system for Optical Stores. It uses a Go Fiber backend and Svelte 5 frontend bridged by Inertia.js, featuring a strict Multi-Tenant SQLite architecture (1 database file per tenant) with subdomain-based routing.

## STRUCTURE
```
/
├── app/
│   ├── handlers/     # HTTP controllers (20 files)
│   ├── services/     # Business logic layer (22 files)
│   ├── repositories/ # Database queries via Squirrel (14 files)
│   ├── middlewares/  # Security and tenant resolution
│   └── models/       # Data structures and DTOs
├── frontend/
│   └── src/
│       ├── pages/    # Inertia components (auth/ App/ public/)
│       ├── lib/      # utils, i18n
│       └── main.ts   # Vite entry
├── data/
│   ├── master.db     # Global users & tenant mapping
│   └── tenants/      # Per-tenant isolated SQLite DBs
├── routes/           # Single file route definitions (web.go)
└── main.go           # Application entry & DI wiring
```

## WHERE TO LOOK
| Task | Location | Notes |
|------|----------|-------|
| Route Definitions | `routes/web.go` | All routes defined here in `SetupRoutes`. Factory functions also reside here. |
| Tenant Resolution | `app/middlewares/tenant.go`| Subdomain logic. `opticflow.app` vs `{slug}.opticflow.app` |
| Inertia Rendering | `app/services/inertia.go`  | `inertiaService.Render()` auto-detects HTML vs JSON |
| Database Wiring | `main.go`                  | 100+ lines of manual DI wiring; SQLite PRAGMAs (WAL, mmap) |
| Frontend Routing | `frontend/src/main.ts`    | Path-based layout resolution (`auth/*` vs app) |
| CSRF Helpers | `frontend/src/lib/utils/helpers.js`| `getCsrfToken()`, `fetchWithCsrf()` |

## CONVENTIONS
- **Dual-Server Requirement**: ALWAYS run `npm run dev:all`. Vite writes `.vite-port` file, Go reads it. Never run just one.
- **Strict Layers**: `routes -> handlers -> services -> repositories -> SQLite`. No skipping layers.
- **Go Module Path**: `github.com/maulanashalihin/laju-go` (legacy name). Use this for imports.
- **Vite Root**: Set to `frontend/` (not project root). Paths in Vite are relative to `frontend/`.
- **Inertia Component Naming**: Go string `"auth/Login"` maps to `frontend/src/pages/auth/Login.svelte`. Uses PascalCase.
- **Query Builder**: ALWAYS use Squirrel (`squirrel.Select`, `squirrel.Insert`). DO NOT write raw SQL in repositories.
- **Tailwind 4**: No `tailwind.config.js`. Uses inline `@theme` in `frontend/src/app.css` and `@source` directive.

## ANTI-PATTERNS (THIS PROJECT)
- **POST without Redirect**: POST requests must ALWAYS redirect (Post/Redirect/Get pattern).
- **PUT/PATCH with flash**: Use `fetch()` + `X-CSRF-Token` for same-page updates, or `router.put()` for navigation. Wrong choice causes blank flashes.
- **Missing CSRF Header**: Svelte `fetch` requests must include `X-CSRF-Token` header.
- **Modifying Master DB for Tenant Data**: Tenant data MUST go to `data/tenants/{slug}.db`.

## COMMANDS
```bash
npm run dev:all         # Start both Vite (HMR) + Air (Go hot-reload)
npm run db:refresh      # DESTRUCTIVE! Deletes all DB files
npm run db:migrate      # Run Goose migrations
goose -dir migrations sqlite data/master.db up # Run master DB migrations
```

## NOTES
- **CSRF Cookie**: Name is exactly `csrf_token`. Use `getCsrfToken()` helper in JS.
- **Bug Alert**: `routes/web.go` has a duplicate route definition for `pos.Get("/orders", posHandler.OrdersPage)`.
- **First Admin**: `sqlite3 data/master.db "UPDATE users SET role = 'admin' WHERE email = 'your@email.com';"`