# Roadmap Pengembangan — SneakVault
## Platform E-Commerce Sepatu (Monorepo: Next.js + Golang Gin Clean Modular + Midtrans Sandbox)

Dokumen ini memetakan tahapan pengerjaan proyek **SneakVault** dari persiapan lingkungan monorepo & Docker lokal hingga integrasi penuh pembayaran Midtrans Sandbox, pengujian, CI/CD GitHub Actions, serta fitur lanjutan.

> **Cara memakai ceklist:** Ubah `- [ ]` menjadi `- [x]` setiap kali sebuah tugas selesai dikerjakan dan diverifikasi.

> **Definition of Done (per fase fitur):** selain checklist UI/API, modul yang selesai **wajib** punya *unit test* relevan (backend `service`/adapter kritis; frontend schema/filter/store/util) dan lulus CI (`go test -race ./...`, `npm run test`). Lihat PRD §8.

---

## Ringkasan Fase

- **Fase 0:** Persiapan Monorepo, Docker Compose Lokal & CI/CD Dasar
- **Fase 1:** Fondasi Backend Clean Modular (`platform`, `shared`, Migrasi DB) & Frontend UI Kit
- **Fase 2:** Modul Member (`member` — Auth JWT, Redis Blacklist & Alamat Pengiriman)
- **Fase 3:** Modul Katalog (`catalog` — Kategori, Produk, Varian Ukuran & Cache Redis)
- **Fase 3.5:** Fondasi Unit Test Berkelanjutan (Backend + Frontend Vitest + CI Gate)
- **Fase 4:** Keranjang Belanja (`cart`) & Alur Checkout + Midtrans Snap Sandbox (`order` & `payment`)
- **Fase 5:** Webhook Midtrans Idempoten, Rekonsiliasi Stok & Riwayat Pesanan Member
- **Fase 6:** Pengujian Menyeluruh, Hardening Keamanan OWASP & Optimasi Performa
- **Fase 7:** Tahap 1.5 / Pasca-MVP (Panel Admin & Peningkatan Lanjutan)

---

## Fase 0: Persiapan Monorepo, Docker Compose Lokal & CI/CD Dasar

**Tujuan:** Menyiapkan struktur folder monorepo (`frontend/` dan `backend/`), layanan infrastruktur lokal gratis via Docker Compose, serta pipeline awal GitHub Actions.

- [x] Buat struktur folder monorepo (`backend/`, `frontend/`, `deploy/nginx/`, `.github/workflows/`) sesuai `PRD.md` dan `AI_CODING_RULES.md`.
- [x] Buat `.gitignore` dan `.env.example` di root proyek (mencakup konfigurasi PostgreSQL, Redis, object storage/`MINIO_*`, JWT, dan Midtrans Sandbox).
- [x] Susun `docker-compose.yml` untuk jaringan `sneakvault-net` dengan layanan `postgres` (16), `redis` (7), `silo` (image **`pgsty/silo`**, API S3/MinIO-compatible; env app tetap `MINIO_*`), `backend` (Go + Air), dan `frontend` (Next.js).
- [x] Konfigurasikan `deploy/nginx/default.conf` (opsional) sebagai reverse proxy lokal (`/`, `/api`, `/s3`).
- [x] Siapkan `backend/Dockerfile` dan `frontend/Dockerfile` (multi-stage build) serta verifikasi *build* lokal.
- [x] Buat `.github/workflows/ci.yml` dengan *path filtering* untuk `backend/**` dan `frontend/**`.
- [x] Buat `.github/workflows/cd.yml` untuk *build* & *push* Docker *image* ke GitHub Container Registry (`ghcr.io`) saat *merge* ke `main`.
- [x] Verifikasi seluruh stack lokal menyala bersih dari nol dengan `docker compose up -d`.

---

## Fase 1: Fondasi Backend Clean Modular & Frontend UI Kit

**Tujuan:** Membangun lapisan infrastruktur & *shared* di Golang + Gin serta menyiapkan komponen UI, animasi, ikon, dan pedoman anti-slop di Next.js.

