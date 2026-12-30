# Product Requirements Document (PRD)
## Platform E-Commerce Sepatu (Monorepo: Next.js + Golang Gin Clean Modular + Midtrans Sandbox)

---

## 1. Informasi Dokumen & Ringkasan Eksekutif

- **Nama Proyek:** SneakVault (Footwear E-Commerce Platform)
- **Versi Dokumen:** 1.11 (Unified Single-File PRD — Clean Modular Architecture, Monorepo, UI Motion & Anti-Slop Stack, Local Docker & CI/CD Ready; object storage runtime = Silo; continuous unit-test gate; Fase 9–19 akun member, operasional admin, siklus pesanan, notifikasi in-app, rekonsiliasi pembayaran, pemulihan password, ulasan, ongkir, kupon, laporan admin, perapian etalase, animasi overlay, dan landing)
- **Target Lingkungan Awal:** Lokal menggunakan Docker Compose (PostgreSQL, Redis, object storage S3-compatible via **Silo**, Nginx opsional), siap naik ke server produksi melalui pipeline CI/CD GitHub Actions.
- **Tujuan Utama:** Membangun aplikasi toko *online* sepatu dengan performa cepat, pengelolaan stok akurat hingga level varian ukuran sepatu, autentikasi member yang aman, serta integrasi pembayaran *end-to-end* menggunakan **Midtrans Snap (Sandbox)**.
- **Prinsip Arsitektur & Stack:**
  - **100% Free & Open-Source (Self-Hosted):** Tanpa ketergantungan layanan berbayar.
  - **Clean Architecture & Feature-Based Modularity:** Pemisahan tegas antara *domain entity* murni, *use case / service*, *delivery (HTTP/Gin)*, dan *infrastructure (PostgreSQL, Redis, object storage S3/MinIO-API, Midtrans)* yang dikelompokkan berdasarkan *bounded context* fitur.
  - **Anti-AI-Slop Visual Craft:** Menjaga desain antarmuka tetap terarah, konsisten, dan berkarakter melalui acuan **AntiSlopUI** (`https://github.com/Vanszs/AntiSlopUI`) alih-alih pola UI generik/klise.

---

## 2. Persona & Hak Akses Pengguna

| Peran | Deskripsi | Hak Akses Utama |
| :--- | :--- | :--- |
| **Guest (Pengunjung)** | Pengguna yang belum *login*. | Membuka landing page, melihat katalog, memfilter kategori/ukuran/harga, melihat detail sepatu & sisa stok ukuran, melihat ulasan produk, menambah item ke keranjang lokal, melakukan registrasi/login, dan meminta pemulihan password. |
| **Member (Pembeli)** | Pengguna terdaftar yang telah *login*. | Semua hak akses Guest, mengelola profil & alamat pengiriman (termasuk edit, hapus, dan pilih alamat utama), memperbarui sesi lewat *refresh token*, melakukan *checkout* dengan Midtrans Snap, memakai kupon, membatalkan pesanan `PENDING`, memantau status pembayaran/pengiriman, melihat riwayat pesanan, menerima notifikasi in-app, dan memberi ulasan setelah pesanan `DELIVERED`. |
| **Admin (Tahap 1.5 / Opsional)** | Pengelola toko. | Mengelola kategori, menambah/mengubah/mengaktifkan ulang produk sepatu, mengatur stok per varian ukuran, mengunggah & menandai foto utama ke object storage S3-compatible (Silo), memantau seluruh transaksi beserta detailnya, memperbarui status pemenuhan pesanan (`PROCESSING` / `SHIPPED` / `DELIVERED`), melihat ringkasan stok menipis, mengatur tarif ongkir dan kupon, menyembunyikan ulasan, serta melihat laporan penjualan. |

---

## 3. Tech Stack & Tools (100% Gratis & Open-Source)

### 3.1 Frontend (`frontend/` — Next.js + TypeScript)
- **Framework:** Next.js (App Router) + TypeScript — mendukung *Server Components* untuk SEO halaman katalog & detail sepatu serta keamanan tipe data (*type safety*).
- **Styling & UI Kit:** **Tailwind CSS + Origin UI + shadcn/ui** — fondasi komponen *accessible* dari shadcn/ui dipadukan dengan variasi komponen siap pakai dari Origin UI (input modern, *badge* stok, *radio/size selector*, *stepper checkout*, *drawer* keranjang) yang langsung disalin ke repo tanpa lisensi berbayar.
- **Anti-AI-Slop Design Reference:** **AntiSlopUI** (`https://github.com/Vanszs/AntiSlopUI`) — sebagai pedoman/referensi desain & aturan anti-slop saat merancang tata letak, tipografi, hierarki visual, dan komponen UI agar tidak terjebak tampilan generik/berlebihan.
- **Animasi & Micro-Interactions:** **Motion Primitives** (`motion` / Framer Motion) — memberikan transisi halus pada *cart drawer*, *hover/preview* galeri sepatu, indikator pemilihan ukuran, dan *feedback* interaksi UI yang tetap ringan.
- **Iconography:** **Phosphor Icons** (`@phosphor-icons/react`) — koleksi ikon konsisten dengan berbagai *weight* (`regular`, `bold`, `duotone`, `fill`) untuk navigasi toko, keranjang, filter ukuran, status pengiriman, dan metode pembayaran.
- **Server State & HTTP Client:** TanStack Query + Axios — *caching* data katalog, *deduplication* request, *auto-refetch* status pembayaran, dan *interceptor* token JWT.
- **Client State:** Zustand (dengan *middleware* `persist`) — penyimpanan keranjang belanja di `localStorage` dengan *re-render* minimal.
- **Form & Validasi:** React Hook Form + Zod — validasi *client-side* untuk registrasi, *login*, alamat, dan *checkout*.
- **Payment UI:** Midtrans `snap.js` (lingkungan Sandbox) — menampilkan *popup* metode pembayaran (Virtual Account, QRIS, E-Wallet simulasi).

