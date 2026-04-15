# 📄 PRD Final: OpticFlow — Vertical SaaS POS & Manajemen Toko Optik

## 1. Product Overview
* **Nama Produk:** OpticFlow
* **Brand Vibe:** "Clinical Precision meets Retail Warmth" (Teal, Navy, & Amber).
* **Tagline:** "Fokus Jualan Lensa, Bukan Pusing Ngurus Stok."
* **Deskripsi Singkat:** SaaS POS *all-in-one* khusus toko optik yang dibangun dengan performa tinggi. Memadukan kasir cepat (sistem DP), manajemen inventori matriks (Lensa SPH/CYL), pencatatan resep pasien seumur hidup, dan status lab *real-time*.
* **Target User Utama:** Pemilik toko optik mandiri/UMKM di Indonesia (1-5 outlet) dan karyawan kasir/optician.

## 2. Problem Statement & Objectives
* **Masalah Utama:**
    * Proses *pairing* frame dan lensa di kasir manual sangat lambat.
    * Input ribuan SKU lensa minus/silinder di POS biasa sangat merepotkan.
    * Pencatatan DP (Uang Muka) dan pelunasan sering tidak sinkron dengan Lab.
    * Resep pasien berupa kartu kertas mudah hilang.
* **Objectives Bisnis:**
    * Rilis MVP fungsional dalam waktu **3-4 minggu** (sangat realistis berkat Inertia.js).
    * Capai waktu transaksi kasir < 1.5 menit (dari pencarian pasien hingga cetak struk).
    * Akuisisi 50 toko optik dalam bulan pertama rilis.

## 3. Fitur Lengkap (Dibagi Phase)

### Phase 1 – MVP Core (Target: 3-4 Minggu)
*Fokus: Kasir jalan, DP tercatat, resep aman. Semua menggunakan Inertia render.*

* **Authentication & Multi-Tenant Setup**
    * Login standar (Email/Password).
    * Manajemen *Tenant* (Setiap toko memiliki konfigurasi mandiri).
* **Point of Sale (POS) & Transaksi**
    * UI Kasir 3 Kolom (Menu, Keranjang/Resep, Tagihan).
    * Dukungan pembayaran: **Lunas** atau **DP (Parsial)**.
    * Metode pembayaran (Pencatatan Manual): Tunai, Transfer, QRIS Statis.
    * Status Pesanan Lab: `Menunggu Lab` → `Sedang Diproses` → `Siap Diambil` → `Selesai`.
    * Cetak struk thermal via *browser printing*.
* **Inventory Management (Sistem Matriks)**
    * **Frame:** Data standar (Brand, Model, Warna, Harga).
    * **Lensa:** UI Input menggunakan **Matriks Grid** (Baris untuk SPH, Kolom untuk CYL).
* **CRM & Rekam Medis (Prescription)**
    * Database pasien (Nama, No WA).
    * Input form Resep: SPH, CYL, Axis, PD (OD/OS).
    * *Fuzzy search* via Go (Pencarian super cepat tanpa *delay*).

### Phase 2 – Otomatisasi & Retensi (Minggu 5-8)
*Fokus: Komunikasi ke pasien.*

* **WhatsApp Integration (via 3rd Party API lokal spt Watzap/Fonnte)**
    * Kirim struk PDF/Teks ke WA pasien otomatis.
    * Trigger WA otomatis ketika status pesanan berubah menjadi `Siap Diambil`.
* **Lens Configurator**
    * Otomatisasi rekomendasi harga: Pilih Frame A + Lensa Photochromic → Harga paket otomatis terhitung.
* **Role-Based Access Control (RBAC)**
    * Batasan akses: Owner (Semua akses), Kasir (Hanya POS & Pasien), Lab (Hanya lihat pesanan).

### Phase 3 – Scale & Analytics (Bulan 3+)
* **Laporan Finansial:** Laporan mutasi kas shift harian, margin profit per barang.
* **Multi-Branch Analytics:** Jika owner memiliki >1 cabang, dashboard sentral untuk melihat omset semua toko.
* **Reminder WA:** "Halo kak, sudah 1 tahun sejak beli kacamata, yuk periksa mata gratis di optik kami!"

---

## 4. Arsitektur Teknis & Non-Functional Requirements (NFR)

* **Tech Stack Utama:**
    * **Go Framework:** Go Fiber v2 (Performa *routing* dan API super cepat).
    * **Frontend:** Inertia.js + Svelte 5 + Tailwind CSS.
    * **Database:** SQLite (modernc.org driver).
    