### Backend (`backend/internal/platform` & `backend/internal/shared`)
- [x] Implementasikan `platform/config` untuk memuat & memvalidasi *environment variables* saat *startup*.
- [x] Implementasikan `platform/postgres` (koneksi DB, *health check*, dan abstraksi `TransactionManager`).
- [x] Implementasikan `platform/redis` (koneksi Redis dan adapter `CacheStore` serta `RateLimiter`).
- [x] Implementasikan `platform/minio` (koneksi ke Silo via API S3/MinIO, pembuatan *bucket* otomatis, dan adapter `ObjectStorage` memakai `minio-go`).
- [x] Implementasikan `platform/midtrans` (adapter Midtrans Snap Sandbox dan *signature verifier*).
- [x] Implementasikan `shared/errors`, `shared/response` (format JSON standar & *pagination*), serta `shared/middleware` (*CORS*, *zerolog* terstruktur tanpa membocorkan rahasia, *rate limit* Redis, dan *JWT auth*).
- [x] Buat skrip migrasi awal (`golang-migrate`) untuk tabel `users`, `addresses`, `categories`, `products`, `product_images`, `product_variants`, `orders`, dan `order_items`.
- [x] Setup Swaggo (`swag init`) dan pastikan endpoint `/swagger/index.html` dapat diakses di lokal.

### Frontend (`frontend/src`)
- [x] Inisialisasi Next.js (App Router) + TypeScript, Tailwind CSS, TanStack Query, Zustand, React Hook Form, dan Zod.
- [x] Pasang **shadcn/ui** (CLI + `button`/`input`/`label`/`badge`; fondasi kompatibel **Origin UI**), **Motion Primitives**, dan **Phosphor Icons** (`@phosphor-icons/react`), serta terapkan acuan visual **AntiSlopUI** (lihat `frontend/docs/UI_KIT.md`).
- [x] Buat komponen `components/motion/` yang ringan dan menghormati `prefers-reduced-motion`.
- [x] Siapkan Axios instance dengan *interceptor* token autentikasi dan helper pemformatan mata uang/error.

---

## Fase 2: Modul Member (`member`) — Auth & Alamat Pengiriman

**Tujuan:** Menyediakan registrasi, *login*, *logout* aman dengan *blacklist* Redis, dan pengelolaan alamat pengiriman member.

### Backend (`backend/internal/modules/member`)
- [x] Buat `entity/`, `dto/`, `repository/`, `service/`, dan `handler/` untuk modul `member`.
- [x] Implementasikan `POST /api/v1/auth/register` dengan *hash password* menggunakan `bcrypt` dan validasi input.
- [x] Implementasikan `POST /api/v1/auth/login` yang mengembalikan JWT token (dengan *rate limiting* Redis).
- [x] Implementasikan `POST /api/v1/auth/logout` yang mencatat token ke Redis *blacklist* sampai masa berlakunya habis.
- [x] Implementasikan `GET /api/v1/addresses` dan `POST /api/v1/addresses` dengan pengecekan kepemilikan `user_id`.
- [x] Unit test `AuthService` (register/login/logout) dengan fake repository & blacklist.
- [x] Unit test `AddressService` (create/list + default ownership rules) dengan fake repository & transaction manager.

### Frontend (`frontend/src/features/auth`)
- [x] Buat halaman & form registrasi dan *login* menggunakan React Hook Form + Zod + komponen Origin UI/shadcn.
- [x] Implementasikan *auth state/guard* dan alur *logout* yang membersihkan sesi klien & memanggil endpoint *logout*.
- [x] Buat antarmuka manajemen alamat pengiriman member (tambah, pilih alamat utama, dan tampilkan di halaman *checkout*).
- [x] Unit test Zod schemas auth/alamat (`login` / `register` / `address`).

---

## Fase 3: Modul Katalog (`catalog`) — Kategori, Produk, Varian Ukuran & Redis Cache

**Tujuan:** Menyajikan katalog sepatu lengkap dengan filter ukuran/kategori/harga, halaman detail produk dengan *size picker* berbasis stok, dan *caching* Redis.

### Backend (`backend/internal/modules/catalog`)
- [x] Buat `entity/` murni (`Category`, `Product`, `ProductImage`, `ProductVariant`) tanpa dependensi ORM/Gin/Redis.
- [x] Implementasikan `GET /api/v1/categories` dengan *cache* Redis (`TTL` 5 menit) dan *cache invalidation* saat data berubah.
- [x] Implementasikan `GET /api/v1/products` dengan *pagination*, pencarian nama/merek, filter kategori, ukuran sepatu, rentang harga, ketersediaan stok, dan *sorting*.
- [x] Implementasikan `GET /api/v1/products/:slug` yang mengembalikan detail produk, gambar, serta daftar varian ukuran & sisa stoknya.
- [x] Sediakan kontrak `StockReserver` / `VariantReader` yang bersih agar dapat digunakan oleh modul `order` secara aman.
- [x] Unit test `CatalogService` (cache hit/miss, invalidation stok, mapping detail/varian) + entity `EffectivePrice`.

