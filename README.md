# 👓 OpticFlow

> **"Focus on Selling Lenses, Not Worrying About Stock."**

OpticFlow is a high-performance Vertical SaaS POS & Management System designed specifically for optical stores. It combines a lightning-fast cashier system (with down payment support), matrix-based lens inventory management (SPH/CYL), lifetime patient prescription records, and real-time lab order tracking.

Built on a foundation of **Go** speed and **Svelte 5** reactivity with a **Multi-Tenant Architecture** (1 SQLite database per tenant) using subdomain-based routing.

---

## 🎯 Why OpticFlow Exists

### The Problem

Optical store owners face unique challenges that generic POS systems can't solve:

| Problem | Impact |
|---------|--------|
| **Slow Lens Pairing Process** | Traditional POS requires manual entry of thousands of lens SKU combinations (sphere × cylinder) |
| **Complex DP (Down Payment) Tracking** | Partial payments often get mismatched with lab orders, causing accounting errors |
| **Lost Patient Prescriptions** | Paper-based prescription cards are easily lost, making repeat orders difficult |
| **No Lab Visibility** | Customers can't track their glasses production status, leading to constant follow-ups |
| **Inventory Management Nightmare** | Managing lens variants in regular POS is impractical (e.g., -1.50 SPH × -0.50 CYL vs -1.75 SPH × -0.50 CYL) |
| **No Customer Retention Tools** | Hard to track repeat customers and offer loyalty rewards |

### The Solution

OpticFlow is built **specifically for optical stores** with:

- ✅ **Matrix-based Lens Inventory** - Input lens stock in a SPH/CYL grid instead of thousands of individual SKUs
- ✅ **POS with DP Support** - Track partial payments and remaining balance automatically
- ✅ **Lab Order Tracking** - 4-stage workflow (Waiting → Processing → Ready → Delivered)
- ✅ **Lifetime Prescription Records** - Never lose a patient's prescription again
- ✅ **Customer Loyalty Program** - Tier-based points system to encourage repeat business
- ✅ **Multi-Tenant SaaS** - Each store gets isolated data with subdomain access

---

## 🚀 Key Features

### Phase 1 - MVP Core (Released)

#### Point of Sale (POS)
- ⚡ **3-Column POS Interface** - Products, Cart/Prescription, Billing in one view
- 💰 **Payment Flexibility** - Support for full payment (Lunas) or partial down payment (DP)
- 📝 **Manual Payment Methods** - Cash, Bank Transfer, QRIS (static)
- 🧾 **Thermal Receipt Printing** - Browser-based printing for standard thermal printers
- 🔍 **Fast Customer Search** - Fuzzy search for patient lookup in milliseconds
- 📦 **Lab Status Integration** - Orders automatically create lab tracking entries

#### Inventory Management

**Frame Management:**
- 📷 **Multiple Images** - Upload multiple photos per frame
- 🏷️ **Brand & Model Tracking** - Organize by brand, model, color, size
- 🔄 **Image Reordering** - Drag-and-drop to set primary image
- 📊 **Stock Alerts** - Low stock notifications

**Lens Matrix System:**
- 🔬 **SPH/CYL Grid Interface** - Input lens stock in a matrix (rows = sphere, columns = cylinder)
- 📈 **Bulk Stock Updates** - Update hundreds of lens variants at once
- 🏭 **Lens Type Support** - Single Vision, Progressive, Photochromic, etc.
- 💎 **Brand Management** - Hoya, Essilor, Zeiss, etc.

#### Patient & Prescription Management
- 👥 **Customer Database** - Store name, phone, membership date
- 📋 **Prescription History** - Lifetime records of all patient prescriptions
- 📝 **Complete RX Data** - SPH, CYL, Axis, PD for both eyes (OD/OS)
- 🔎 **Fuzzy Search** - Find patients by partial name or phone number
- 📤 **Export Functionality** - Export patient data to CSV/Excel

#### Lab Order Tracking
- 🔄 **4-Stage Workflow**
  - `Menunggu Lab` (Waiting)
  - `Sedang Diproses` (Processing)
  - `Siap Diambil` (Ready for Pickup)
  - `Selesai` (Delivered)
- 📍 **Order Detail View** - See full order with prescription and items
- 📞 **Customer Notifications** - Manual WhatsApp integration for status updates