### 3.2 Backend (`backend/` — Golang + Gin)
- **Web Framework:** Gin (`github.com/gin-gonic/gin`) — *routing* cepat dengan konsumsi memori rendah.
- **Database & Migrasi:** PostgreSQL 16 + GORM (atau `sqlc` + `pgx`) + `golang-migrate` — mendukung transaksi ACID dan *row-level locking* untuk mencegah *overselling* stok ukuran.
- **Cache & Rate Limiter:** Redis 7 (`github.com/redis/go-redis/v9`) — *caching* katalog/kategori sepatu, *rate limiting* endpoint sensitif, dan *blacklist* token saat *logout*.
- **Object Storage Lokal:** **Silo** (Compose service `silo`, image `pgsty/silo`, API kompatibel S3/MinIO) + SDK Go `github.com/minio/minio-go/v7` — penyimpanan foto sepatu self-hosted gratis. *Catatan:* image resmi `minio/minio` / `quay.io/minio/minio` sudah tidak dipublish gratis (Oktober 2025). Nama service Compose = `silo` (runtime); variabel env tetap `MINIO_*` karena kontrak koneksi mengikuti API/SDK MinIO-compatible.
- **Payment Gateway SDK:** Midtrans Go SDK (`github.com/midtrans/midtrans-go`) — pembuatan transaksi Snap dan verifikasi *webhook* notifikasi.
- **Email transaksional:** Gmail SMTP (`smtp.gmail.com`, port `587`, STARTTLS) dengan App Password. Dipakai untuk tautan pemulihan password. Kredensial hanya di `.env`, tidak di kode atau log.
- **Keamanan & Validasi:** `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, `go-playground/validator/v10`, `gin-contrib/cors`.
- **Dokumentasi & Logging:** Swaggo (`swaggo/gin-swagger`) untuk dokumentasi REST API interaktif dan `rs/zerolog` untuk *structured JSON logging*.

### 3.3 DevOps, Local Environment & CI/CD
- **Containerization:** Docker + Docker Compose — orkestrasi lokal untuk `frontend`, `backend`, `postgres`, `redis`, `silo`, dan `nginx`.
- **Hot Reload Lokal:** `air` (untuk Go) dan Next.js Fast Refresh.
- **Webhook Tunneling Lokal:** Cloudflare Tunnel (`cloudflared` gratis) — mengekspos endpoint *webhook* Gin lokal agar dapat menerima callback dari Midtrans Sandbox.
- **Testing:** `stretchr/testify` (unit & integration test Go), Vitest + Playwright (frontend).
- **CI/CD:** GitHub Actions + GitHub Container Registry (`ghcr.io`) — otomatisasi *linting*, pengujian, dan *build* Docker *image*.

---

## 4. Fitur Lengkap (Functional Requirements)

### 4.1 Modul Katalog (`catalog`) — Kategori & Varian Ukuran Sepatu
- **Manajemen Kategori:** Menampilkan daftar kategori sepatu (contoh: *Running*, *Sneakers*, *Casual*, *Basketball*, *Training*) dengan URL berbasis *slug* (`/categories/[slug]`).
- **Katalog:** Halaman katalog ada di `/catalog`. Filter dan pencarian tetap memakai query URL.
- **Deskripsi produk:** Setiap produk wajib punya deskripsi 20–2000 karakter setelah dipangkas. Daftar produk publik dan admin mengembalikan `description`. Kartu katalog menampilkan cuplikan. Halaman detail menampilkan deskripsi lengkap.
- **Pencarian & Filter Multi-Parameter:**
  - Pencarian berdasarkan nama atau merek sepatu.
  - Filter berdasarkan kategori, ukuran sepatu (misal EU `38`–`45`), rentang harga minimum–maksimum, dan ketersediaan stok.
  - Pengurutan produk (*Terbaru*, *Harga Terendah*, *Harga Tertinggi*).
- **Halaman Detail Produk (`/products/[slug]`):**
  - Galeri gambar sepatu dari object storage S3-compatible (Silo) yang dioptimasi oleh `next/image` dengan transisi galeri dari **Motion Primitives**.
  - Pemilih varian ukuran interaktif berbasis **Origin UI + shadcn/ui** dengan acuan gaya dari **AntiSlopUI**: menampilkan setiap ukuran beserta status stoknya; ukuran dengan `stock == 0` dinonaktifkan (*disabled*).
  - Validasi jumlah pembelian agar tidak melebihi stok ukuran yang tersedia.
- **Optimasi Redis:** Respons daftar kategori dan halaman pertama katalog disimpan melalui abstraksi `CacheStore` (**Redis**, `TTL` 5 menit) dan otomatis dihapus (*cache invalidation*) ketika ada perubahan data produk/stok.

### 4.2 Keranjang Belanja (Shopping Cart — Client State + Stock Validation)
- Menyimpan item berdasarkan kombinasi unik `product_id` + `product_variant_id` (ukuran spesifik).
- Mengubah kuantitas (`+` / `-`), menghapus item, dan menampilkan ringkasan subtotal secara *real-time* di dalam *slide-over cart drawer* dengan animasi **Motion Primitives** dan ikon **Phosphor Icons**.
- Validasi ulang ketersediaan stok varian ukuran ke endpoint katalog ketika pengguna membuka halaman keranjang atau menuju *checkout*.

### 4.3 Modul Member (`member`) — Autentikasi & Akun
- **Registrasi & Login:** Pendaftaran akun baru (nama lengkap, email unik, password di-*hash* dengan `bcrypt`) dan *login* yang menghasilkan *Access Token* (JWT) + *Refresh Token*.
- **Refresh Token:** `POST /api/v1/auth/refresh` menukar *refresh token* yang masih berlaku (dan belum di-*blacklist*) menjadi pasangan *access* + *refresh* baru. Access token yang kedaluwarsa tidak boleh langsung mengakhiri sesi jika refresh masih sah.
- **Logout Aman:** *Token* yang di-*logout* dicatat ke *blacklist* di **Redis** hingga masa berlakunya habis.
- **Profil Member:** Member dapat melihat profil (`GET /api/v1/me`), mengubah nama (`PUT /api/v1/me`), dan mengganti password (`PUT /api/v1/me/password`) setelah memverifikasi password saat ini. Email tidak diubah pada tahap ini.
- **Pemulihan password (Fase 14):** Pengguna yang lupa password dapat meminta tautan reset. Detail aturan ada di §4.8.
- **Manajemen Alamat Pengiriman:** Member dapat menambah, mengedit, menghapus, dan memilih alamat utama untuk pengiriman pesanan. Hanya satu alamat `is_default = true` per member.

### 4.4 Modul Order (`order`) & Modul Payment (`payment` — Midtrans Sandbox)
1. **Inisiasi Checkout (`POST /api/v1/checkout`):**
   - Service `order` memvalidasi identitas member, alamat pengiriman, dan daftar item di keranjang.
   - Menggunakan **Transaction Manager** dan **Pessimistic Locking** (`SELECT ... FOR UPDATE`) pada tabel `product_variants` untuk memastikan stok ukuran mencukupi dan langsung melakukan reservasi/pengurangan stok sementara secara *atomic*.
   - Total harga dihitung sepenuhnya di sisi backend (mengabaikan manipulasi harga dari *client*).
   - Membuat record `orders` dan `order_items` dengan status `PENDING`, lalu memanggil interface `PaymentGateway` (**Midtrans Snap API Sandbox**) untuk mendapatkan `snap_token` dan `redirect_url`.
2. **Eksekusi Pembayaran di Frontend:**
   - Next.js menerima `snap_token` dan memanggil `window.snap.pay(snapToken, callbacks)`.
   - Pengguna menyelesaikan simulasi pembayaran di Midtrans Sandbox.
3. **Webhook & Rekonsiliasi Status (`POST /api/v1/payments/midtrans/notification`):**
   - Handler `payment` menerima payload notifikasi dari server Midtrans.
   - Memvalidasi `signature_key` menggunakan rumus `SHA512(order_id + status_code + gross_amount + MIDTRANS_SERVER_KEY)`.
   - Pembaruan status bersifat **idempoten** (notifikasi ganda dari Midtrans tidak akan memproses ulang pesanan yang sudah final):
     - `settlement` / `capture` (accept) -> ubah status order menjadi `PAID`, simpan waktu bayar & metode pembayaran. Hanya order `PENDING` yang masih menahan reservasi stok yang boleh menjadi `PAID`.
     - `expire` / `cancel` / `deny` / `failure` -> ubah status order menjadi `EXPIRED` / `CANCELLED` / `FAILED`, dan **kembalikan stok ukuran** ke tabel `product_variants` dalam satu transaksi database. `deny` dan `failure` sama-sama menjadi `FAILED`.
     - Settlement terlambat setelah `CANCELLED` / `EXPIRED` / `FAILED` diabaikan. Order yang stoknya sudah dikembalikan tidak boleh menjadi `PAID` tanpa reservasi ulang.
4. **Riwayat & Detail Pesanan (`/account/orders`):** Menampilkan daftar seluruh pesanan member beserta status terkini, rincian sepatu/ukuran yang dibeli, tombol lanjut bayar jika status masih `PENDING`, dan tombol batalkan jika status masih `PENDING`. Daftar order member dan admin menampilkan 1–3 foto pratinjau item. Foto diambil dari foto utama produk saat ini, karena snapshot order tidak menyimpan gambar. Jika produk tidak punya foto, daftar menampilkan placeholder.
5. **Pembatalan Member (`POST /api/v1/orders/:order_number/cancel`):** Hanya pemilik order dan hanya jika status `PENDING`. Sebelum status lokal diubah, backend wajib menutup transaksi Midtrans yang belum dibayar (`expire`). Jika Snap belum membuat charge Core API, backend membuat ulang Snap dengan `order_id` yang sama agar token/URL lama tidak berlaku. Jika Midtrans sudah `settlement`/`capture`, cancel ditolak. Jika penutupan Midtrans gagal, order tetap `PENDING` dan stok tidak dikembalikan. Pembatalan bersifat *idempoten*, mengubah status menjadi `CANCELLED`, dan **mengembalikan stok ukuran** dalam satu transaksi. Order `PAID` tidak dibatalkan lewat alur ini (refund Midtrans di luar cakupan Fase 11).
6. **Pemenuhan setelah bayar:** Setelah `PAID`, admin dapat memajukan status secara berurutan: `PAID` → `PROCESSING` → `SHIPPED` → `DELIVERED`. Saat `SHIPPED`, admin wajib mengisi `tracking_number` (maksimal 64 karakter). Status pembayaran Midtrans (`EXPIRED` / `FAILED` / `CANCELLED` dari webhook) tetap berlaku untuk order yang belum `PAID`. Webhook tidak boleh menimpa status pemenuhan yang sudah berjalan.
7. **Rekonsiliasi pembayaran (Fase 13):** Status order `PENDING` tidak boleh bergantung hanya pada webhook. Detail aturan ada di §4.7.
8. **Ongkir dan kupon (Fase 16–17):** Total yang dikirim ke Midtrans dihitung di backend, termasuk ongkir dan diskon. Detail aturan ada di §4.10 dan §4.11.

### 4.5 Operasional Admin (Fase 10)
- **Dashboard:** Ringkasan jumlah produk, order per status, dan daftar varian ukuran dengan stok menipis (ambang default `stock <= 3`). Mulai Fase 19, dashboard juga menampilkan chart status order, chart atau daftar stok menipis, dan omzet bulan berjalan dari laporan yang sudah ada. Kartu status membuka daftar order dengan filter status itu.
- **Detail transaksi:** Admin dapat membuka `GET /api/v1/admin/orders/:order_number` (item, alamat snapshot, pembayaran, status). Untuk order `PENDING`, backend merekonsiliasi status ke Midtrans. Response admin tidak mengembalikan `snap_token` atau `snap_redirect_url`.
- **Filter order:** `GET /api/v1/admin/orders` mendukung `status`, pencarian `order_number`, dan *pagination*.
- **Reaktivasi produk:** Produk nonaktif dapat diaktifkan kembali (`is_active = true`) agar muncul lagi di katalog publik.
- **Foto utama:** Admin dapat menandai satu gambar produk sebagai `is_primary`.

### 4.6 Notifikasi In-App (Fase 12)
- Notifikasi disimpan di database toko, tanpa layanan email/push berbayar.
- Member menerima notifikasi saat status pesanannya berubah (`PAID`, `CANCELLED`, `EXPIRED`, `FAILED`, `PROCESSING`, `SHIPPED`, `DELIVERED`).
- Member dapat melihat daftar notifikasi, menandai satu atau semua sebagai sudah dibaca, dan melihat jumlah yang belum dibaca.

### 4.7 Rekonsiliasi Pembayaran (Fase 13)
- Webhook Midtrans tetap menjadi jalur utama. Jika webhook tidak sampai, order `PENDING` harus bisa diselaraskan dengan status resmi Midtrans.
- Saat member membuka detail order `PENDING`, daftar order, atau admin membuka detail order `PENDING`, backend memanggil Midtrans Core API untuk `order_number` itu. Status dari client tidak dipakai.
- Hasil status mengikuti aturan webhook yang sudah ada:
  - `settlement` / `capture` (accept) → `PAID`, hanya jika order masih `PENDING`, masih menahan reservasi stok, dan `gross_amount` cocok dengan total order.
  - `expire` / `cancel` / `deny` / `failure` → `EXPIRED` / `CANCELLED` / `FAILED`, lalu stok ukuran dikembalikan dalam satu transaksi. `deny` dan `failure` sama-sama menjadi `FAILED`.
  - Settlement terlambat setelah `CANCELLED` / `EXPIRED` / `FAILED` diabaikan.
- `gross_amount` kosong atau tidak cocok tidak boleh menandai `PAID`. Jika pembayaran belum lunas dan batas waktu sudah lewat, order tetap di-expire supaya stok kembali.
- Pemrosesan bersifat idempoten. Webhook dan rekonsiliasi tidak boleh mengubah status atau stok dua kali.
- Jika Midtrans tidak bisa dihubungi, pembacaan order tetap berhasil dengan status lokal. Kegagalan dicatat di log tanpa secret.
- Backend juga menjalankan pemeriksaan berkala untuk order `PENDING`, termasuk yang sudah melewati batas waktu bayar, supaya stok tidak tertahan selamanya. Pemeriksaan berjalan bergiliran agar order yang lebih baru tidak tertahan di belakang batch lama. Hanya satu instance backend yang menjalankan job ini pada satu waktu.
- Perubahan status hasil rekonsiliasi tetap membuat notifikasi in-app dengan aturan Fase 12.

### 4.8 Pemulihan Password (Fase 14)
- `POST /api/v1/auth/forgot-password` selalu mengembalikan respons sukses yang sama, baik email terdaftar maupun tidak.
- Token reset sekali pakai, kedaluwarsa 30 menit, dan disimpan dalam bentuk hash. Token mentah tidak disimpan di database dan tidak ditulis ke log.
- `POST /api/v1/auth/reset-password` menerima token dan password baru, lalu menyimpan hash bcrypt.
- Setelah reset berhasil, refresh token lama milik akun itu tidak boleh dipakai lagi.
- Tautan reset dikirim ke email akun memakai Gmail SMTP dan App Password. Respons API tidak mengembalikan token atau tautan reset.
- Jika email tidak terdaftar, backend tidak mengirim email dan tetap mengembalikan respons sukses yang sama.
- Jika pengiriman email gagal, kegagalan dicatat di log tanpa App Password, token, atau isi tautan reset.
- Endpoint lupa password dan reset password memakai rate limit Redis.

### 4.9 Ulasan Produk (Fase 15)
- Hanya member pemilik order `DELIVERED` yang boleh mengulas produk aktif yang ada di order itu.
- Satu member hanya boleh punya satu ulasan untuk satu produk.
- Rating wajib bilangan bulat 1–5. Komentar opsional, maksimal 500 karakter.
- Ulasan yang disembunyikan admin tidak tampil di halaman publik dan tidak masuk rata-rata rating.
- Halaman detail produk menampilkan rata-rata rating, jumlah ulasan, dan daftar ulasan yang terlihat.
- Member hanya boleh mengubah atau menghapus ulasan miliknya.
- Member dapat membaca ulasannya sendiri, termasuk yang disembunyikan, agar bisa mengubahnya atau mengetahui produk yang sudah diulas.
- Ulasan yang sudah disembunyikan admin tidak boleh dihapus member, supaya moderasi tidak dilewati dengan hapus lalu kirim ulang.

### 4.10 Ongkir (Fase 16)
- Ongkir dihitung di backend dari kota pada alamat pengiriman yang dipilih. Nilai ongkir dari client diabaikan.
- Admin mengatur tarif per kota. Kota yang belum punya tarif memakai tarif default.
- Order menyimpan `items_subtotal`, `shipping_fee`, dan `total_amount`. `total_amount` adalah jumlah yang ditagihkan ke Midtrans.
- Checkout, detail order member, dan detail order admin menampilkan rincian subtotal, ongkir, dan total.

### 4.11 Kupon (Fase 17)
- Admin membuat kupon dengan kode unik, jenis `PERCENT` atau `FIXED`, nilai diskon, minimum subtotal, batas diskon, kuota pemakaian, batas pemakaian per member, masa berlaku, dan status aktif.
- Diskon dihitung di backend dari subtotal produk. Ongkir tidak ikut didiskon.
- Satu checkout hanya boleh memakai satu kupon.
- Kupon yang tidak aktif, kedaluwarsa, di bawah minimum, atau sudah habis kuotanya ditolak. Total tetap dihitung ulang di backend.
- Pemakaian kupon dicatat saat checkout berhasil dibuat. Jika order kemudian `CANCELLED`, `EXPIRED`, atau `FAILED`, pemakaian itu dikembalikan.
- Order menyimpan kode kupon dan `discount_amount`.

### 4.12 Laporan Admin (Fase 18)
- Admin dapat melihat laporan untuk rentang tanggal: omzet, jumlah order dibayar, produk terlaris, dan ukuran yang paling sering habis.
- Omzet hanya menghitung order yang sudah dibayar dan tidak dibatalkan: `PAID`, `PROCESSING`, `SHIPPED`, `DELIVERED`.
- Omzet adalah jumlah `total_amount` order tersebut. Laporan juga mengembalikan `items_subtotal`, `discount_amount`, dan `shipping_fee`, dengan hubungan `omzet = items_subtotal - discount_amount + shipping_fee`.
- Produk terlaris memakai `line_subtotal`, yaitu jumlah harga baris sebelum diskon kupon dan tanpa ongkir. Jumlah `line_subtotal` seluruh produk pada rentang itu sama dengan `items_subtotal`.
- Ukuran yang paling sering habis didefinisikan sebagai ukuran yang paling banyak terjual pada order berbayar di rentang itu. Stok historis tidak disimpan, jadi daftar ini tidak memakai stok saat ini dan tidak berubah hanya karena restock atau stok dinolkan admin.
- Nama produk dan ukuran pada laporan diambil dari snapshot order, bukan dari katalog saat laporan dibuka.
- Laporan hanya untuk admin. Member dan guest tidak boleh mengakses endpoint laporan.

### 4.13 Perapian Etalase dan Panel Admin (Fase 19)
- Pengunjung pertama membuka landing di `/`. Katalog pindah ke `/catalog`.
- Landing menampilkan hero bergambar dari foto produk katalog, tombol ke katalog dan pasangan yang masih ada stok, kategori toko, pintasan ukuran EU ke `/catalog?size=...`, carousel, produk terbaru, produk yang masih ada stok, dan ringkasan cara belanja: pilih ukuran, masuk keranjang, bayar.
- Landing hanya menampilkan kategori katalog toko. Daftar produk terbaru dan daftar produk yang masih ada stok tidak boleh mengulang kumpulan produk yang sama.
- Kartu produk menampilkan sisa stok atau status stok menipis dari `total_stock`.
- Navbar toko menampilkan menu belanja, pencarian yang mengarah ke `/catalog?q=...`, keranjang, dan menu akun. Checkout tetap dari keranjang. Toko punya footer.
- Halaman akun member memakai navigasi yang sama untuk profil, alamat, order, wishlist, dan notifikasi. Tautan notifikasi tersedia di desktop.
- Form tambah dan edit kategori, ongkir, dan kupon memakai dialog. Tambah produk memakai dialog. Edit produk, varian, stok, dan foto tetap di halaman detail. Setelah produk dibuat, admin masuk ke halaman detail itu.
- Konfirmasi hapus atau aksi yang tidak bisa dibatalkan memakai alert dialog: hapus kategori, hapus ongkir, nonaktifkan kupon, nonaktifkan produk, hapus foto, sembunyikan ulasan, hapus alamat, dan kirim pesanan.
- Dialog, alert dialog, select, panel lonceng notifikasi, dan menu akun memakai transisi masuk dan keluar yang halus. Jika pengguna meminta `prefers-reduced-motion`, transisi itu dikurangi atau dihilangkan.
- Produk tidak dihapus permanen. `DELETE /api/v1/admin/products/:id` tetap menonaktifkan produk. Ulasan admin tetap disembunyikan atau ditampilkan kembali, tanpa hapus permanen.
- Hasil aksi yang perlu umpan balik memakai toast. Error validasi field tetap di dekat input. Halaman yang menunggu data memakai skeleton.
- Font judul adalah Fraunces. Font isi adalah Outfit. Keduanya di-host sendiri.
- Login, register, lupa password, reset password, profil, ganti password, dan checkout tetap berupa halaman.
- Landing tidak mengklaim mesin rekomendasi. Bagian produk memakai data katalog yang sudah ada: terbaru dan masih ada stok.

---

## 5. Rancangan Skema Database (PostgreSQL)

- **`users`**: `id`, `name`, `email` (unique), `password_hash`, `role` (`member` | `admin`), `created_at`, `updated_at`.
- **`addresses`**: `id`, `user_id` (FK), `recipient_name`, `phone`, `street_address`, `city`, `postal_code`, `is_default`, `created_at`, `updated_at`.
- **`categories`**: `id`, `name`, `slug` (unique), `description`, `created_at`.
- **`products`**: `id`, `category_id` (FK), `name`, `slug` (unique), `brand`, `description` (wajib, 20–2000 karakter), `base_price`, `is_active`, `created_at`, `updated_at`.
- **`product_images`**: `id`, `product_id` (FK), `image_url`, `is_primary`, `sort_order`.
- **`product_variants`**: `id`, `product_id` (FK), `size` (misal `"40"`, `"41"`, `"42"`), `sku` (unique), `price_override` (nullable), `stock` (integer >= 0), `updated_at`.
- **`orders`**: `id`, `order_number` (unique, dikirim sebagai `order_id` ke Midtrans), `user_id` (FK), `shipping_address_snapshot` (JSONB), `items_subtotal`, `shipping_fee`, `discount_amount`, `coupon_code` (nullable), `total_amount`, `status` (`PENDING`, `PAID`, `PROCESSING`, `SHIPPED`, `DELIVERED`, `EXPIRED`, `FAILED`, `CANCELLED`), `snap_token`, `snap_redirect_url`, `payment_type`, `paid_at`, `tracking_number` (nullable), `shipped_at` (nullable), `created_at`, `updated_at`.
- **`order_items`**: `id`, `order_id` (FK), `product_variant_id` (FK), `product_name_snapshot`, `size_snapshot`, `unit_price`, `quantity`, `subtotal`.
- **`wishlist_items`**: `id`, `user_id` (FK), `product_id` (FK), `created_at` (unique per member + product).
- **`notifications`**: `id`, `user_id` (FK), `type`, `title`, `body`, `order_number` (nullable), `read_at` (nullable), `created_at`.
- **`password_reset_tokens`**: `id`, `user_id` (FK), `token_hash` (unique), `expires_at`, `used_at` (nullable), `created_at`.
- **`product_reviews`**: `id`, `user_id` (FK), `product_id` (FK), `order_id` (FK), `rating` (1–5), `comment`, `is_hidden`, `created_at`, `updated_at` (unique per member + product).
- **`shipping_rates`**: `id`, `city` (unique, case-insensitive), `fee`, `is_default`, `created_at`, `updated_at`. Hanya satu baris `is_default = true`.
- **`coupons`**: `id`, `code` (unique), `discount_type` (`PERCENT` | `FIXED`), `discount_value`, `min_subtotal`, `max_discount` (nullable), `usage_limit` (nullable), `per_user_limit`, `starts_at`, `ends_at`, `is_active`, `created_at`, `updated_at`.
- **`coupon_redemptions`**: `id`, `coupon_id` (FK), `user_id` (FK), `order_id` (FK), `created_at`.

---

## 6. Spesifikasi Endpoint API Utama (Golang + Gin)

| Method | Endpoint | Modul | Akses | Deskripsi |
| :--- | :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/register` | `member` | Public | Registrasi akun member baru. |
| `POST` | `/api/v1/auth/login` | `member` | Public | Login member & mengembalikan JWT token. |
| `POST` | `/api/v1/auth/refresh` | `member` | Public | Menukar refresh token sah menjadi access + refresh token baru. |
| `POST` | `/api/v1/auth/forgot-password` | `member` | Public | Meminta pemulihan password. Respons selalu sama agar email terdaftar tidak terbongkar. |
| `POST` | `/api/v1/auth/reset-password` | `member` | Public | Mengganti password memakai token reset yang masih berlaku. |
| `POST` | `/api/v1/auth/logout` | `member` | Member | Logout & memasukkan token ke Redis blacklist. |
| `GET` | `/api/v1/me` | `member` | Member | Profil member yang sedang login. |
| `PUT` | `/api/v1/me` | `member` | Member | Mengubah nama profil. |
| `PUT` | `/api/v1/me/password` | `member` | Member | Mengganti password setelah verifikasi password saat ini. |
| `GET` | `/api/v1/addresses` | `member` | Member | Daftar alamat pengiriman milik member. |
| `POST` | `/api/v1/addresses` | `member` | Member | Menambah alamat pengiriman baru. |
| `PUT` | `/api/v1/addresses/:id` | `member` | Member | Mengubah alamat milik member. |
| `DELETE` | `/api/v1/addresses/:id` | `member` | Member | Menghapus alamat milik member. |
| `PUT` | `/api/v1/addresses/:id/default` | `member` | Member | Menjadikan alamat sebagai alamat utama. |
| `GET` | `/api/v1/categories` | `catalog` | Public | Daftar kategori sepatu (di-*cache* di Redis). |
| `GET` | `/api/v1/products` | `catalog` | Public | Katalog sepatu dengan *pagination*, pencarian & filter. Setiap item menyertakan `description`. |
| `GET` | `/api/v1/products/:slug` | `catalog` | Public | Detail produk lengkap beserta daftar varian ukuran & stok. |
| `GET` | `/api/v1/products/:slug/reviews` | `review` | Public | Daftar ulasan produk yang tidak disembunyikan, plus rata-rata rating. |
| `POST` | `/api/v1/checkout` | `order` | Member | Validasi stok ukuran, hitung ongkir dan kupon di backend, buat order, dan generate Midtrans `snap_token`. |
| `POST` | `/api/v1/checkout/quote` | `order` | Member | Menghitung subtotal, ongkir, diskon, dan total tanpa membuat order. |
| `GET` | `/api/v1/orders` | `order` | Member | Daftar riwayat pesanan member, termasuk 1–3 foto pratinjau item. Order `PENDING` pada halaman itu direkonsiliasi ke Midtrans. |
| `GET` | `/api/v1/orders/:order_number` | `order` | Member | Detail pesanan & status pembayaran terkini. Untuk order `PENDING`, backend merekonsiliasi status ke Midtrans. Item menyertakan `product_id` agar ulasan bisa dikirim. |
| `POST` | `/api/v1/orders/:order_number/cancel` | `order` | Member | Membatalkan order `PENDING` milik member, menutup transaksi Midtrans yang belum dibayar, dan mengembalikan stok. |
| `POST` | `/api/v1/payments/midtrans/notification` | `payment` | Webhook | Menerima & memverifikasi notifikasi status dari Midtrans. |
| `GET` | `/api/v1/wishlist` | `wishlist` | Member | Daftar produk yang disimpan member. |
| `POST` | `/api/v1/wishlist` | `wishlist` | Member | Menyimpan produk ke wishlist. |
| `DELETE` | `/api/v1/wishlist/:productId` | `wishlist` | Member | Menghapus produk dari wishlist. |
| `GET` | `/api/v1/notifications` | `notification` | Member | Daftar notifikasi in-app milik member. |
| `GET` | `/api/v1/notifications/unread-count` | `notification` | Member | Jumlah notifikasi yang belum dibaca. |
| `PUT` | `/api/v1/notifications/:id/read` | `notification` | Member | Menandai satu notifikasi sudah dibaca. |
| `PUT` | `/api/v1/notifications/read-all` | `notification` | Member | Menandai semua notifikasi member sudah dibaca. |
| `GET` | `/api/v1/reviews` | `review` | Member | Daftar ulasan milik member, termasuk yang disembunyikan. Bisa difilter `product_id`. |
| `POST` | `/api/v1/reviews` | `review` | Member | Membuat ulasan untuk produk aktif dari order `DELIVERED` milik member. |
| `GET` | `/api/v1/reviews/:id` | `review` | Member | Detail satu ulasan milik member, termasuk yang disembunyikan. |
| `PUT` | `/api/v1/reviews/:id` | `review` | Member | Mengubah ulasan milik member. |
| `DELETE` | `/api/v1/reviews/:id` | `review` | Member | Menghapus ulasan milik member yang belum disembunyikan. |
| `POST` | `/api/v1/admin/categories` | `catalog` | Admin | Membuat kategori sepatu. |
| `PUT` | `/api/v1/admin/categories/:id` | `catalog` | Admin | Mengubah kategori sepatu. |
| `DELETE` | `/api/v1/admin/categories/:id` | `catalog` | Admin | Menghapus kategori yang tidak punya produk. |
| `GET` | `/api/v1/admin/products` | `catalog` | Admin | Daftar produk termasuk yang nonaktif. Setiap item menyertakan `description` dan foto utama. |
| `POST` | `/api/v1/admin/products` | `catalog` | Admin | Membuat produk sepatu. |
| `GET` | `/api/v1/admin/products/:id` | `catalog` | Admin | Detail produk termasuk yang nonaktif. |
| `PUT` | `/api/v1/admin/products/:id` | `catalog` | Admin | Mengubah produk sepatu, termasuk mengaktifkan ulang. |
| `DELETE` | `/api/v1/admin/products/:id` | `catalog` | Admin | Menonaktifkan produk dari katalog publik. |
| `POST` | `/api/v1/admin/products/:id/variants` | `catalog` | Admin | Menambah varian ukuran & stok. |
| `PUT` | `/api/v1/admin/variants/:variantId` | `catalog` | Admin | Mengubah varian ukuran & stok. |
| `POST` | `/api/v1/admin/products/:id/images` | `catalog` | Admin | Unggah foto produk ke Silo (JPEG/PNG/WebP, maks 5MB). |
| `PUT` | `/api/v1/admin/products/:id/images/:imageId/primary` | `catalog` | Admin | Menandai foto produk sebagai gambar utama. |
| `DELETE` | `/api/v1/admin/products/:id/images/:imageId` | `catalog` | Admin | Menghapus foto produk. |
| `GET` | `/api/v1/admin/dashboard` | `order` | Admin | Ringkasan produk, order per status, dan stok menipis. |
| `GET` | `/api/v1/admin/orders` | `order` | Admin | Memantau seluruh transaksi toko, dengan filter status, pencarian nomor order, dan 1–3 foto pratinjau item. |
| `GET` | `/api/v1/admin/orders/:order_number` | `order` | Admin | Detail transaksi toko tanpa kredensial Snap. Order `PENDING` direkonsiliasi ke Midtrans. |
| `PUT` | `/api/v1/admin/orders/:order_number/fulfillment` | `order` | Admin | Memajukan status pemenuhan (`PROCESSING` / `SHIPPED` / `DELIVERED`). `tracking_number` wajib saat `SHIPPED` dan maksimal 64 karakter. |
| `GET` | `/api/v1/admin/reviews` | `review` | Admin | Daftar ulasan, termasuk yang disembunyikan. |
| `PUT` | `/api/v1/admin/reviews/:id/visibility` | `review` | Admin | Menyembunyikan atau menampilkan kembali sebuah ulasan. |
| `GET` | `/api/v1/admin/shipping-rates` | `order` | Admin | Daftar tarif ongkir. |
| `POST` | `/api/v1/admin/shipping-rates` | `order` | Admin | Menambah tarif ongkir kota atau tarif default. |
| `PUT` | `/api/v1/admin/shipping-rates/:id` | `order` | Admin | Mengubah tarif ongkir. |
| `DELETE` | `/api/v1/admin/shipping-rates/:id` | `order` | Admin | Menghapus tarif kota. Tarif default tidak dihapus. |
| `GET` | `/api/v1/admin/coupons` | `coupon` | Admin | Daftar kupon. |
| `POST` | `/api/v1/admin/coupons` | `coupon` | Admin | Membuat kupon. |
| `PUT` | `/api/v1/admin/coupons/:id` | `coupon` | Admin | Mengubah kupon. |
| `GET` | `/api/v1/admin/reports` | `order` | Admin | Laporan omzet, order dibayar, produk terlaris, dan ukuran yang sering habis. |

