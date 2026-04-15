# app/services

## OVERVIEW
Business logic layer orchestrating tenant DB access, cross-service coordination, and domain operations (POS, inventory, loyalty, invoicing).

## WHERE TO LOOK
| Task | File | Notes |
|------|------|-------|
| Inertia Rendering | `inertia.go` | `Render()` auto-detects HTML vs JSON via `X-Inertia` header |
| Tenant DB Management | `tenant_db.go` | Connection pooling with WAL, mmap, PRAGMA optimizations |
| Order/POS Logic | `order.go` | Invoice generation, prescription linking, loyalty accrual |
| Invoice Generation | `invoice.go` | PDF/HTML template rendering with order data aggregation |
| Authentication | `auth.go` | Google OAuth flow, password hashing, session creation |
| Inventory Operations | `inventory.go` | Matrix stock management (SPH/CYL lens variants) |
| Loyalty System | `loyalty.go` | Point accrual/redemption logic tied to orders |
| RBAC Enforcement | `rbac.service.go` | Role-based access control checks |

## CONVENTIONS
- **Service Constructor Pattern**: All services use `New<Service>(deps...)` with explicit dependency injection
- **Tenant-First Access**: Every method receives `tenantSlug` as first parameter, calls `tenantDBMgr.GetDB()` before repo access
- **Cross-Service Calls**: Services reference each other via constructor injection (e.g., `OrderService` needs `LoyaltyService`)
- **Error Wrapping**: Use `fmt.Errorf("context: %w", err)` to preserve stack traces from repositories
- **Silent Degradation**: Non-critical failures (loyalty points, prescriptions) log warnings but don't abort transactions

## ANTI-PATTERNS
- **Direct DB Access**: NEVER call `sql.DB` directly - always use `TenantDBManager.GetDB(slug)`
- **Skipping Tenant Parameter**: Every service method must accept `tenantSlug` - no exceptions
- **Circular Dependencies**: Wire services carefully in `main.go` - `OrderService` depends on `LoyaltyService`, not vice versa
- **Raw SQL in Services**: Services call repositories, never write SQL - that's the repository layer's responsibility
- **Ignoring Connection Cleanup**: Call `CloseIdle()` periodically or rely on `main.go` shutdown handlers