#### Analytics Dashboard
- 📊 **Sales Metrics** - Daily, weekly, monthly revenue
- 📈 **Sales Trend** - Visualize growth over time
- 🏆 **Top Products** - Best-selling frames and lenses
- 🔄 **Customer Repeat Rate** - Track returning customer percentage

#### Stock Alerts
- ⚠️ **Low Stock Notifications** - Get alerted when frames/lenses run low
- 📦 **Inventory Count** - Quick view of total products

#### Supplier Management
- 🏭 **Supplier Database** - Track frame and lens suppliers
- 📞 **Contact Information** - Phone, email, address
- 💳 **Purchase History** - See past orders from each supplier

#### Customer Loyalty Program
- ⭐ **Tier-Based System** - Different levels based on spending
- 🔢 **Points Accumulation** - Earn points per purchase
- 🎁 **Points Redemption** - Redeem points for discounts
- 💲 **Tier Discounts** - Automatic discounts based on loyalty tier

#### Role-Based Access Control (RBAC)
- 👨‍💼 **Admin** - Full access to all features
- 💻 **Cashier** - POS, patients, prescriptions only
- 🔬 **Lab Technician** - Lab orders only
- 👁️ **Owner** - Analytics, reports, settings

### Phase 2 - Automation & Retention (Planned)

#### WhatsApp Integration
- 📱 **Automatic Receipt** - Send receipt PDF/text to customer's WhatsApp
- 🔔 **Order Ready Notifications** - Auto-trigger when status changes to "Ready"
- ⏰ **Follow-up Reminders** - "Your glasses are ready for pickup!"

#### Lens Configurator
- 🎯 **Smart Recommendations** - Auto-suggest lens based on prescription
- 💰 **Package Pricing** - Frame + Lens bundle pricing
- 🔍 **Lens Comparison** - Compare different lens types

### Phase 3 - Scale & Analytics (Future)

#### Multi-Branch Analytics
- 🏢 **Centralized Dashboard** - View all store performance in one place
- 📊 **Cross-Store Reports** - Compare sales between branches
- 💼 **Inventory Transfer** - Move stock between stores

#### Advanced Features
- 📧 **Email Reminders** - Annual eye exam reminders
- 🎂 **Birthday Promotions** - Auto-send birthday discounts
- 📱 **Mobile App** - Customer-facing app for order tracking

---

## 🛠️ Tech Stack

| Layer | Technology | Version |
|-------|------------|---------|
| **Language** | Go | 1.26+ |
| **Web Framework** | Go Fiber v2 | 2.52.5 |
| **Frontend** | Svelte | 5.55.0 |
| **SPA Bridge** | Inertia.js | 3.0.0 |
| **Database** | SQLite (modernc.org) | 1.39.1 |
| **Query Builder** | Squirrel | 1.5.4 |
| **Migrations** | Goose | 3.20.0 |
| **Styling** | Tailwind CSS | 4.2.2 |
| **Build Tool** | Vite | 8.0.3 |

---

## 🏗️ Multi-Tenant Architecture

OpticFlow uses a **database-per-tenant** pattern to ensure maximum data isolation and POS performance without cross-store write-locks:

```
┌─────────────────────────────────────────────────────────┐
│                    OpticFlow Platform                    │
├─────────────────────────────────────────────────────────┤
│                                                          │
│  ┌─────────────────┐    ┌─────────────────────────────┐ │
│  │   Portal        │    │   Tenant Apps               │ │
│  │   opticflow.app │───▶│   {slug}.opticflow.app      │ │
│  │                 │    │                             │ │
│  │  - Landing Page │    │  ┌────────────────────────┐ │ │
│  │  - Register     │    │  │  Toko Gajah            │ │ │
│  │  - Login        │    │  │  (toko-gajah.db)       │ │ │
│  │  - Onboarding   │    │  └────────────────────────┘ │ │
│  │  - Billing      │    │  ┌────────────────────────┐ │ │
│  └─────────────────┘    │  │  Optik Sejahtera       │ │ │
│                         │  │  (optik-sejahtera.db)  │ │ │
│  Master DB:             │  └────────────────────────┘ │ │
│  - Tenants list         │  ┌────────────────────────┐ │ │
│  - Global users         │  │  Vision Plus           │ │ │
│  - Sessions             │  │  (vision-plus.db)      │ │ │
│                         │  └────────────────────────┘ │ │
│                         └─────────────────────────────┘ │
└─────────────────────────────────────────────────────────┘
```

### Database Structure