---

## 7. Arsitektur Sistem, Clean Architecture & Struktur Monorepo

### 7.1 Prinsip Clean Architecture & Modularitas (`backend/`)
1. **Dependency Rule (Arah Ketergantungan Satu Arah):**
   - `entity/` (Core Domain) berada di lapisan terdalam dan **tidak boleh mengimpor** package eksternal seperti `gin`, `gorm`, `redis`, `minio`, atau `midtrans-go`.
   - `service/` (Use Case) hanya bergantung pada `entity/` dan *interface* (`Repository`, `CacheStore`, `PaymentGateway`, `TransactionManager`).
   - `handler/` (HTTP Gin) dan `repository/` (PostgreSQL) berada di lapisan terluar yang mengimplementasikan *interface* atau menerjemahkan request/response melalui `dto/` dan `model/`.
2. **Feature-Based Modularity (`internal/modules/`):**
   - Kode bisnis dipecah menjadi modul independen (`catalog`, `member`, `order`, `payment`, `wishlist`, `notification`, `review`, `coupon`).
   - Komunikasi lintas modul dilakukan melalui kontrak *interface* yang jelas (misalnya modul `order` memanggil kontrak `StockReserver` milik `catalog` dan `PaymentGateway` milik `payment`) sehingga mudah di-*mock* saat *unit testing* dan siap diekstrak menjadi *microservice* jika suatu saat dibutuhkan.
