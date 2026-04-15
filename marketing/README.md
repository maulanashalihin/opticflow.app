# OpticFlow — Marketing Playbook: 0 → 10.000 Paid Users

> **Tagline:** "Fokus Jualan Lensa, Bukan Pusing Ngurus Stok."

---

## Apa Ini?

Panduan lengkap untuk mengembangkan OpticFlow dari **0 user** menjadi **10.000 paid users**, ditulis khusus untuk konteks pasar Indonesia dan UMKM optik.

---

## Produk dalam 1 Kalimat

**OpticFlow** adalah SaaS POS all-in-one untuk toko optik Indonesia — menggabungkan kasir, inventori matriks lensa (SPH/CYL), resep pasien digital, dan tracking lab real-time.

---

## Kenapa OpticFlow Bisa Menang

| Keunggulan | Detail |
|-----------|--------|
| **Vertical-specific** | Bukan POS generik. Ngerti SPH/CYL, resep OD/OS, dan workflow lab optik Indonesia |
| **Harga masuk akal** | Rp 99K-149K/bulan — lebih murah dari 1 hari gaji karyawan |
| **Infra murah** | Go + SQLite = 1 VPS 1GB RAM handle 500+ tenant. Cost dev sangat rendah |
| **Cepat dikembangkan** | Dibangun 1 malam. Iterasi cepat, fitur baru bisa deploy harian |
| **WhatsApp-first** | Integrasi WA = bahasa bisnis Indonesia. Bukan email-centric |
| **Made in Indonesia** | Bahasa, currency, workflow — semua sesuai kebiasaan optik lokal |

---

## Roadmap Overview

```
Phase 1 (0→100)     Phase 2 (100→1K)      Phase 3 (1K→10K)
Bulan 1-2            Bulan 3-6              Bulan 7-18
├── Validate         ├── Scale proven        ├── Build machine
├── WhatsApp DM      ├── Build team          ├── Multi-channel
├── Org content       ├── Google Ads          ├── Affiliate engine
├── Offline visit     ├── Workshops           ├── Partnership
├── Referral v1       ├── Referral v2         ├── PLG features
└── Trial optimize    ├── Testimoni            ├── Churn prevention
                      └── SEO blog             └── Pricing optimize
```

---

## File dalam Folder Ini

| File | Isi |
|------|-----|
| [`01-0-to-100.md`](./01-0-to-100.md) | Phase 1: Validasi & 100 user pertama. Landing page, WA outreach, konten organik, onboarding, referral v1. Budget: Rp 0-10M |
| [`02-100-to-1000.md`](./02-100-to-1000.md) | Phase 2: Scale channel yang proven. Sales team, Google Ads, workshop, partnership distributornya, referral v2, testimoni. Budget: Rp 30-117M |
| [`03-1000-to-10000.md`](./03-1000-to-10000.md) | Phase 3: Build mesin. Multi-channel growth engine, affiliate program, PLG features, churn prevention, pricing optimization, infra scale. Budget: Rp 500M-1.8B |
| [`BUDGET.md`](./BUDGET.md) | Breakdown budget detail per phase, unit economics, ROI projection, priority framework, contingency plan |

---

## Key Numbers

| Metric | Phase 1 End | Phase 2 End | Phase 3 End |
|--------|-------------|-------------|-------------|
| Paid Users | 100 | 1.000 | 10.000 |
| MRR | Rp 11.5M | Rp 115M | Rp 1.15B |
| Team Size | 1 (kamu) | 3-5 | 8-10 |
| Primary Channel | WA + organik | WA + Ads + workshop | Multi-channel |
| Churn Target | <15%/bln | <8%/bln | <5%/bln |

---

## Prinsip-Prinsip Kunci

### 1. Indonesia Context Matters

- **WhatsApp bukan opsi — itu default.** Semua komunikasi bisnis UMKM Indonesia pakai WA.
- **Harga sensitif.** Rp 99K/bulan itu sweet spot — lebih murah dari gaji karyawan per hari.
- **Trial>demo.** Orang Indonesia mau "coba dulu" sebelum bayar. 14 hari gratis = minimum, 21 hari lebih baik.
- **Offline masih kuat.** Workshop dan kunjungan langsung = conversion rate 3-5x lebih tinggi dari online.
- **Komunitas rapat.** 1 testimoni video dari optik yang sudah pakai > 1000 iklan digital.

### 2. Product-Led Growth dari Awal

- Setiap transaksi = branding opportunity ("Powered by OpticFlow" di nota)
- Setiap pasien yang cek status lab = exposure ke pemilik optik lain
- Onboarding gamification = user yang complete setup = 70% lebih mungkin convert

### 3. Churn adalah Enemy #1

```
Kalau kamu acquire 100 user/bulan tapi churn 15%:
Bulan 1: 100 user
Bulan 2: 100 + 85 baru - 15 churn = 185
Bulan 3: 185 + 85 baru - 28 churn = 242
...
Bulan 12: 570 user (BUKAN 1.000)
```

**Akuisisi tanpa retention = sisir air.**

### 4. Spend Berdasarkan Data, Bukan Feeling

- ROAS > 3x → Scale budget 20%/minggu
- ROAS 2-3x → Optimise, jangan scale  
- ROAS < 2x → Pause, fix, re-test
- CAC > LTV/3 → Stop channel, evaluasi

---

## Quick Start (Minggu 1)

Kalau kamu baca ini dan mau mulai SEKARANG:

1. ✅ Baca [`01-0-to-100.md`](./01-0-to-100.md) — fokus ke Step 1 (Landing Page) dan Step 3 (WhatsApp Outreach)
2. ✅ Setup landing page dengan 1 CTA: "Coba Gratis 14 Hari"
3. ✅ Buat list 100 toko optik dari Google Maps + Instagram
4. ✅ Kirim 15-20 WA personalisasi per hari
5. ✅ Buat 1 video demo 60 detik di CapCut (gratis)
6. ✅ Post di TikTok + IG Reels

**Target minggu pertama:** 5 trial signups. Bukan 100. Lima. Mulai dari situ.

---

## Catatan Teknis

Produk OpticFlow dibangun dengan:
- **Backend:** Go Fiber v2 + SQLite (modernc.org)
- **Frontend:** Svelte 5 + Inertia.js 3 + Tailwind CSS 4
- **Infra cost:** 1 VPS 1-2GB RAM = ~Rp 100.000/bulan untuk 500+ tenant
- **Multi-tenant:** Setiap toko optik dapat database terisolasi

Artinya: **Cost infra sangat rendah.** Hampir semua budget marketing langsung jadi acquisition cost — tidak terbakar di server.