### Frontend (`frontend/src/features/catalog`)
- [x] Buat halaman katalog utama (`/`) dan halaman kategori (`/categories/[slug]`) dengan *Server Components* untuk SEO & *first load* cepat.
- [x] Buat komponen `FilterSidebar`, `ProductCard`, dan galeri produk (`next/image` + **Motion Primitives**) mengikuti pedoman **AntiSlopUI**.
- [x] Buat halaman detail produk (`/products/[slug]`) dengan `SizePicker` yang menonaktifkan ukuran berstok `0` dan membatasi jumlah sesuai sisa stok.
- [x] Integrasikan TanStack Query untuk *filter*, *search*, *pagination*, dan *cache/refetch* data katalog.
- [x] Unit test parser/filter katalog dan helper format mata uang/ukuran.

---

## Fase 3.5: Fondasi Unit Test Berkelanjutan (Backend + Frontend + CI)

**Tujuan:** Menetapkan standar pengujian industri agar setiap fase berikutnya bisa diverifikasi otomatis segera setelah selesai.

- [x] Dokumentasikan piramida pengujian, DoD per fase, dan gate CI di `docs/prd.md` §8 serta catatan DoD di roadmap ini.
- [x] Pastikan unit test backend existing (`member`, `catalog`, Midtrans signature) hijau dengan `go test -race ./...`.
- [x] Pasang **Vitest** di frontend (`npm run test`) untuk schema/filter/format murni.
- [x] Tambahkan langkah `npm run test` pada pipeline CI frontend.
- [x] Mulai Fase 4+: setiap PR `order`/`payment`/`cart` wajib menambah unit test modul terkait sebelum checklist fase dicentang.

---

## Fase 4: Keranjang Belanja (`cart`) & Checkout + Midtrans Snap Sandbox (`order` & `payment`)

**Tujuan:** Menghubungkan keranjang belanja dengan *checkout* yang *atomic* (anti-*overselling*) dan pembayaran *popup* Midtrans Snap mode Sandbox.

### Frontend (`frontend/src/features/cart` & `frontend/src/features/checkout`)
- [x] Implementasikan Zustand cart store (`persist`) berbasis kombinasi unik `product_id` + `product_variant_id` (ukuran sepatu).
- [x] Buat `CartDrawer` (dengan animasi **Motion Primitives** dan ikon **Phosphor Icons**) untuk ubah jumlah (`+` / `-`), hapus item, dan hitung subtotal *real-time*.
- [x] Validasi ulang stok varian ukuran saat membuka halaman keranjang / *checkout*.
- [x] Muat Midtrans `snap.js` (Sandbox) secara aman dan hubungkan tombol bayar ke `window.snap.pay(snapToken, callbacks)`.
- [x] Unit test cart store (add/update/remove/subtotal + clamp qty) dengan Vitest.

### Backend (`backend/internal/modules/order` & `backend/internal/modules/payment`)
- [x] Implementasikan `POST /api/v1/checkout` di modul `order` dengan **Database Transaction** dan *row-level locking* (`SELECT ... FOR UPDATE`) pada `product_variants`.
- [x] Pastikan total harga dan subtotal dihitung 100% di sisi backend dari data database otoritatif.
- [x] Buat record `orders` dan `order_items` berstatus `PENDING`, lalu panggil `PaymentGateway` (Midtrans Snap Sandbox) untuk memperoleh `snap_token` dan `redirect_url`.
- [x] Simpan `snap_token` & `snap_redirect_url` pada data `order` dan kembalikan ke frontend.
- [x] Unit test `order`/`payment` service (kalkulasi total, stok tidak cukup, mock `PaymentGateway`) sebelum checklist Fase 4 dicentang.

---

## Fase 5: Webhook Midtrans Idempoten, Rekonsiliasi Stok & Riwayat Pesanan

**Tujuan:** Memastikan status pembayaran Midtrans Sandbox tersinkronisasi otomatis ke database dan stok ukuran terjaga konsisten pada semua skenario pembayaran.