3. **Infrastruktur Terisolasi (`internal/platform/`):**
   - Implementasi konkret koneksi PostgreSQL, Redis, object storage S3/MinIO-API (Silo), dan Midtrans SDK dibungkus dalam *adapter* di `platform/` sehingga pergantian vendor/driver tidak mengubah kode logika bisnis di `modules/`.

### 7.2 Diagram Alur Arsitektur Lokal (Docker Network)

```text
                        ┌───────────────────────────────────────┐
                        │           Browser / Client            │
                        │   (UI Katalog, Cart & Midtrans Snap)  │
                        └───────────────────┬───────────────────┘
                                            │ HTTP (Port 80 / 3000 & 8080)
                        ┌───────────────────▼───────────────────┐
                        │       Nginx Reverse Proxy (Opsional)  │
                        │  / -> :3000 | /api -> :8080 | /s3 -> :9000
                        └───┬───────────────┬───────────────┬───┘
                            │               │               │
             ┌──────────────▼──┐         ┌──▼───────────┐ ┌─▼─────────────┐
             │    Frontend     │         │   Backend    │ │  Silo (svc:silo) │
             │ Next.js + TS    │◄───────►│ Golang + Gin │ │  S3/MinIO API    │
             │   (Port 3000)   │ REST/   │ (Clean Mod.) │ │   (Port 9000)    │
             └─────────────────┘ JSON    └──┬─────┬───┬─┘ └──────────────────┘
                                            │     │   │
                        ┌───────────────────┘     │   └───────────────────┐
                        ▼                         ▼                       ▼
             ┌────────────────────┐    ┌────────────────────┐   ┌───────────────────┐
             │   PostgreSQL 16    │    │      Redis 7       │   │  Midtrans Sandbox │
             │ (Produk, Stok,     │    │ (Cache Katalog &   │   │ (Snap API &       │
             │  Member, Order)    │    │  JWT Blacklist)    │   │  Webhook Tunnel)  │
             └────────────────────┘    └────────────────────┘   └───────────────────┘
```

