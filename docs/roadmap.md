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
- **Fase 8:** Shell Admin Khas (Sidebar + Top Bar)
- **Fase 9:** Akun Member Utuh (Refresh Token, Profil & Alamat)
- **Fase 10:** Operasional Admin (Dashboard, Detail Order & Stok)
- **Fase 11:** Siklus Pesanan setelah Bayar (Batal PENDING & Pemenuhan)
- **Fase 12:** Notifikasi In-App Status Pesanan
- **Fase 13:** Rekonsiliasi Pembayaran
- **Fase 14:** Pemulihan Password
- **Fase 15:** Ulasan Produk
- **Fase 16:** Ongkir
- **Fase 17:** Kupon
- **Fase 18:** Laporan Admin
- **Fase 19:** Perapian Etalase dan Panel Admin
- **Fase 20:** Kebersihan Katalog dan Stok Etalase
- **Fase 21:** Pencarian, Merek, dan Panduan Ukuran
- **Fase 22:** Email Transaksi Pesanan
- **Fase 23:** Retur, Tukar Ukuran, dan Refund
- **Fase 24:** Checkout Tamu
- **Fase 25:** Bahasa Indonesia di Etalase
- **Fase 26:** Hardening Produksi
- **Fase 27:** Batas Waktu Pembayaran
- **Fase 28:** Ganti Email Profil
- **Fase 29:** Jejak Admin dan Ekspor Laporan
- **Fase 30:** Daftar Tunggu Restock
- **Fase 31:** Foto Ulasan
- **Fase 32:** Beberapa Peran Admin
- **Fase 33:** Ambil di Toko
- **Fase 34:** Multi-Gudang (opsional)
- **Fase 35:** Pemantauan Produksi

> **Cara cicil Fase 9–35:** setiap fase dikerjakan **backend dulu**, baru **frontend**. Jangan mulai frontend suatu fase sebelum endpoint + unit test backend fase itu hijau. Jangan mulai fase berikutnya sebelum subfase backend dan frontend fase berjalan selesai. Fase 19 memecah frontend menjadi 19B, 19C, 19D, 19E, dan 19F karena cakupannya lebar. Fase 20–35 masing-masing punya subfase `A` backend lalu `B` frontend. Fase 34 bersifat opsional dan boleh dilewati, sehingga Fase 35 bisa dimulai setelah 33B.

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

---

## Fase 8: Shell Admin Khas (Sidebar + Top Bar)

**Tujuan:** Memisahkan tampilan panel admin dari chrome toko member. Halaman `/admin*` memakai shell admin sendiri: **sidebar menu** untuk navigasi utama dan **top bar** untuk konteks halaman serta aksi akun, supaya area pengelola toko terasa khas dan tidak lagi menumpang navbar toko.

**Kondisi saat ini:** rute `/admin*` memakai grup `(admin)` dengan sidebar + top bar. Halaman toko member tetap memakai `SiteHeader`.

### Frontend (`frontend/src`)
- [x] Pindahkan rute admin ke layout/grup rute terpisah agar **tidak** merender `SiteHeader` toko (Catalog, Cart, Addresses, Wishlist, Checkout) di halaman `/admin*`.
- [x] Buat shell admin dengan **sidebar** tetap: branding pengelola, menu Overview, Categories, Products, dan Orders, plus state aktif sesuai rute.
- [x] Buat **top bar** admin: judul/konteks halaman, identitas admin yang sedang login, aksi **Sign out**, dan tautan kembali ke toko (`/`) tanpa mencampur menu belanja member.
- [x] Ganti `AdminNav` pill di tiap halaman admin; konten Overview, Categories, Products, detail produk, dan Orders dirender di area utama shell.
- [x] Buat sidebar **responsif**: tetap terlihat di desktop, bisa dibuka/ditutup di layar sempit tanpa menutup aksi utama.
- [x] Terapkan acuan **AntiSlopUI** + token brand SneakVault agar shell admin terasa khas (bukan dashboard generik), dengan Phosphor Icons dan motion ringan yang menghormati `prefers-reduced-motion`.
- [x] Pertahankan `AdminGuard` + `AuthGuard`: member tetap diarahkan keluar dari `/admin*`, guest tetap diarahkan ke login. Jangan mengandalkan penyembunyian menu saja sebagai kontrol akses.
- [x] Unit test helper navigasi admin (item menu, penanda rute aktif, pemetaan judul top bar) dengan Vitest.
- [x] Verifikasi di browser: login admin, navigasi sidebar ke semua halaman admin, top bar + sign out, sidebar mobile, member `/admin` tetap tertolak, dan halaman toko member tetap memakai `SiteHeader` semula.

**Catatan Fase 8:** rute `/admin*` pindah ke grup `(admin)` dengan shell gelap + aksen brand. Fitur CRUD kategori/produk/stok/gambar dan pemantauan order Fase 7 tidak diubah kecuali penyesuaian layout. Backend RBAC tidak berubah. Verifikasi visual browser sudah dicek manual dan aman.

---

## Fase 9: Akun Member Utuh (Refresh Token, Profil & Alamat)

**Tujuan:** Menutup gap PRD §4.3. Member dapat memperbarui sesi tanpa login ulang, mengelola profil, serta mengedit/menghapus/memilih alamat utama. Kerjakan backend dulu, lalu frontend.

### 9A — Backend (`backend/internal/modules/member`)
- [x] Implementasikan `POST /api/v1/auth/refresh`: validasi refresh token, tolak token *blacklist*/kedaluwarsa, terbitkan access + refresh baru, *rotate* refresh lama ke Redis *blacklist*.
- [x] Implementasikan `GET /api/v1/me` dan `PUT /api/v1/me` (ubah nama) dengan JWT; email tidak diubah.
- [x] Implementasikan `PUT /api/v1/me/password` (verifikasi password saat ini, hash bcrypt password baru).
- [x] Tambah migrasi `addresses.updated_at` bila belum ada.
- [x] Implementasikan `PUT /api/v1/addresses/:id`, `DELETE /api/v1/addresses/:id`, dan `PUT /api/v1/addresses/:id/default` dengan cek kepemilikan `user_id`; hanya satu alamat utama per member.
- [x] Jika alamat utama dihapus, tetapkan alamat tersisa tertua sebagai utama (atau biarkan kosong jika tidak ada sisa).
- [x] Perbarui Swagger dan samakan versi health API dengan fase berjalan.
- [x] Unit test `AuthService` refresh (sukses, kedaluwarsa, blacklist) dan `AddressService` update/delete/default + ownership.

### 9B — Frontend (`frontend/src/features/auth`)
- [x] Interceptor Axios: saat 401, coba `POST /auth/refresh` sekali, simpan token baru, ulangi request; jika refresh gagal, baru hapus sesi.
- [x] Buat halaman `/account/profile` untuk lihat/ubah nama dan ganti password (React Hook Form + Zod).
- [x] Tambah tautan Profile di header toko.
- [x] Lengkapi daftar alamat: edit, hapus, dan jadikan utama.
- [x] Unit test Zod schema profil, ganti password, dan alamat edit.
- [x] Verifikasi di browser: refresh sesi, edit profil, ganti password, CRUD alamat, checkout tetap memakai alamat utama.

**Catatan Fase 9:** refresh memakai refresh token yang sudah diterbitkan saat login. Jangan menaruh `JWT_SECRET` atau refresh token di log.

---

## Fase 10: Operasional Admin (Dashboard, Detail Order & Stok)