| Database | Purpose | Contents |
|----------|---------|----------|
| **Master DB** (`data/master.db`) | Global data | Tenants list, global users, sessions, subscriptions |
| **Tenant DB** (`data/tenants/{slug}.db`) | Store-specific data | POS, inventory, prescriptions, lab orders |

### Benefits

- 🔒 **Complete Data Isolation** - Each store's data is in a separate file
- ⚡ **No Cross-Tenant Locking** - POS transactions don't block other stores
- 💾 **Easy Backup/Restore** - Copy one file to backup entire store
- 📈 **Scalable** - 1 VPS (1GB RAM) can handle 500+ tenants
- 🚀 **Unlimited Tenants** - No port limits, single port (8080) architecture

---

## 📂 Project Structure

```
opticflow.app/
├── app/
│   ├── handlers/      # HTTP controllers (parse requests, call services)
│   ├── middlewares/   # Tenant resolver, RBAC auth, CSRF, rate limiting
│   ├── models/        # DTOs and data structures
│   ├── repositories/  # Database queries (Squirrel SQL builder)
│   ├── services/      # Business logic (POS, inventory, lab, etc.)
│   └── session/       # Session infrastructure
├── data/
│   ├── master.db      # Global database
│   └── tenants/       # Per-tenant SQLite databases
├── frontend/
│   └── src/
│       ├── components/ # Reusable UI components
│       ├── pages/      # Inertia.js page components
│       └── main.ts     # Vite entry point
├── migrations/         # Database migrations (Goose)
├── routes/
│   └── web.go          # Route definitions
├── templates/          # HTML templates (inertia.html)
├── scripts/            # Deployment and maintenance scripts
├── docs/               # Comprehensive documentation
└── public/             # Static assets
```

---

## 🛠️ Development Setup

### Prerequisites

- Go >= 1.26
- Node.js >= 18
- Air (Go hot-reload): `go install github.com/air-verse/air@latest`
- SQLite3 CLI (optional, for manual data inspection)

### Installation

```bash
# Clone repository
git clone https://github.com/maulanashalihin/laju-go.git opticflow.app
cd opticflow.app

# Install dependencies (Go & Node)
go mod download && npm install

# Setup environment variables
cp .env.example .env
```

**Environment Configuration:**
Set `APP_DOMAIN=opticflow.test` and `PORTAL_DOMAIN=opticflow.test` in `.env` for local subdomain testing.

### Running the Server

This application requires **both** Go (backend) and Vite (frontend HMR) to run simultaneously:

```bash
npm run dev:all
```

- Go server runs on port `8080`
- Vite runs on a dynamic port (writes to `.vite-port`)
- Access the application at `http://localhost:8080`

### Multi-Tenant Local Setup

After creating a new store via onboarding, add the subdomain to your hosts file:

```bash
# One-time initialization
sudo ./scripts/manage-hosts.sh init

# Add tenant domain after onboarding (e.g., "Toko Gajah" → "toko-gajah")
sudo ./scripts/manage-hosts.sh add toko-gajah

# List all tenant domains
./scripts/manage-hosts.sh list

# Remove specific tenant
sudo ./scripts/manage-hosts.sh remove toko-gajah

# Cleanup all domains
sudo ./scripts/manage-hosts.sh cleanup
```

**Example workflow:**
```bash
# 1. Setup
sudo ./scripts/manage-hosts.sh init

# 2. After onboarding (slug: "toko-gajah")
sudo ./scripts/manage-hosts.sh add toko-gajah

# Output:
# ✓ Added toko-gajah.opticflow.test to /etc/hosts
#   You can now access: http://toko-gajah.opticflow.test

# 3. Access the store
# http://toko-gajah.opticflow.test/pos
```

📖 **Full Documentation:** [`docs/deployment/local-multi-tenant.md`](docs/deployment/local-multi-tenant.md)

### First Admin Setup

After registering an account on the main portal, you can promote it to Admin role directly in the Master DB:

```bash
sqlite3 data/master.db "UPDATE users SET role = 'admin' WHERE email = 'your@email.com';"
```

---

## 💡 Development Notes

### Inertia Rendering

Communication between Go and Svelte is bridged by Inertia.js. In the backend, use:

```go
inertiaService.Render(c, "Path/To/Svelte", props)
```

This automatically loads the component at `frontend/src/pages/Path/To/Svelte.svelte`.

### Database Migrations

- **Master DB:** Goose automatically runs migrations on server restart
- **Tenant DB:** Migrations are handled automatically when creating a new tenant via `TenantDBManager`