### 7.3 Struktur Folder Monorepo (`sneakvault/`)

```text
sneakvault/
├── .github/
│   └── workflows/
│       ├── ci.yml                  # Pipeline test & lint (backend + frontend)
│       └── cd.yml                  # Build & push Docker image ke ghcr.io
├── backend/                        # Service Backend (Golang + Gin — Clean Modular)
│   ├── cmd/
│   │   └── api/
│   │       └── main.go             # Composition root / dependency injection & server start
│   ├── internal/
│   │   ├── platform/               # Adapter & koneksi infrastruktur luar
│   │   │   ├── config/             # Load & validasi .env
│   │   │   ├── postgres/           # Koneksi DB & implementasi TransactionManager
│   │   │   ├── redis/              # Client Redis & adapter CacheStore / RateLimiter
│   │   │   ├── minio/              # Adapter ObjectStorage (minio-go → Silo S3 API)
│   │   │   └── midtrans/           # Adapter SDK Midtrans Snap & verifier webhook
│   │   ├── shared/                 # Utilitas & middleware lintas modul
│   │   │   ├── errors/             # Domain error standar & HTTP status mapper
│   │   │   ├── middleware/         # JWT auth, CORS, rate limit Redis, zerolog
│   │   │   └── response/           # Format standar JSON response & pagination
│   │   └── modules/                # Feature-based modules (Clean Architecture per modul)
│   │       ├── catalog/            # Modul kategori, produk, varian ukuran & stok
│   │       │   ├── entity/         # Pure Go structs (Product, ProductVariant, Category)
│   │       │   ├── dto/            # Request & response payload HTTP
│   │       │   ├── handler/        # Gin HTTP handlers
│   │       │   ├── service/        # Business logic & cache invalidation
│   │       │   └── repository/     # DB models, mapper & query PostgreSQL
│   │       ├── member/             # Modul auth (register/login/logout), profil & alamat
│   │       │   ├── entity/
│   │       │   ├── dto/
│   │       │   ├── handler/
│   │       │   ├── service/
│   │       │   └── repository/
│   │       ├── order/              # Modul keranjang server-side, checkout & riwayat order
│   │       │   ├── entity/
│   │       │   ├── dto/
│   │       │   ├── handler/
│   │       │   ├── service/        # Orkestrasi Tx + lock stok ukuran + panggil PaymentGateway
│   │       │   └── repository/
│   │       ├── payment/            # Modul Midtrans Snap & idempotent webhook handler
│   │       │   ├── entity/
│   │       │   ├── dto/
│   │       │   ├── handler/
│   │       │   ├── service/
│   │       │   └── repository/
│   │       ├── wishlist/           # Wishlist member
│   │       ├── notification/       # Notifikasi in-app status pesanan
│   │       ├── review/             # Ulasan produk setelah pesanan diterima
│   │       └── coupon/             # Kupon diskon checkout
│   ├── migrations/                 # File migrasi SQL (golang-migrate)
│   ├── docs/                       # Hasil generate Swagger (Swaggo)
│   ├── .air.toml                   # Konfigurasi hot-reload lokal
│   ├── Dockerfile                  # Multi-stage build image Go
│   ├── go.mod
│   └── go.sum
├── frontend/                       # Service Frontend (Next.js + TypeScript — Feature Modular)
│   ├── src/
│   │   ├── app/                    # App Router (/, /catalog, /products/[slug], /categories/[slug], /checkout, /account)
│   │   ├── features/               # Modular per fitur di frontend
│   │   │   ├── catalog/            # Komponen ProductCard, SizePicker, FilterSidebar & API hooks
│   │   │   ├── cart/               # CartDrawer, Zustand cart store + persist
│   │   │   ├── auth/               # Login/Register forms, auth guard, profil & token interceptor
│   │   │   ├── checkout/           # CheckoutForm, Midtrans Snap trigger & OrderHistory
│   │   │   ├── admin/              # Shell admin, dashboard, katalog, order, ongkir, kupon & laporan
│   │   │   ├── notification/       # Daftar & badge notifikasi in-app
│   │   │   └── review/             # Form dan daftar ulasan produk
│   │   ├── components/
│   │   │   ├── ui/                 # Komponen base & variasi dari Origin UI + shadcn/ui (acuan AntiSlopUI)
│   │   │   └── motion/             # Reusable wrappers dari Motion Primitives (fade, slide, drawer)
│   │   ├── lib/                    # Axios instance, Zod helpers, formatter mata uang
│   │   └── types/                  # Shared TypeScript interfaces
│   ├── public/                     # Aset statis lokal
│   ├── Dockerfile                  # Multi-stage build image Next.js
│   ├── next.config.ts
│   ├── package.json
│   └── tsconfig.json
├── deploy/
│   └── nginx/
│       └── default.conf            # Konfigurasi reverse proxy lokal (opsional)
├── .env.example                    # Template environment variables
├── .gitignore
├── docker-compose.yml              # Orkestrasi lokal (frontend, backend, postgres, redis, silo)
└── PRD.md                          # Dokumen spesifikasi produk
```

