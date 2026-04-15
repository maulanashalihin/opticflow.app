# HTTP Handlers

## OVERVIEW
HTTP controller layer that parses requests, validates input, calls services, and returns Inertia responses or redirects.

## WHERE TO LOOK
| Task | File |
|------|------|
| Authentication & Registration | `auth.go` |
| POS & Order Creation | `pos.go` |
| Inventory Management | `inventory.go` |
| Tenant Onboarding | `onboarding.go` |
| Patient Records | `patient.go` |
| Lab Tracking | `lab.go` |
| File Uploads | `upload.go` |
| Analytics Dashboard | `analytics.go` |
| Export Functions | `export.go` |

## CONVENTIONS
- **Constructor Pattern**: All handlers use `NewXHandler(...)` with dependency injection (services, session store, inertiaService).
- **Tenant Extraction**: Always get tenant via `c.Locals("tenant_slug")`, validate type assertion, redirect to `/onboarding` if missing.
- **Flash Messages**: Use `h.store.Flash(c, "error"|"success", "message")` before redirects for user feedback.
- **Inertia Rendering**: Call `h.inertiaService.Render(c, "app/ComponentName", props)` for page responses.
- **POST/Redirect/Get**: Form submissions MUST redirect after processing, never render directly.
- **Error Logging**: Log service errors with context prefix (e.g., `[POS] Error: %v`), return user-friendly messages.

## ANTI-PATTERNS
- **Direct DB Access**: Handlers NEVER touch databases directly. Always delegate to services.
- **Business Logic**: No calculations, validations beyond basic empty checks, or data transformations in handlers.
- **JSON on Form Submit**: Do not return `c.JSON()` for form submissions. Use flash + redirect pattern.
- **Hardcoded Paths**: Use redirect constants or helper methods, not string literals for routes.
- **Ignoring Tenant**: Never process tenant data without first validating tenant_slug exists and is valid.