- [x] Siapkan *tunnel* lokal (Cloudflare Tunnel / `cloudflared`) untuk mengarahkan *notification URL* Midtrans Sandbox ke endpoint Gin lokal.
- [x] Implementasikan `POST /api/v1/payments/midtrans/notification` di modul `payment`.
- [x] Validasi `signature_key` (`SHA512(order_id + status_code + gross_amount + MIDTRANS_SERVER_KEY)`) sebelum memproses notifikasi.
- [x] Buat pemrosesan *webhook* bersifat **idempoten** dalam transaksi database:
  - [x] Status `settlement` / `capture` (accept) $\rightarrow$ ubah order menjadi `PAID`, catat `payment_type` dan `paid_at`.
  - [x] Status `expire` / `cancel` / `deny` $\rightarrow$ ubah order menjadi `EXPIRED` / `CANCELLED` / `FAILED` dan kembalikan stok ukuran ke `product_variants`.
- [x] Implementasikan `GET /api/v1/orders` dan `GET /api/v1/orders/:order_number` (dengan validasi kepemilikan `user_id` member).
- [x] Buat halaman riwayat & detail pesanan (`/account/orders`) di frontend beserta opsi lanjut bayar untuk order berstatus `PENDING`.

---

## Fase 6: Pengujian Menyeluruh, Hardening Keamanan OWASP & Optimasi Performa

**Tujuan:** Melengkapi piramida pengujian dengan *integration/concurrency*, audit OWASP, dan optimasi performa. *Unit test* modul seharusnya sudah ada sejak Fase 2–5 (lihat Fase 3.5 & PRD §8).

- [x] Lengkapi cakupan unit test yang masih tipis pada `order`/`payment`/`cart` (regresi sebelum harden).
- [x] Tulis *integration / concurrency test* (`go test -race`) untuk mensimulasikan beberapa *checkout* bersamaan pada varian ukuran dengan stok terbatas (anti-*overselling*).
- [x] Uji skenario *webhook* Midtrans duplikat (memastikan *idempotency* berjalan tanpa mengubah status/stok ganda).
- [x] Audit keamanan berbasis **OWASP Top 10** (cek *broken access control*, *SQL injection*, *XSS*, eksposur *secret*, *CORS*, *rate limit*, dan sanitasi *log* `zerolog`).
- [x] Audit performa halaman Next.js (*Server Components*, `next/image`, ukuran *bundle*, *re-render*) dan latensi endpoint katalog dengan Redis *cache hit* (`< 50ms` di lokal).
- [x] Pastikan seluruh *check* di `.github/workflows/ci.yml` dan `.github/workflows/cd.yml` lulus tanpa peringatan/error.

**Catatan hardening Fase 6:** JWT ownership + parameterized SQL + CORS allow-list tetap menjadi baseline; ditambah rate limit pada `/orders`, redaksi log secret (`RedactingWriter`), context cancel check sebelum Snap, assert HTTP 409 untuk konflik stok, gate integration concurrency/webhook + Redis cache hit categories/products `<50ms` di CI (`POSTGRES_*` / `REDIS_*`), serta guard FE (Server Component pages katalog, `next/image`, larangan `dangerouslySetInnerHTML`).

---

## Fase 7: Tahap 1.5 / Pasca-MVP (Pengembangan Lanjutan)

**Tujuan:** Menambahkan kapabilitas pengelolaan toko dan peningkatan pengalaman pengguna setelah alur inti MVP stabil.

- [x] Tambahkan *role-based access control* (`admin`) pada endpoint manajemen kategori, produk, dan varian ukuran sepatu.
- [x] Buat endpoint & antarmuka unggah gambar produk sepatu ke object storage S3-compatible (service Compose `silo`) dengan validasi tipe/ukuran file.
- [x] Tambahkan fitur *wishlist* member atau notifikasi status pesanan lanjutan.
- [x] Siapkan alur *deployment* otomatis ke server *staging*/produksi dari *image* di `ghcr.io` melalui `cd.yml`.

**Catatan Fase 7:** RBAC memakai JWT `role=admin` + middleware `RequireAdmin`; bootstrap admin lokal via `ADMIN_EMAIL` / `ADMIN_PASSWORD`. Unggah gambar memvalidasi magic bytes JPEG/PNG/WebP dan batas 5MB. Wishlist dipilih sebagai peningkatan member (tanpa infrastruktur notifikasi eksternal). CD men-*skip* SSH deploy jika `DEPLOY_HOST` belum diisi.