### 7.4 Layanan Docker Lokal (`docker-compose.yml`)
Semua layanan berjalan dalam satu jaringan internal `sneakvault-net`:
1. **`frontend`**: Next.js (`localhost:3000`)
2. **`backend`**: Golang Gin + Air (`localhost:8080`, Swagger UI di `/swagger/index.html`)
3. **`postgres`**: PostgreSQL 16 Alpine (`localhost:5432`, volume persisten `postgres_data`)
4. **`redis`**: Redis 7 Alpine (`localhost:6379`)
5. **`silo`**: Object storage S3-compatible (image **`pgsty/silo`**; `localhost:9000` API, `localhost:9001` Web Console, volume persisten `silo_data`; env koneksi app tetap `MINIO_*`)
6. **`nginx` (Opsional)**: Reverse proxy tunggal di `localhost:80` (`/`, `/api`, `/s3`)

---

## 8. Strategi Pengujian (Standar Industri — Continuous per Fase)

Pengujian bersifat **berkelanjutan**: setiap fase yang menyelesaikan modul wajib membawa *unit test* yang relevan sebelum fase dianggap selesai. Fase 6 menambah *integration / concurrency / security audit*, bukan menggantikan *unit test* yang harus sudah ada sejak modul diimplementasikan.

### 8.1 Piramide Pengujian
| Lapisan | Tujuan | Tools | Kapan wajib |
| :--- | :--- | :--- | :--- |
| **Unit** | Isolasi logika bisnis/validasi tanpa DB/network sungguhan | Backend: `testing` + *table-driven* + mock/fakes pada *interface*; Frontend: **Vitest** untuk schema/filter/formatter/store murni | Setiap merge modul fitur (Fase 2+) |
| **Integration** | Kontrak antar-layer, Redis/Postgres, webhook Midtrans | `go test` dengan *service container* / test DB; skenario API terbatas | Fase 5–6 |
| **Concurrency / Race** | Anti-*overselling* stok ukuran | `go test -race` pada checkout bersamaan | Fase 6 (kriteria NFR) |
| **Static / Build** | Kualitas & kompatibilitas | `golangci-lint`, `tsc --noEmit`, `next lint`, `next build`, Docker build | Setiap CI path |

