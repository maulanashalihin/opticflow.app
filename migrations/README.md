# Migrations

## Struktur

```
migrations/
├── *.sql                  # Master DB migrations (data/master.db)
├── tenants/
│   └── 001_all_tables.sql # Tenant DB migrations (data/tenants/*.db)
└── README.md
```

---

## Master DB Migrations (`migrations/*.sql`)

- **Target**: `data/master.db`
- **Isi**: Global tables (users, tenants, subscriptions, sessions)
- **Format**: Terpisah per perubahan (0001, 0002, ... 0011)
- **Run**: Otomatis saat server start via `goose.Up()`

### Files:
- `0001-0007`: Core system tables (users, tenants, subscriptions)
- `0008-0011`: Business tables (frames, lenses, customers, orders, suppliers, loyalty, branches)

---

## Tenant DB Migrations (`migrations/tenants/*.sql`)

- **Target**: `data/tenants/*.db` (1 file per tenant)
- **Isi**: Tenant-specific tables (frames, lenses, customers, orders, dll)
- **Format**: **SATU FILE** untuk performance
- **Run**: Parallel execution via `TenantMigrator.MigrateAllTenants()`

### Kenapa Satu File?

**Performance!** Dengan parallel execution:
- 100 tenants × 1 file = **~10 detik**
- 100 tenants × 11 files = ~50 detik (5x lebih lambat)

### Migration File:
- `001_all_tables.sql`: Semua tabel tenant dalam 1 file

---

## Menambah Migration Baru

### Untuk Master DB:
```bash
goose -dir migrations sqlite create add_new_feature sql
# Creates: migrations/0012_add_new_feature.sql
```

### Untuk Tenant DB:
```bash
goose -dir migrations/tenants sqlite create add_new_feature sql
# Creates: migrations/tenants/002_add_new_feature.sql
```

Update `main.go` jika perlu increment version number.

---

## Manual Migration Commands

```bash
# Migrate master DB
goose -dir migrations sqlite data/master.db up

# Migrate specific tenant
goose -dir migrations/tenants sqlite data/tenants/aditya-makmur.db up

# Check migration status
goose -dir migrations sqlite data/master.db status
goose -dir migrations/tenants sqlite data/tenants/aditya-makmur.db status
```