### CSRF Protection

The system uses strict CSRF protection. Every POST/PUT/PATCH request from Svelte (using `fetch` or `router.put()`) must include the `X-CSRF-Token` header.

Get the token using the helper:
```javascript
import { getCsrfToken } from '@/lib/utils/helpers'
const token = getCsrfToken()
```

### Request Conventions

| Method | Frontend Pattern | Backend Response |
|--------|-----------------|------------------|
| **POST** | `router.post()` | Always redirect (Post/Redirect/Get) |
| **PUT/PATCH** (same page) | `fetch()` | JSON `{ success: true }` |
| **PUT/PATCH** (navigate) | `router.put()` | Redirect |

---

## 📚 Documentation

See the [`docs/`](docs/README.md) directory for comprehensive guides:

### Getting Started
- [Introduction](docs/getting-started/introduction.md)
- [Installation](docs/getting-started/installation.md)
- [Configuration](docs/getting-started/configuration.md)

### Guides
- [Architecture](docs/guide/architecture.md)
- [Database](docs/guide/database.md)
- [Frontend](docs/guide/frontend.md)
- [Routing](docs/guide/routing.md)
- [Handlers](docs/guide/handlers.md)

### Deployment
- [One-Click Deployment](docs/deployment/one-click-deployment.md)
- [Production Deployment](docs/deployment/production.md)
- [Docker Deployment](docs/deployment/docker.md)
- [SQLite Configuration](docs/deployment/sqlite-configuration.md)

### Reference
- [API Reference](docs/reference/api-reference.md)
- [Project Structure](docs/reference/project-structure.md)
- [Environment Variables](docs/reference/environment.md)
- [Troubleshooting](docs/reference/troubleshooting.md)

---

## 🔧 Available Commands

| Command | Description |
|---------|-------------|
| `npm run dev` | Vite dev server (HMR) |
| `npm run dev:go` | Go server with Air (hot reload) |
| `npm run dev:all` | Both Vite + Air |
| `npm run build` | Frontend only |
| `npm run build:go` | Go binary only |
| `npm run build:all` | Frontend + Go binary |
| `npm run build:linux` | Cross-compile for Linux |
| `npm run serve` | Run production binary |
| `npm run db:migrate` | Run migrations |
| `npm run db:migrate:status` | Check migration status |
| `npm run db:migrate:down` | Rollback last migration |
| `npm run db:migrate:create` | Create new migration |
| `npm run db:refresh` | Reset database (DESTRUCTIVE) |

---

## 🏢 Production Deployment

### One-Click Deployment (Recommended)

```bash
# Configure deployment
cp .deploy.example .deploy
nano .deploy  # Set SERVER_USER, SERVER_HOST, SERVER_PATH, REPO_URL

# Deploy
npm run deploy
```

**What happens:**
1. Builds frontend + Go binary (linux/amd64)
2. Commits and pushes to GitHub
3. Auto-detects first deploy vs update
4. **First deploy:** Creates directory, clones repo, sets up systemd, configures .env
5. **Update deploy:** Pulls changes, rebuilds, restarts service

### Manual Deployment

```bash
# Build for Linux (from macOS/Windows)
GOOS=linux GOARCH=amd64 go build -o laju-go .
npm run build

# Upload to server
scp laju-go dist/ templates/ migrations/ public/ user@vps:/opt/opticflow/

# Restart service
ssh user@vps "systemctl restart opticflow"
```

---

## 📊 Performance & Security

### SQLite Optimizations (Auto-applied)

- `journal_mode=WAL` - Write-Ahead Logging
- `synchronous=NORMAL` - Balance speed/durability
- `cache_size=-16000` - 16MB cache
- `mmap_size=268435456` - 256MB memory-mapped I/O
- `busy_timeout=5000` - 5s lock wait timeout
- `max_open_conns=15` - Connection pool

### Security Features

- 🔐 **Session-based Authentication** - Database-backed persistent sessions
- 🛡️ **CSRF Protection** - Constant-time token comparison
- 🚫 **Rate Limiting** - Auth and password reset endpoints
- 🔒 **Role-Based Access Control** - Admin/User/Cashier/Lab roles
- 🌐 **Wildcard SSL** - Support for `*.opticflow.app` certificates
- 💾 **Automated Backups** - Scheduled SQLite backups to S3/R2

---

## 🤝 Contributing

Found a bug or want to contribute?

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

*Designed for clinical precision, built for retail warmth. 👓✨*