### 8.2 Aturan Backend (`backend/`)
1. **Target utama unit test:** `internal/modules/*/service` dan adapter kritis di `platform/` (contoh: verifikasi *signature* Midtrans).
2. **Dependency Rule di test:** *service* diuji dengan *fake/mock* pada kontrak (`Repository`, `CacheStore`, `TokenBlacklist`, `PaymentGateway`, `TransactionManager`) — **dilarang** menyalakan PostgreSQL/Redis/Midtrans Sandbox untuk unit test.
3. **Gaya standar Go:** *table-driven tests*, nama `TestXxx`, file `*_test.go` sejajar paket yang diuji; gunakan `t.Helper()` pada helper assert.
4. **Definition of Done modul:** endpoint bisnis baru tidak boleh digabung tanpa unit test untuk *happy path* + minimal 1 *failure path* (validasi, konflik, not found, atau stok tidak cukup).

### 8.3 Aturan Frontend (`frontend/`)
1. **Runner:** **Vitest** (kompatibel Vite/Next ecosystem) dengan alias `@/*` yang sama seperti `tsconfig`.
2. **Prioritas unit test:** logika murni — Zod schemas (`features/*/schemas`), *query/filter parsers*, helper format (`lib/format`), reducer/store cart (Fase 4), util Midtrans client (Fase 4+).
3. **Komponen UI:** unit test komponen interaktif kritis opsional via Testing Library; jangan mengunci CI pada *snapshot* visual generik. Prefer assert perilaku (validasi form, disable size stok 0, qty clamp).
4. **Script wajib:** `npm run test` (= `vitest run`) harus hijau di lokal & CI sebelum merge perubahan `frontend/**`.

