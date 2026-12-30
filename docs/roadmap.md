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

> **Cara cicil Fase 9–19:** setiap fase dikerjakan **backend dulu**, baru **frontend**. Jangan mulai frontend suatu fase sebelum endpoint + unit test backend fase itu hijau. Jangan mulai fase berikutnya sebelum subfase backend dan frontend fase berjalan selesai. Fase 19 memecah frontend menjadi 19B, 19C, 19D, 19E, dan 19F karena cakupannya lebar.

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

**Catatan Fase 19:** produk tetap dinonaktifkan, bukan dihapus permanen. Ulasan admin tetap Hide/Show. Landing tidak mengklaim mesin rekomendasi. Table admin dan pencarian daftar produk admin boleh ditunda jika waktunya tidak cukup. Jangan mulai 19B sebelum 19A hijau. Jangan mulai 19C sebelum 19B selesai, dan jangan mulai 19D sebelum 19C selesai. Jangan mulai 19E sebelum 19D selesai. Jangan mulai 19F sebelum 19E selesai.