**Tujuan:** Mengisi shell admin Fase 8 dengan kerjaan pengelola toko sesuai PRD §4.5. Kerjakan backend dulu, lalu frontend.

### 10A — Backend (`backend/internal/modules/catalog` & `order`)
- [x] Perluas `GET /api/v1/admin/orders` dengan filter `status`, pencarian `order_number`, dan *pagination* yang sudah ada.
- [x] Implementasikan `GET /api/v1/admin/orders/:order_number` (item, snapshot alamat, pembayaran, status) khusus admin.
- [x] Implementasikan `GET /api/v1/admin/dashboard`: jumlah produk, order per status, daftar varian `stock <= 3`.
- [x] Pastikan `PUT /api/v1/admin/products/:id` dapat mengaktifkan ulang produk (`is_active = true`) dan invalidasi cache katalog.
- [x] Implementasikan `PUT /api/v1/admin/products/:id/images/:imageId/primary` sehingga hanya satu foto utama per produk (transaksi + unique index parsial).
- [x] Perbarui Swagger rute admin baru.
- [x] Unit test filter/detail order admin, dashboard stok menipis, reaktivasi produk, dan set foto utama.

### 10B — Frontend (`frontend/src/features/admin`)
- [x] Perluas Overview: kartu ringkasan + daftar stok menipis, tautan ke produk terkait.
- [x] Tambah filter status dan pencarian nomor order di `/admin/orders`.
- [x] Buat halaman detail order admin `/admin/orders/[orderNumber]`.
- [x] Tambah aksi aktifkan ulang produk nonaktif di daftar/detail produk.
- [x] Tambah aksi “Set as primary” pada galeri foto produk.
- [x] Unit test helper filter order admin dan label stok menipis.
- [x] Verifikasi di browser: dashboard, filter/detail order, reaktivasi produk, foto utama, member tetap ditolak dari `/admin*`.

**Catatan Fase 10:** RBAC `RequireAdmin` tetap wajib di backend. Jangan mengandalkan penyembunyian menu frontend.

---

## Fase 11: Siklus Pesanan setelah Bayar (Batal PENDING & Pemenuhan)

**Tujuan:** Melengkapi PRD §4.4 poin 5–6. Member dapat membatalkan order `PENDING`; admin memajukan pemenuhan setelah `PAID`. Kerjakan backend dulu, lalu frontend.

### 11A — Backend (`backend/internal/modules/order`)
- [x] Migrasi: perluas `orders.status` (`PROCESSING`, `SHIPPED`, `DELIVERED`) plus kolom `tracking_number` dan `shipped_at`.
- [x] Implementasikan `POST /api/v1/orders/:order_number/cancel` untuk pemilik order berstatus `PENDING`; kembalikan stok dalam transaksi; *idempoten* jika sudah `CANCELLED`.
- [x] Tolak cancel untuk order milik user lain dan untuk status selain `PENDING`.
- [x] Implementasikan `PUT /api/v1/admin/orders/:order_number/fulfillment` dengan transisi berurutan `PAID` → `PROCESSING` → `SHIPPED` → `DELIVERED`; `tracking_number` wajib saat `SHIPPED`.
- [x] Pastikan webhook Midtrans tidak menimpa status pemenuhan (`PROCESSING` / `SHIPPED` / `DELIVERED`).
- [x] Perbarui `IsTerminal` / aturan stok agar status pemenuhan tidak melepas atau menahan stok secara keliru.
- [x] Perbarui Swagger.
- [x] Unit test cancel (sukses, ownership, status salah, idempoten, stok kembali) dan fulfillment (urutan status, resi wajib, webhook tidak menimpa).

### 11B — Frontend (`frontend/src/features/orders` & `admin`)
- [x] Tampilkan tombol batalkan di detail order member jika status `PENDING`, dengan konfirmasi.
- [x] Tampilkan status pemenuhan, nomor resi, dan waktu kirim di riwayat/detail order member.
- [x] Di detail order admin, tampilkan aksi maju status + input resi saat menandai `SHIPPED`.
- [x] Perbarui badge status agar mencakup `PROCESSING` / `SHIPPED` / `DELIVERED`.
- [x] Unit test helper label status order dan validasi form resi.
- [x] Verifikasi di browser: cancel PENDING mengembalikan stok, lanjut bayar tetap ada, admin fulfillment berurutan, member tidak bisa cancel order `PAID`.

**Catatan Fase 11:** refund Midtrans untuk order `PAID` di luar cakupan. Harga dan stok tetap dihitung/dikunci di backend.

---

## Fase 12: Notifikasi In-App Status Pesanan

**Tujuan:** Menggantikan opsi notifikasi yang ditunda di Fase 7. Member mendapat kabar perubahan status pesanan di dalam aplikasi, tanpa email/push berbayar. Kerjakan backend dulu, lalu frontend.

### 12A — Backend (`backend/internal/modules/notification`)
- [x] Buat modul `notification` (`entity/`, `dto/`, `repository/`, `service/`, `handler/`) dan migrasi tabel `notifications`.
- [x] Buat notifikasi saat status order berubah: webhook (`PAID` / `EXPIRED` / `FAILED` / `CANCELLED`), cancel member, dan fulfillment admin.
- [x] Implementasikan `GET /api/v1/notifications` (pagination), `GET /api/v1/notifications/unread-count`, `PUT /api/v1/notifications/:id/read`, dan `PUT /api/v1/notifications/read-all` dengan cek kepemilikan.
- [x] Pastikan pembuatan notifikasi tidak menggagalkan transaksi order/webhook jika insert notifikasi gagal setelah status order tersimpan; catat error di log tanpa secret.
- [x] Perbarui Swagger.
- [x] Unit test pembuatan notifikasi per jenis status, ownership read, dan unread count.

### 12B — Frontend (`frontend/src/features/notification`)
- [x] Tampilkan ikon lonceng + badge unread di header toko untuk member yang login.
- [x] Buat panel/halaman daftar notifikasi, tandai satu atau semua sudah dibaca, dan tautkan ke detail order terkait.
- [x] Polling ringan atau refetch saat fokus jendela; jangan memakai layanan pihak ketiga.
- [x] Unit test helper label notifikasi dan unread badge.
- [x] Verifikasi di browser: bayar/cancel/fulfillment memunculkan notifikasi, badge berkurang setelah dibaca, member lain tidak melihat notifikasi orang lain.

**Catatan Fase 12:** notifikasi hanya in-app. Email/SMS/push eksternal tidak masuk fase ini.

---

## Fase 13: Rekonsiliasi Pembayaran

**Tujuan:** Order `PENDING` tetap bisa berubah status jika webhook Midtrans tidak sampai. Status diambil dari Midtrans, bukan dari client. Kerjakan backend dulu, lalu frontend.

### 13A — Backend (`backend/internal/modules/payment` & `order`)
- [x] Saat member membuka detail order `PENDING`, daftar order, atau admin membuka detail order `PENDING`, backend mengecek status transaksi ke Midtrans Core API.
- [x] Terapkan hasil status dengan aturan webhook yang sudah ada: `settlement` / `capture` menjadi `PAID`, sedangkan `expire` / `cancel` / `deny` / `failure` mengembalikan stok.
- [x] Pastikan rekonsiliasi idempoten dan tidak bentrok dengan webhook yang datang belakangan.
- [x] Abaikan settlement terlambat setelah order `CANCELLED`, `EXPIRED`, atau `FAILED`.
- [x] Jika Midtrans gagal dihubungi, detail order tetap dikembalikan dengan status lokal dan error dicatat tanpa secret.
- [x] Jalankan pemeriksaan berkala untuk order `PENDING` yang sudah lewat batas waktu bayar.
- [x] Buat notifikasi in-app setelah rekonsiliasi mengubah status, tanpa menggagalkan pembacaan order jika notifikasi gagal.
- [x] Perbarui Swagger.
- [x] Unit test rekonsiliasi sukses, status masih pending, Midtrans gagal, idempotensi, dan settlement terlambat.