### 8.4 Gate CI & Lokal
- **Lokal backend:** `cd backend && go test -race ./...`
- **Lokal frontend:** `cd frontend && npm run test`
- **CI** menjalankan kedua perintah di atas sesuai *path filter*, selain lint/typecheck/build/Docker.

---

## 9. Alur CI/CD (GitHub Actions)

### 9.1 Continuous Integration (`.github/workflows/ci.yml`)
Berjalan otomatis pada setiap `push` dan `pull_request` dengan **path filtering** agar eksekusi cepat:
- **Backend Pipeline (berjalan saat ada perubahan di `backend/**` atau workflow):**
  1. Menjalankan *service container* `postgres:16` dan `redis:7` (siap untuk integration test bertahap).
  2. Menjalankan `golangci-lint` untuk pengecekan standar kode Go dan aturan impor antar-layer.
  3. Menjalankan `go test -v -race ./...` (unit test *service*/adapter dengan fake/mock; nanti ditambah integration/concurrency).
  4. Memverifikasi `docker build` untuk `backend/Dockerfile`.
- **Frontend Pipeline (berjalan saat ada perubahan di `frontend/**` atau workflow):**
  1. Menjalankan `npm ci`, `npm run lint`, dan `npx tsc --noEmit`.
  2. Menjalankan `npm run test` (Vitest unit tests).
  3. Menjalankan `npm run build` untuk memastikan tidak ada kegagalan kompilasi Next.js.
  4. Memverifikasi `docker build` untuk `frontend/Dockerfile`.

### 9.2 Continuous Delivery (`.github/workflows/cd.yml`)
Berjalan otomatis ketika kode di-*merge* ke branch `main`:
1. Melakukan *build* *image* produksi untuk `backend` dan `frontend`.
2. Melakukan *push* *image* ke **GitHub Container Registry (`ghcr.io`)** menggunakan `GITHUB_TOKEN` bawaan.
3. Siap ditarik (*pull*) oleh server staging/produksi kapan pun dibutuhkan.

---

## 10. Non-Functional Requirements & Kriteria Keberhasilan

- **Anti-Overselling:** Simulasi 10 permintaan *checkout* bersamaan untuk varian ukuran sepatu dengan stok tersisa 1 hanya boleh meloloskan 1 transaksi, sementara 9 lainnya menerima respons stok habis (`409 Conflict`).
- **Testabilitas Tinggi:** Seluruh *use case* bisnis di `internal/modules/*/service` dapat diuji secara terisolasi (*unit test*) tanpa harus menyalakan database PostgreSQL atau menembak API Midtrans sungguhan; logika murni frontend (schema/filter/store) diuji dengan Vitest.
- **Continuous Test Gate:** Setiap fase fitur yang selesai harus lulus unit test modul terkait di CI sebelum dianggap *done*.
- **Keamanan Kredensial:** `MIDTRANS_SERVER_KEY`, `JWT_SECRET`, dan kredensial database/object storage (`MINIO_*`) dikelola melalui file `.env` (diabaikan di `.gitignore`) dan tidak pernah terekspos ke *client bundle* Next.js.
- **Performa Katalog & UI:** Endpoint `GET /api/v1/products` dan `GET /api/v1/categories` yang terkena *cache hit* Redis merespons di bawah `50ms` di lingkungan lokal, sementara animasi **Motion Primitives** tetap menjaga *frame rate* mulus tanpa membebani *initial bundle* dan mengikuti acuan **AntiSlopUI** agar UI tetap bersih serta tidak berlebihan.
- **Kemudahan Onboarding:** Seluruh stack lokal dapat dinyalakan dari nol hanya dengan menyalin `.env.example` ke `.env` dan menjalankan `docker compose up -d`.