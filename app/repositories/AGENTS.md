# Repositories Layer

## OVERVIEW
Database access layer using Squirrel query builder with SQLite, providing CRUD operations and custom queries for all domain entities.

## WHERE TO LOOK
| Task | File |
|------|------|
| User/Auth queries | `user.repository.go`, `session.repository.go`, `role.repository.go` |
| POS & Orders | `order.repository.go` |
| Patient/CRM | `patient.repository.go`, `prescription.repository.go` |
| Inventory | `frame.repository.go`, `lens.repository.go`, `supplier.repository.go` |
| Lab Management | `lab.repository.go`, `reminder.repository.go` |
| Loyalty System | `loyalty.repository.go` |
| Analytics | `analytics.repository.go` |
| Alerts/Notifications | `alert.repository.go` |

## CONVENTIONS
- **Constructor Pattern**: All repos use `New<Entity>Repository(db *sql.DB)` returning pointer to struct with `db` and `psql` (Squirrel builder with `?` placeholder)
- **Error Handling**: Define package-level errors like `Err<Entity>NotFound` using `errors.New()`, return these when `sql.ErrNoRows` encountered
- **Query Building**: Always use `squirrel.StatementBuilderType` with `PlaceholderFormat(squirrel.Question)` for SQLite compatibility
- **NULL Handling**: Use `sql.NullString`, `sql.NullInt64` for nullable fields, convert after scanning with `.Valid` check
- **RETURNING Clause**: Use `Suffix("RETURNING id")` on INSERT to capture auto-generated IDs via `Scan(&entity.ID)`
- **Transaction Support**: Repos receive `*sql.DB`, services handle transaction boundaries when multi-repo atomicity needed

## ANTI-PATTERNS
- **Raw SQL**: NEVER write raw SQL strings. Always use Squirrel fluent API (`Select`, `Insert`, `Update`, `Delete`)
- **Skipping Error Checks**: Always check `err != nil` after `ToSql()`, `QueryRow()`, `Query()`, and `Scan()`
- **Missing defer rows.Close()**: When using `Query()` (multi-row), always `defer rows.Close()` to prevent connection leaks
- **Returning Models Directly**: For complex queries with joins, use local DTO structs instead of forcing domain models
- **Ignoring RowsAffected**: On UPDATE/DELETE, check `RowsAffected()` to detect if record existed, return `ErrNotFound` if 0