### 13B — Frontend (`frontend/src/features/orders`)
- [x] Detail order `PENDING` menampilkan status terbaru setelah halaman dibuka atau dimuat ulang.
- [x] Jika status sudah `PAID`, tombol lanjut bayar dan batalkan hilang.
- [x] Jika status sudah `EXPIRED`, `FAILED`, atau `CANCELLED`, tampilkan status itu dan jangan tawarkan pembayaran ulang pada order yang sama.
- [x] Unit test helper tampilan status order `PENDING` setelah rekonsiliasi.
- [x] Verifikasi di browser: order yang sudah settlement di Midtrans berubah menjadi `PAID` setelah detail order dibuka, meskipun webhook sempat tidak masuk.

**Catatan Fase 13:** client tidak boleh mengirim status pembayaran. Harga, stok, dan status tetap ditentukan backend.

---

## Fase 14: Pemulihan Password

**Tujuan:** Member yang lupa password menerima tautan reset lewat Gmail SMTP, lalu membuat password baru. Kerjakan backend dulu, lalu frontend.

### 14A — Backend (`backend/internal/modules/member`)
- [x] Buat migrasi tabel `password_reset_tokens`.
- [x] Implementasikan `POST /api/v1/auth/forgot-password` dengan respons generik, rate limit Redis, token sekali pakai, dan masa berlaku 30 menit.
- [x] Simpan token dalam bentuk hash. Jangan simpan atau log token mentah.
- [x] Implementasikan `POST /api/v1/auth/reset-password`: validasi token, hash password baru dengan bcrypt, lalu tandai token terpakai.
- [x] Setelah reset berhasil, refresh token lama akun itu tidak boleh dipakai lagi.
- [x] Kirim tautan reset memakai Gmail SMTP (`smtp.gmail.com:587`, STARTTLS) dan App Password dari `.env`. Jangan memakai password akun Gmail.
- [x] Jangan kembalikan token atau tautan reset di respons API. Jangan tulis App Password, token, atau tautan reset ke log.
- [x] Jika email tidak terdaftar, jangan kirim email dan tetap kembalikan respons generik.
- [x] Unit test memakai mailer palsu, tanpa memanggil Gmail sungguhan.
- [x] Perbarui Swagger dan `.env.example` untuk `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, dan `SMTP_FROM`.
- [x] Unit test forgot password generik, token kedaluwarsa, token dipakai ulang, dan reset sukses.

### 14B — Frontend (`frontend/src/features/auth`)
- [x] Tambah tautan lupa password di halaman login.
- [x] Buat halaman permintaan reset dan halaman password baru dengan React Hook Form + Zod.
- [x] Setelah reset berhasil, arahkan member ke login.
- [x] Unit test Zod schema lupa password dan reset password.
- [x] Verifikasi di browser: email reset masuk ke inbox, tautan bisa dipakai sekali, token lama ditolak, dan login memakai password baru.

**Catatan Fase 14:** pengiriman email memakai Gmail SMTP gratis dengan App Password. Jangan memakai layanan email/SMS berbayar. Jangan bocorkan apakah sebuah email terdaftar.

---

## Fase 15: Ulasan Produk

**Tujuan:** Member dapat mengulas sepatu setelah pesanannya `DELIVERED`. Kerjakan backend dulu, lalu frontend.

### 15A — Backend (`backend/internal/modules/review`)
- [x] Buat modul `review` dan migrasi tabel `product_reviews`.
- [x] Implementasikan `POST /api/v1/reviews` hanya untuk pemilik order `DELIVERED` yang berisi produk itu.
- [x] Batasi satu ulasan per member per produk. Rating wajib 1–5, komentar maksimal 500 karakter.
- [x] Implementasikan `PUT /api/v1/reviews/:id` dan `DELETE /api/v1/reviews/:id` dengan cek kepemilikan.
- [x] Implementasikan `GET /api/v1/products/:slug/reviews` untuk ulasan publik, rata-rata rating, dan jumlah ulasan.
- [x] Implementasikan `GET /api/v1/admin/reviews` dan `PUT /api/v1/admin/reviews/:id/visibility`.
- [x] Ulasan tersembunyi tidak tampil di publik dan tidak masuk rata-rata.
- [x] Perbarui Swagger.
- [x] Unit test ulasan sukses, order belum delivered, produk tidak ada di order, ulasan ganda, ownership, dan ulasan tersembunyi.

### 15B — Frontend (`frontend/src/features/review`)
- [x] Tampilkan rata-rata rating dan daftar ulasan di halaman detail produk.
- [x] Di detail order `DELIVERED`, tampilkan form ulasan untuk produk yang belum diulas.
- [x] Member dapat mengubah atau menghapus ulasannya sendiri.
- [x] Admin dapat menyembunyikan atau menampilkan kembali ulasan.
- [x] Unit test schema ulasan dan helper rata-rata rating.
- [x] Verifikasi di browser: ulasan muncul setelah `DELIVERED`, member lain tidak bisa mengubah ulasan itu, dan ulasan tersembunyi hilang dari halaman produk.

**Catatan Fase 15:** ulasan hanya untuk pembelian yang sudah diterima. Guest boleh membaca ulasan, tetapi tidak boleh menulis.

---

## Fase 16: Ongkir

**Tujuan:** Checkout menagih ongkir berdasarkan kota alamat, dihitung di backend. Kerjakan backend dulu, lalu frontend.

### 16A — Backend (`backend/internal/modules/order`)
- [x] Buat migrasi `shipping_rates` dan kolom order `items_subtotal` serta `shipping_fee`.
- [x] Isi tarif default. Kota tanpa tarif memakai tarif default itu.
- [x] Implementasikan CRUD tarif ongkir admin. Hanya satu tarif default, dan tarif default tidak dihapus.
- [x] Implementasikan `POST /api/v1/checkout/quote` untuk subtotal, ongkir, dan total tanpa membuat order.
- [x] Saat checkout, hitung ongkir dari kota alamat milik member. Abaikan ongkir yang dikirim client.
- [x] `total_amount` yang dikirim ke Midtrans sama dengan subtotal produk ditambah ongkir.
- [x] Detail order member dan admin mengembalikan rincian subtotal, ongkir, dan total.
- [x] Perbarui Swagger.
- [x] Unit test tarif kota, tarif default, quote, dan checkout yang menolak ongkir dari client.

### 16B — Frontend (`frontend/src/features/checkout` & `admin`)
- [x] Checkout menampilkan subtotal, ongkir, dan total setelah alamat dipilih.
- [x] Detail order member dan admin menampilkan rincian yang sama.
- [x] Admin dapat menambah, mengubah, dan menghapus tarif kota, serta mengubah tarif default.
- [x] Unit test helper format rincian ongkir.
- [x] Verifikasi di browser: ganti alamat mengubah ongkir, total Snap mengikuti total backend, dan member tidak bisa membuka pengaturan tarif.

**Catatan Fase 16:** jangan memakai API kurir berbayar. Ongkir adalah tarif toko per kota.

---

## Fase 17: Kupon

**Tujuan:** Admin membuat kupon, member memakainya saat checkout, dan diskon dihitung di backend. Kerjakan backend dulu, lalu frontend.

### 17A — Backend (`backend/internal/modules/coupon` & `order`)
- [x] Buat modul `coupon` serta migrasi `coupons`, `coupon_redemptions`, dan kolom order `coupon_code` plus `discount_amount`.
- [x] Implementasikan daftar, buat, dan ubah kupon admin.
- [x] Perluas `POST /api/v1/checkout/quote` agar menerima kode kupon dan mengembalikan diskon.
- [x] Saat checkout, hitung diskon dari subtotal produk. Ongkir tidak didiskon. Satu checkout hanya satu kupon.
- [x] Tolak kupon nonaktif, kedaluwarsa, di bawah minimum, atau habis kuota.
- [x] Catat pemakaian saat order dibuat. Kembalikan pemakaian jika order `CANCELLED`, `EXPIRED`, atau `FAILED`.
- [x] `total_amount` Midtrans sama dengan subtotal dikurangi diskon, ditambah ongkir.
- [x] Perbarui Swagger.
- [x] Unit test diskon persen, diskon nominal, batas diskon, kuota, kupon kedaluwarsa, dan pengembalian pemakaian.

### 17B — Frontend (`frontend/src/features/checkout` & `admin`)
- [x] Checkout punya kolom kode kupon dan menampilkan diskon dari hasil quote backend.
- [x] Detail order member dan admin menampilkan kode kupon dan nominal diskon.
- [x] Admin dapat membuat, mengubah, dan menonaktifkan kupon.
- [x] Unit test schema kupon dan helper tampilan diskon.
- [x] Verifikasi di browser: kupon sah mengurangi total, kupon tidak sah ditolak, dan member tidak bisa membuka pengelolaan kupon.

**Catatan Fase 17:** diskon dari client tidak dipercaya. Total akhir tetap dihitung backend sebelum Snap dibuat.

---

## Fase 18: Laporan Admin

**Tujuan:** Admin melihat omzet dan produk yang bergerak pada rentang tanggal. Kerjakan backend dulu, lalu frontend.

### 18A — Backend (`backend/internal/modules/order`)
- [x] Implementasikan `GET /api/v1/admin/reports` dengan filter tanggal mulai dan akhir.
- [x] Omzet hanya dari order `PAID`, `PROCESSING`, `SHIPPED`, dan `DELIVERED`.
- [x] Kembalikan jumlah order dibayar, produk terlaris, dan ukuran yang paling sering habis.
- [x] Tolak akses member dan guest.
- [x] Perbarui Swagger.
- [x] Unit test rentang tanggal, status yang masuk omzet, dan penolakan akses non-admin.

### 18B — Frontend (`frontend/src/features/admin`)
- [x] Tambah menu Reports di shell admin.
- [x] Tampilkan filter tanggal, kartu omzet, daftar produk terlaris, dan ukuran yang sering habis.
- [x] Unit test helper rentang tanggal laporan.
- [x] Verifikasi di browser: admin melihat laporan, member ditolak dari `/admin/reports`, dan order yang belum dibayar tidak masuk omzet.

**Catatan Fase 18:** laporan hanya membaca data. Jangan mengubah status order atau stok dari halaman ini. Omzet memakai `total_amount` dan wajib bisa dicocokkan lewat subtotal, diskon, dan ongkir. Produk terlaris memakai `line_subtotal` sebelum diskon. Ukuran yang sering habis memakai jumlah terjual pada order berbayar, bukan stok saat ini. Nama produk dan ukuran memakai snapshot order.

---

## Fase 19: Perapian Etalase dan Panel Admin

**Tujuan:** Merapikan tampilan toko dan panel admin supaya data lebih mudah dibaca, aksi merusak terkonfirmasi, dan pengunjung pertama melihat landing. Setelah etalase dasar selesai, selaraskan Tailwind dengan komponen shadcn, lalu perkaya landing. Kerjakan backend dulu, lalu frontend per subfase.

### 19A — Backend (`backend/internal/modules/catalog` dan `order`)
- [x] Daftar order admin dan member mengembalikan 1–3 foto pratinjau item dari foto utama produk saat ini.
- [x] Daftar produk publik dan admin mengembalikan `description`.
- [x] Tolak deskripsi produk yang kosong atau di luar 20–2000 karakter.
- [x] Buat migrasi baru yang memperpanjang deskripsi seed. Jangan ubah migrasi lama.
- [x] Perbarui Swagger.
- [x] Unit test foto pratinjau order, deskripsi pada daftar produk, dan penolakan deskripsi tidak sah.

### 19B — Font dan admin (`frontend/src`)
- [x] Ganti font judul ke Fraunces dan font isi ke Outfit, di-host sendiri.
- [x] Form tambah/edit kategori, ongkir, dan kupon memakai dialog. Tambah produk memakai dialog. Edit produk, varian, stok, dan foto tetap di halaman detail.
- [x] Setelah produk dibuat, admin masuk ke halaman detail. Deskripsi memakai textarea dan wajib diisi. Pilihan kategori memakai Select.
- [x] Alert dialog untuk hapus kategori, hapus ongkir, nonaktifkan kupon, nonaktifkan produk, hapus foto, sembunyikan ulasan, dan kirim pesanan.
- [x] Toast hanya untuk hasil aksi. Skeleton di halaman admin. Foto muncul di daftar produk dan daftar order.
- [x] Unit test helper form atau konfirmasi yang berubah.
- [x] Verifikasi di browser: dialog admin, konfirmasi hapus, foto di daftar, dan font baru.

### 19C — Dashboard admin (`frontend/src/features/admin`)
- [x] Tampilkan ringkasan angka, chart status order, dan chart atau daftar stok menipis.
- [x] Tampilkan omzet bulan berjalan dari laporan yang sudah ada.
- [x] Kartu status membuka daftar order dengan filter status itu.
- [x] Skeleton saat data dashboard belum datang.
- [x] Verifikasi di browser: chart terbaca, omzet bulan ini cocok dengan laporan, dan kartu status membuka filter yang benar.

### 19D — Toko (`frontend/src`)
- [x] `/` menjadi landing: hero, kategori, produk terbaru, produk yang masih ada stok, dan carousel.
- [x] Katalog pindah ke `/catalog`. Kartu produk menampilkan cuplikan deskripsi. Detail produk menampilkan deskripsi lengkap.
- [x] Rapikan navbar, tambah pencarian di header, dan tambah footer toko.
- [x] Menu akun member, termasuk notifikasi di desktop. Perbaiki tautan lama yang menganggap `/` sebagai katalog.
- [x] Form dan hapus alamat memakai dialog dan alert dialog. Skeleton, empty state, dan toast saat produk masuk keranjang.
- [x] Login, register, lupa password, reset password, profil, dan checkout tetap berupa halaman.
- [x] Unit test helper rute katalog atau landing yang berubah.
- [x] Verifikasi di browser: landing, katalog di `/catalog`, navbar, akun member, dan deskripsi produk.

### 19E — Tailwind v4 dan animasi overlay (`frontend/`)
- [x] Naikkan Tailwind CSS ke v4 supaya class shadcn `base-nova` benar-benar terbentuk, termasuk `tw-animate-css`.
- [x] Pindahkan token tema dari `tailwind.config.ts` ke CSS, lalu sesuaikan PostCSS dan `globals.css`.
- [x] Pastikan dialog, alert dialog, dan select memakai animasi masuk/keluar yang halus.
- [x] Tambah animasi masuk/keluar pada panel lonceng notifikasi dan menu akun. Hormati `prefers-reduced-motion`.
- [x] Unit test helper animasi atau overlay yang berubah, jika ada.
- [x] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [x] Verifikasi di browser: dialog toko dan admin, konfirmasi hapus, select, lonceng notifikasi, menu akun, serta tampilan tombol/input setelah upgrade.

### 19F — Landing (`frontend/src`)
- [x] Hero landing memakai foto produk dari katalog, plus tombol yang sudah ada.
- [x] Tambah pintasan ukuran EU yang mengarah ke `/catalog?size=...`.
- [x] Kartu produk menampilkan sisa stok atau status stok menipis dari `total_stock`.
- [x] Bagian produk terbaru dan produk yang masih ada stok tidak mengulang daftar yang sama.
- [x] Tambah ringkasan cara belanja: pilih ukuran, masuk keranjang, bayar.
- [x] Landing hanya menampilkan kategori toko. Kategori sisa tes tidak muncul di etalase.
- [x] Landing tetap memakai data katalog yang sudah ada dan tidak mengklaim mesin rekomendasi.
- [x] Unit test helper landing, ukuran, atau stok yang berubah.
- [x] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [x] Verifikasi di browser: hero bergambar, chip ukuran, stok di kartu, dua daftar produk yang berbeda, dan kategori toko.

**Catatan Fase 19:** produk tetap dinonaktifkan, bukan dihapus permanen. Ulasan admin tetap Hide/Show. Landing tidak mengklaim mesin rekomendasi. Table admin dan pencarian daftar produk admin dikerjakan di Fase 20. Jangan mulai 19B sebelum 19A hijau. Jangan mulai 19C sebelum 19B selesai, dan jangan mulai 19D sebelum 19C selesai. Jangan mulai 19E sebelum 19D selesai. Jangan mulai 19F sebelum 19E selesai.

---

## Fase 20: Kebersihan Katalog dan Stok Etalase

**Tujuan:** Etalase hanya menampilkan produk toko, kartu stok jujur untuk sepatu, dan admin bisa mencari produk. Kerjakan backend dulu, lalu frontend.

### 20A — Backend (`backend/internal/modules/catalog`, `wishlist`, `review`, dan `order`)
- [x] Migrasi `categories.is_storefront` (default `true`). Kategori tes lama diisi `false` memakai pola yang sama dengan `store-categories.ts`.
- [x] Tes integrasi tidak meninggalkan data: pakai database tes terpisah, atau daftarkan `t.Cleanup` sebelum fixture dibuat dan gagalkan tes jika pembersihan gagal.
- [x] `GET /api/v1/categories` dan `GET /api/v1/products` hanya menampilkan kategori etalase dan produk aktifnya. Total dan pagination dihitung setelah penyaringan.
- [x] Produk di luar etalase ditolak di detail produk, ulasan, wishlist, quote, dan checkout. Riwayat order dan pengembalian stok tetap berjalan.
- [x] Implementasikan `GET /api/v1/admin/categories` yang memuat semua kategori. `POST` dan `PUT` kategori admin menerima `is_storefront` opsional.
- [x] Invalidasi cache katalog saat `is_storefront` berubah dan naikkan versi cache key.
- [x] Daftar produk mengembalikan `available_size_count` dan `low_stock_size_count` di samping `total_stock`, dalam query yang sama.
- [x] `GET /api/v1/admin/products` mendukung `q`, `category`, dan `is_active`.
- [x] Perbarui Swagger.
- [x] Unit test penanda etalase, akses langsung ke produk tersembunyi, kategori admin, jumlah ukuran tersedia, dan filter admin. Tes integrasi untuk query penyaringan.

### 20B — Frontend (`frontend/src`)
- [x] `/catalog` dan halaman kategori hanya menampilkan produk etalase. Jumlah produk dan pagination mengikuti data backend. Kategori tersembunyi menampilkan `404`.
- [x] Hapus penyaringan kategori tes berdasarkan nama di landing, katalog, dan footer.
- [x] Kartu produk dan hero landing menampilkan jumlah ukuran yang masih ada, dengan status habis dan stok menipis sesuai PRD §4.14.
- [x] Panel admin memakai `GET /api/v1/admin/categories`. Daftar kategori menandai kategori tersembunyi, dan form kategori punya sakelar etalase.
- [x] Daftar produk admin menjadi tabel dengan pencarian, filter kategori, dan filter aktif/nonaktif.
- [x] Unit test helper stok, filter tabel admin, dan form kategori.
- [x] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [x] Verifikasi di browser: katalog tanpa produk tes, label ukuran di kartu, tabel admin, dan sembunyikan lalu tampilkan lagi satu kategori.

**Catatan Fase 20:** landing tetap tidak mengklaim mesin rekomendasi. Produk tetap dinonaktifkan, bukan dihapus permanen. Di antara 20A dan 20B, kategori tersembunyi belum terlihat di panel admin, tetapi panel tetap bisa dipakai. Jangan mulai 20B sebelum 20A hijau. Jangan mulai Fase 21 sebelum 20B selesai.

---

## Fase 21: Pencarian, Merek, dan Panduan Ukuran

**Tujuan:** Pembeli lebih mudah menemukan model dan ukuran yang tepat. Kerjakan backend dulu, lalu frontend.

### 21A — Backend (`backend/internal/modules/catalog`)
- [x] Pencarian mencakup nama, merek, deskripsi, dan SKU.
- [x] Filter merek tersedia di katalog publik.
- [x] Perbarui Swagger.
- [x] Unit test pencarian dan filter merek.

### 21B — Frontend (`frontend/src`)
- [x] Filter merek tampil di katalog.
- [x] Detail produk menampilkan panduan ukuran EU.
- [x] Halaman produk dan katalog memakai Open Graph dan canonical URL.
- [x] Unit test helper filter atau metadata yang berubah.
- [x] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: cari SKU atau deskripsi, filter merek, dan panduan ukuran.

**Catatan Fase 21:** pencarian tetap memakai data katalog yang sudah ada. Jangan mulai 21B sebelum 21A hijau. Jangan mulai Fase 22 sebelum 21B selesai.

---

## Fase 22: Email Transaksi Pesanan

**Tujuan:** Konfirmasi bayar dan nomor resi sampai ke email akun, memakai SMTP yang sudah ada. Kerjakan backend dulu, lalu frontend.

### 22A — Backend (`backend/internal/platform/mail` dan `order`)
- [x] Kirim email saat order menjadi `PAID`, `CANCELLED`, `EXPIRED`, `FAILED`, `SHIPPED`, dan `DELIVERED`.
- [x] Email `SHIPPED` memuat nomor resi.
- [x] Kegagalan kirim dicatat di log tanpa secret, token, atau isi tautan.
- [x] Pengiriman email tidak mengubah status order atau stok.
- [x] Unit test pemicu status, isi email, dan kegagalan SMTP.

### 22B — Frontend (`frontend/src`)
- [x] Detail order member menjelaskan bahwa konfirmasi juga dikirim ke email akun.
- [x] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [x] Verifikasi di browser: detail order setelah bayar dan setelah dikirim.

**Catatan Fase 22:** notifikasi in-app Fase 12 tetap ada. Email memakai Gmail SMTP yang sudah dipakai pemulihan password, tanpa layanan berbayar. Jangan mulai 22B sebelum 22A hijau. Jangan mulai Fase 23 sebelum 22B selesai.

---

## Fase 23: Retur, Tukar Ukuran, dan Refund

**Tujuan:** Order yang sudah `DELIVERED` punya jalur retur dan tukar ukuran. Stok dan refund diproses setelah admin menyetujui dan barang diterima toko. Aturan lengkap ada di PRD §4.17. Kerjakan backend dulu, lalu frontend.

### 23A — Backend (`backend/internal/modules/order`, `payment`, `catalog`, dan `platform/midtrans`)
- [x] Migrasi `orders.delivered_at`, `return_requests`, `return_request_items`, dan `refunds`. Isi `delivered_at` saat order menjadi `DELIVERED`.
- [x] Member dapat mengajukan retur atau tukar ukuran maksimal 7 hari setelah `DELIVERED`, dengan alasan dan item yang dipilih. Jumlah yang diajukan tidak melebihi sisa yang bisa diretur.
- [x] Admin dapat melihat antrean, menyetujui, atau menolak pengajuan.
- [x] Admin menandai barang diterima beserta kelayakan jualnya. Stok hanya kembali untuk barang layak jual, dalam satu transaksi dan hanya sekali.
- [x] Tukar ukuran hanya ke ukuran lain dari produk yang sama dengan harga yang sama. Stok pengganti dikunci saat barang diterima.
- [x] Hitung nominal refund di backend setelah bagian diskon kupon, tanpa ongkir dan tanpa mengembalikan pemakaian kupon.
- [x] Jalankan refund Midtrans setelah commit dengan `refund_key` yang stabil. Tangani hasil tidak pasti lewat pengecekan status dan job berkala.
- [x] Sediakan refund manual untuk metode yang tidak didukung atau refund yang pasti gagal, dengan nomor referensi transfer.
- [x] Proses webhook `refund` dan `partial_refund` secara idempoten tanpa mengubah status order atau stok.
- [x] Tambah `refund_amount` dan `net_revenue` ke laporan. Omzet kotor tetap.
- [x] Tombol batal yang sekarang tetap hanya untuk order `PENDING`.
- [x] Perbarui Swagger.
- [x] Unit test batas 7 hari, jumlah berlebih, persetujuan, penolakan, penerimaan ganda, tukar ukuran, pembagian diskon, refund Midtrans dan manual, hasil tidak pasti, webhook refund, dan laporan.

### 23B — Frontend (`frontend/src`)
- [x] Detail order `DELIVERED` punya form pengajuan retur atau tukar ukuran selama batas 7 hari, lalu menampilkan status pengajuan dan refund.
- [x] Admin melihat antrean retur, bisa menyetujui atau menolak, dan menandai barang diterima beserta kelayakan jualnya.
- [ ] Admin dapat mencoba lagi refund yang gagal, mengalihkannya ke manual, dan mencatat referensi transfer.
- [x] Laporan menampilkan total refund dan omzet bersih.
- [x] Aksi yang tidak bisa dibatalkan memakai alert dialog.
- [x] Unit test schema pengajuan dan helper status retur serta refund.
- [x] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [x] Verifikasi di browser: ajukan retur, tolak, setujui, terima barang, tukar ukuran, dan selesaikan refund manual.

**Catatan Fase 23:** order `PAID` tetap tidak dibatalkan lewat tombol batal `PENDING`, dan status order yang diretur tetap `DELIVERED`. Cek ulang dokumentasi refund Midtrans sebelum 23A. Jangan mulai 23B sebelum 23A hijau. Jangan mulai Fase 24 sebelum 23B selesai.

---

## Fase 24: Checkout Tamu

**Tujuan:** Tamu bisa bayar tanpa membuat akun dan memantau ordernya lewat tautan email. Aturan lengkap ada di PRD §4.18. Kerjakan backend dulu, lalu frontend.

### 24A — Backend (`backend/internal/modules/order`, `payment`, dan `platform/mail`)
- [ ] Migrasi `orders.user_id` nullable, `orders.guest_email`, dan `guest_order_tokens`.
- [ ] Tamu dapat meminta quote dan checkout dengan nama, email, telepon, dan alamat, tanpa akun. Harga, ongkir, dan stok memakai jalur yang sama dengan member.
- [ ] Token login yang tidak sah ditolak `401`. Member yang login tetap memakai alur alamat yang sekarang.
- [ ] Tolak kode kupon pada quote dan checkout tamu.
- [ ] Batasi 5 pasang per order tamu dan 2 order `PENDING` per email, termasuk saat checkout bersamaan. Pasang rate limit per IP.
- [ ] Kirim tautan status ke email tamu. Token berlaku 30 hari, bisa dipakai berulang, dan disimpan sebagai hash.
- [ ] Sediakan permintaan tautan baru dengan respons generik yang mencabut token lama.
- [ ] Halaman status tamu merekonsiliasi order `PENDING`, serta mengizinkan lanjut bayar dan pembatalan selama `PENDING`.
- [ ] Pastikan webhook, rekonsiliasi, email, notifikasi, dan daftar admin menangani `user_id` kosong.
- [ ] Perbarui Swagger.
- [ ] Unit test checkout tamu, penolakan kupon, batas order, token kedaluwarsa atau dicabut, tautan baru, dan akses order orang lain.

### 24B — Frontend (`frontend/src`)
- [ ] Checkout tamu bisa dibuka tanpa login.
- [ ] Form tamu meminta data pengiriman yang sama ketatnya dengan alamat member.
- [ ] Kolom kupon untuk tamu diganti ajakan login.
- [ ] Status order tamu dibuka lewat tautan email, dengan lanjut bayar dan batalkan selama `PENDING`, serta `no-referrer` dan `noindex`.
- [ ] Sediakan form untuk meminta tautan status baru.
- [ ] Panel admin menandai order tamu dan menampilkan emailnya.
- [ ] Unit test schema checkout tamu dan permintaan tautan.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: checkout tanpa login, buka status dari tautan lebih dari sekali, dan minta tautan baru.

**Catatan Fase 24:** harga, ongkir, dan stok tetap dihitung di backend. Kupon, ulasan, dan retur tetap khusus member. Fase ini memakai email dari Fase 22. Jangan mulai 24B sebelum 24A hijau. Jangan mulai Fase 25 sebelum 24B selesai.

---

## Fase 25: Bahasa Indonesia di Etalase

**Tujuan:** Teks toko sesuai pembeli lokal. Harga tetap Rupiah. Kerjakan backend dulu, lalu frontend.

### 25A — Backend (`backend/internal/platform/mail`)
- [ ] Template email transaksi memakai bahasa Indonesia.
- [ ] Unit test isi email bahasa Indonesia.

### 25B — Frontend (`frontend/src`)
- [ ] Landing, katalog, keranjang, checkout, akun, dan notifikasi memakai bahasa Indonesia.
- [ ] Panel admin tetap bahasa Inggris, kecuali diminta sebaliknya.
- [ ] Format harga tetap Rupiah.
- [ ] Unit test helper teks atau format yang berubah, jika ada.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: landing, katalog, checkout, dan akun.

**Catatan Fase 25:** jangan mulai 25B sebelum 25A hijau. Jangan mulai Fase 26 sebelum 25B selesai.

---

## Fase 26: Hardening Produksi

**Tujuan:** Aplikasi siap naik server tanpa membuka Swagger, merusak foto produk, atau kehilangan data tanpa cadangan. Kerjakan backend dulu, lalu frontend.

### 26A — Backend dan deploy (`backend`, `deploy`)
- [ ] Swagger hanya aktif jika `APP_ENV` bukan `production`.
- [ ] `.env.example` menandai password admin sebagai khusus lokal, dan mewajibkan rotasi di production.
- [ ] Dokumentasikan HTTPS, backup Postgres, dan backup volume Silo di `docs/deploy.md`.
- [ ] Token sesi pindah ke cookie `HttpOnly`, plus proteksi CSRF.
- [ ] Unit test cookie sesi, CSRF, dan penutupan Swagger di production.

### 26B — Frontend (`frontend/`)
- [ ] Host gambar produksi diizinkan, atau semua foto lewat `/silo-assets`.
- [ ] Frontend mengirim cookie sesi dan token CSRF.
- [ ] Tambah satu alur Playwright: login, keranjang, sampai halaman checkout.
- [ ] Jalankan `tsc --noEmit`, lint, `npm run test`, dan `next build`.
- [ ] Verifikasi di browser: login, refresh sesi, dan foto produk.

**Catatan Fase 26:** Jangan mulai 26B sebelum 26A hijau. Jangan mulai Fase 27 sebelum 26B selesai.

---

## Fase 27: Batas Waktu Pembayaran

**Tujuan:** Setiap order baru punya batas bayar yang sama di backend, Midtrans, dan layar pembeli. Aturan lengkap ada di PRD §4.21. Kerjakan backend dulu, lalu frontend.

### 27A — Backend (`backend/internal/modules/order`, `payment`, dan `platform/midtrans`)
- [ ] Migrasi `orders.payment_expires_at`. Isi saat checkout dengan default 2 jam lewat `PAYMENT_WINDOW_MINUTES`.
- [ ] Kirim batas yang sama ke Midtrans Snap lewat `expiry` (dengan `start_time`) dan `page_expiry`.
- [ ] Job rekonsiliasi Fase 13 memakai `payment_expires_at`, atau batas Midtrans jika lebih awal. Jalur penutupan transaksi dan pengembalian stok tetap yang sudah ada.
- [ ] Order lama tanpa `payment_expires_at` tetap mengikuti aturan Fase 13.
- [ ] Kembalikan `payment_expires_at` di detail order dan durasi bayar di quote.
- [ ] Perbarui Swagger, `.env.example`, dan konfigurasi Compose.
- [ ] Unit test perhitungan batas, validasi env, payload Snap, kedaluwarsa, pembayaran di detik terakhir, dan order lama.

### 27B — Frontend (`frontend/src`)
- [ ] Checkout memberi tahu lama waktu bayar.
- [ ] Detail order `PENDING` member dan tamu menampilkan hitung mundur. Detail admin menampilkan batas bayarnya.
- [ ] Saat waktu habis, sembunyikan tombol lanjut bayar dan muat ulang status dari backend.
- [ ] Unit test helper sisa waktu bayar.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: checkout, hitung mundur, dan order yang kedaluwarsa.

**Catatan Fase 27:** pengurangan stok saat order dibuat dan pengembaliannya lewat Fase 11 dan Fase 13 tetap dipakai. Jangan mulai 27B sebelum 27A hijau. Jangan mulai Fase 28 sebelum 27B selesai.

---

## Fase 28: Ganti Email Profil

**Tujuan:** Member bisa mengganti email akun dengan verifikasi. Kerjakan backend dulu, lalu frontend.

### 28A — Backend (`backend/internal/modules/member` dan `platform/mail`)
- [ ] Member meminta ganti email setelah memasukkan password saat ini.
- [ ] Backend menyimpan permintaan tertunda dan mengirim tautan ke email baru.
- [ ] Email akun baru berubah setelah tautan yang masih berlaku dibuka.
- [ ] Email yang sudah dipakai akun lain ditolak.
- [ ] Email lama tetap dipakai untuk login sampai verifikasi selesai.
- [ ] Perbarui Swagger.
- [ ] Unit test permintaan, verifikasi, tautan kedaluwarsa, dan email yang sudah dipakai.

### 28B — Frontend (`frontend/src`)
- [ ] Halaman profil punya form ganti email.
- [ ] Setelah permintaan terkirim, halaman menjelaskan bahwa email lama masih aktif sampai verifikasi selesai.
- [ ] Halaman verifikasi menampilkan berhasil atau tautan tidak berlaku.
- [ ] Unit test schema ganti email yang berubah.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: minta ganti email, lalu buka tautan verifikasi.

**Catatan Fase 28:** Jangan mulai 28B sebelum 28A hijau. Jangan mulai Fase 29 sebelum 28B selesai.

---

## Fase 29: Jejak Admin dan Ekspor Laporan

**Tujuan:** Aksi penting admin tercatat, dan laporan bisa diunduh. Kerjakan backend dulu, lalu frontend.

### 29A — Backend (`backend/internal/modules/order` dan modul admin terkait)
- [ ] Simpan jejak admin: siapa, aksi, objek, dan waktu.
- [ ] Jejak tidak menyimpan password, token, atau secret.
- [ ] Daftar jejak admin mendukung filter aksi dan pagination.
- [ ] Laporan bisa diunduh CSV: omzet, refund, omzet bersih, order dibayar, produk terlaris, dan ukuran terlaris.
- [ ] CSV memakai angka yang sama dengan laporan JSON.
- [ ] Perubahan stok, status order, kupon, ongkir, dan keputusan retur masuk jejak admin.
- [ ] Perbarui Swagger.
- [ ] Unit test pencatatan jejak, filter jejak, dan isi CSV.

### 29B — Frontend (`frontend/src/features/admin`)
- [ ] Admin punya halaman jejak dengan filter aksi.
- [ ] Halaman laporan punya tombol unduh CSV.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: jejak setelah ubah stok, dan unduh CSV laporan.

**Catatan Fase 29:** Jangan mulai 29B sebelum 29A hijau. Jangan mulai Fase 30 sebelum 29B selesai.

---

## Fase 30: Daftar Tunggu Restock

**Tujuan:** Pembeli bisa minta dikabari saat ukuran yang habis tersedia lagi. Kerjakan backend dulu, lalu frontend.

### 30A — Backend (`backend/internal/modules/catalog`, `notification`, dan `platform/mail`)
- [ ] Member dapat menambah dan menghapus ukuran dari daftar tunggu.
- [ ] Hanya ukuran dengan stok 0 yang boleh didaftarkan.
- [ ] Saat admin menambah stok ukuran itu dari 0, backend mengirim notifikasi dan email ke daftar tunggu, lalu menandai permintaan selesai.
- [ ] Pengiriman bersifat idempoten jika stok diubah lagi.
- [ ] Tamu tidak masuk daftar tunggu.
- [ ] Perbarui Swagger.
- [ ] Unit test daftar tunggu, pemicu restock, dan pengiriman ganda.

### 30B — Frontend (`frontend/src`)
- [ ] Detail produk menampilkan tombol daftar tunggu pada ukuran yang habis, untuk member yang login.
- [ ] Akun member menampilkan daftar tunggu yang masih aktif.
- [ ] Unit test helper daftar tunggu yang berubah.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: daftar ukuran habis, lalu notifikasi setelah stok diisi.

**Catatan Fase 30:** pemberitahuan memakai notifikasi in-app dan email yang sudah ada. Jangan mulai 30B sebelum 30A hijau. Jangan mulai Fase 31 sebelum 30B selesai.

---

## Fase 31: Foto Ulasan

**Tujuan:** Ulasan setelah `DELIVERED` bisa disertai foto. Kerjakan backend dulu, lalu frontend.

### 31A — Backend (`backend/internal/modules/review`)
- [ ] Ulasan dapat memiliki foto, dengan batas jumlah dan ukuran file.
- [ ] Unggahan memeriksa tipe file yang diizinkan.
- [ ] Hanya pemilik ulasan yang boleh menambah atau menghapus fotonya, selama ulasan belum disembunyikan.
- [ ] Daftar ulasan publik hanya mengembalikan foto dari ulasan yang tampil.
- [ ] Foto disimpan di Silo.
- [ ] Perbarui Swagger.
- [ ] Unit test unggah sah, tolak file tidak sah, dan ulasan tersembunyi.

### 31B — Frontend (`frontend/src`)
- [ ] Form ulasan bisa memilih foto.
- [ ] Halaman produk menampilkan foto ulasan.
- [ ] Admin melihat foto saat meninjau ulasan.
- [ ] Unit test helper unggah ulasan yang berubah.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: kirim ulasan berfoto, tampil di produk, dan sembunyikan dari admin.

**Catatan Fase 31:** admin tetap menyembunyikan atau menampilkan ulasan, termasuk fotonya. Jangan mulai 31B sebelum 31A hijau. Jangan mulai Fase 32 sebelum 31B selesai.

---

## Fase 32: Beberapa Peran Admin

**Tujuan:** Operasional harian tidak harus memakai akun admin penuh. Kerjakan backend dulu, lalu frontend.

### 32A — Backend (`backend/internal/modules/member` dan middleware)
- [ ] Tambah peran `staff` di samping `admin`.
- [ ] Endpoint admin dicek per izin, bukan hanya sudah login admin.
- [ ] Peran operasional boleh memproses order, stok, dan retur.
- [ ] Peran operasional tidak boleh mengubah kupon, ongkir, laporan, atau akun admin.
- [ ] Admin penuh dapat membuat atau menonaktifkan akun staff.
- [ ] Staff tidak bisa menaikkan perannya sendiri.
- [ ] Perbarui Swagger.
- [ ] Unit test izin staff, tolak aksi terlarang, dan kelola akun staff.

### 32B — Frontend (`frontend/src/features/admin`)
- [ ] Menu admin mengikuti izin akun yang login.
- [ ] Halaman yang tidak diizinkan menampilkan penolakan, tanpa data rahasia.
- [ ] Admin penuh punya halaman kelola staff.
- [ ] Unit test helper izin menu yang berubah.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: login staff, proses order, dan pastikan menu kupon tidak tersedia.

**Catatan Fase 32:** Jangan mulai 32B sebelum 32A hijau. Jangan mulai Fase 33 sebelum 32B selesai.

---

## Fase 33: Ambil di Toko

**Tujuan:** Pembeli bisa memilih kirim atau ambil di toko. Kerjakan backend dulu, lalu frontend.

### 33A — Backend (`backend/internal/modules/order`)
- [ ] Checkout menerima metode `delivery` atau `pickup`.
- [ ] `pickup` memakai ongkir 0 dan tidak wajib alamat kirim kota.
- [ ] Status pemenuhan pickup: `PAID` → `PROCESSING` → `READY_FOR_PICKUP` → `DELIVERED`.
- [ ] Pesanan kirim tetap memakai alur `SHIPPED` plus nomor resi.
- [ ] Nomor resi hanya wajib untuk pesanan yang dikirim.
- [ ] Perbarui Swagger.
- [ ] Unit test ongkir pickup, tolak resi pada pickup, dan transisi status.

### 33B — Frontend (`frontend/src`)
- [ ] Checkout menampilkan pilihan kirim atau ambil di toko.
- [ ] Detail order menampilkan metode pengambilan dan statusnya.
- [ ] Admin bisa menandai pesanan siap diambil.
- [ ] Unit test helper metode pengambilan yang berubah.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: checkout pickup, lalu admin menandai siap diambil.

**Catatan Fase 33:** ongkir tetap tarif kota untuk pesanan yang dikirim. Jangan mulai 33B sebelum 33A hijau. Jangan mulai Fase 34 (atau Fase 35 jika Fase 34 dilewati) sebelum 33B selesai.

---

## Fase 34: Multi-Gudang (Opsional)

**Tujuan:** Stok ukuran bisa dipecah per lokasi, jika toko punya lebih dari satu tempat stok. Kerjakan backend dulu, lalu frontend.

### 34A — Backend (`backend/internal/modules/catalog` dan `order`)
- [ ] Tambah gudang dan stok varian per gudang.
- [ ] Stok etalase adalah jumlah stok gudang yang aktif.
- [ ] Checkout mengunci dan mengurangi stok pada gudang yang dipilih aturan, tanpa membuat stok gabungan minus.
- [ ] Admin dapat memindah stok antar gudang dalam satu transaksi.
- [ ] Perbarui Swagger.
- [ ] Unit test stok gabungan, checkout, pindah stok, dan cegah stok minus.

### 34B — Frontend (`frontend/src`)
- [ ] Admin melihat stok per gudang di detail produk.
- [ ] Admin bisa memindah stok antar gudang.
- [ ] Kartu dan detail produk tetap menampilkan ketersediaan ukuran untuk pembeli.
- [ ] Unit test helper stok gudang yang berubah.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi di browser: ubah stok satu gudang, lalu cek ketersediaan ukuran di toko.

**Catatan Fase 34:** kerjakan hanya jika toko memang punya lebih dari satu tempat stok. Etalase tetap menampilkan ketersediaan ukuran secara gabungan. Fase ini boleh dilewati. Jika dikerjakan, jangan mulai 34B sebelum 34A hijau dan jangan mulai Fase 35 sebelum 34B selesai.

---

## Fase 35: Pemantauan Produksi

**Tujuan:** Server yang sudah di-hardening bisa dipantau saat ada gangguan. Kerjakan backend dulu, lalu frontend.

### 35A — Backend dan deploy (`backend`, `deploy`)
- [ ] Tambah `/readyz` yang memakai ulang pemeriksaan Postgres, Redis, dan Silo dari `/api/v1/health`. `/healthz` dan `/api/v1/health` tetap ada.
- [ ] `/readyz` mengembalikan `503` tanpa rincian dependensi saat belum siap, termasuk saat Redis mati. Teruskan `/readyz` di Nginx.
- [ ] Catat metrik jumlah request, status error, dan hasil job rekonsiliasi, hanya untuk jaringan internal.
- [ ] Log error tidak memuat token, password, atau kunci Midtrans.
- [ ] Dokumentasikan cek uptime dan lokasi log di `docs/deploy.md`.
- [ ] Unit test `/readyz` saat siap dan saat tiap dependensi gagal, metrik, dan redaksi secret di log jika ada helper-nya.

### 35B — Frontend dan operasional (`frontend/`)
- [ ] Halaman error toko tetap ramah jika API tidak siap.
- [ ] Jalankan `tsc --noEmit`, lint, dan `npm run test`.
- [ ] Verifikasi: matikan salah satu dependensi lokal, lalu pastikan pemeriksaan siap gagal dan toko menampilkan error yang jelas.

**Catatan Fase 35:** fase ini bisa dimulai setelah 33B jika Fase 34 dilewati. Panel admin tidak mendapat dashboard metrik baru, kecuali diminta. API kurir berbayar, mesin rekomendasi, aplikasi mobile, dan hapus produk permanen tetap di luar fase ini. Jangan mulai 35B sebelum 35A hijau.