* **Database Strategy (SaaS Pattern):**
    * **Master DB:** `data/master.db` - Menyimpan data semua tenants, users, sessions
    * **Tenant DB:** `data/tenants/{tenant_id}.db` - Satu file SQLite per toko optik
    * **Routing:** Single port (8080), hostname-based routing
      - `opticflow.app` → Portal (Master DB)
      - `{subdomain}.opticflow.app` → Tenant App (Tenant DB)
    * **Keuntungan:**
      - Isolasi data penuh per toko (keamanan maksimal)
      - Tidak ada cross-tenant locking (performance optimal)
      - Backup/restore per toko sangat mudah (copy 1 file)
      - Scalability tinggi (1 VPS 1GB RAM bisa handle 500+ tenants)
      - Unlimited tenants (tidak ada limit port)

* **Multi-Tenant Architecture:**
    * **Portal:** Landing page, register, login, onboarding, paywall
    * **Tenant App:** POS, inventory, lab tracking, reports
    * **Session:** Menyimpan `tenant_slug` untuk redirect ke subdomain yang benar
    * **Login Flow:** Login di portal → redirect ke `{slug}.opticflow.app/pos`

* **Performance:**
    * Respon halaman via Inertia harus di bawah `100ms`.
    * *Footprint* memori server sangat kecil (Go + SQLite hanya butuh VPS murah 1GB RAM untuk menampung ratusan toko).
    * Single port architecture memudahkan deployment dan scaling.

* **Keamanan:**
    * *Session based authentication* (bawaan Fiber/Inertia).
    * Hostname-based tenant resolution dengan validasi ketat.
    * Backup otomatis file SQLite ke S3 Object Storage (R2/AWS) setiap jam 12 malam via *cron job* Go.
    * Wildcard SSL untuk semua subdomain (*.opticflow.app).

---

## 5. Struktur Database Utama (Gambaran SQLite Schema)

Karena kita tidak lagi menggunakan PostgreSQL, kita maksimalkan tipe data yang didukung SQLite. 

```sql
-- Tabel Pasien
CREATE TABLE customers (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    phone TEXT UNIQUE,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Tabel Resep Pasien (History)
CREATE TABLE prescriptions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    customer_id INTEGER REFERENCES customers(id),
    sph_od REAL, cyl_od REAL, axis_od INTEGER, pd_od REAL,
    sph_os REAL, cyl_os REAL, axis_os INTEGER, pd_os REAL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Tabel Master Lensa (Induk)
CREATE TABLE lenses (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    brand TEXT,
    type TEXT,
    base_price REAL
);

-- Tabel Matriks Lensa (Penting untuk UI Grid)
CREATE TABLE lens_variants (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    lens_id INTEGER REFERENCES lenses(id),
    sph_value REAL,
    cyl_value REAL,
    stock INTEGER DEFAULT 0
);
CREATE INDEX idx_lens_matrix ON lens_variants(lens_id, sph_value, cyl_value);

-- Tabel Transaksi & DP
CREATE TABLE orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    invoice_no TEXT UNIQUE,
    customer_id INTEGER REFERENCES customers(id),
    total_amount REAL,
    dp_amount REAL,
    payment_status TEXT, -- 'UNPAID', 'PARTIAL', 'PAID'
    lab_status TEXT, -- 'WAITING', 'PROCESSING', 'READY', 'DELIVERED'
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

---

## 6. Success Metrics & Pricing Model
* **Kriteria Rilis:** Fitur POS 3 kolom berjalan mulus dirender oleh Inertia tanpa *full-page reload*. Tabel matriks SPH/CYL bisa di- *update* dan di- *query* tanpa cacat.
* **Pricing (SaaS Subscriptions):**
    * **Starter:** Rp 99.000 / bulan / outlet (Fitur Core, Maks 3 User).
    * **Pro:** Rp 149.000 / bulan / outlet (Integrasi WA Otomatis, Laporan Lengkap).
    * **Enterprise:** *Custom* (Sistem Gudang Sentral untuk optik besar).

--- 
Dokumen ini kini sudah 100% selaras dengan visi produkmu dan *stack* Laju.dev (Go/SQLite/Inertia). Perpaduan UI yang elegan (Teal/Navy) dan mesin Go di belakangnya akan membuat aplikasi ini terasa secepat kilat bagi kasir.
