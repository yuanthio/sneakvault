# Product Requirements Document (PRD)
## Platform E-Commerce Sepatu (Monorepo: Next.js + Golang Gin Clean Modular + Midtrans Sandbox)

---

## 1. Informasi Dokumen & Ringkasan Eksekutif

- **Nama Proyek:** SneakVault (Footwear E-Commerce Platform)
- **Versi Dokumen:** 1.13 (Unified Single-File PRD — Clean Modular Architecture, Monorepo, UI Motion & Anti-Slop Stack, Local Docker & CI/CD Ready; object storage runtime = Silo; continuous unit-test gate; Fase 9–35 akun member, operasional admin, siklus pesanan, notifikasi, rekonsiliasi, pemulihan password, ulasan, ongkir, kupon, laporan, etalase, katalog, email transaksi, retur, checkout tamu, bahasa Indonesia, hardening, batas waktu bayar, ganti email, jejak admin, daftar tunggu, foto ulasan, peran staff, ambil di toko, multi-gudang, dan pemantauan produksi)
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
| **Guest (Pengunjung)** | Pengguna yang belum *login*. | Membuka landing page, melihat katalog, memfilter kategori/ukuran/harga/merek, melihat detail sepatu & sisa stok ukuran, melihat ulasan produk, menambah item ke keranjang lokal, melakukan registrasi/login, dan meminta pemulihan password. Mulai Fase 24, guest juga dapat checkout dengan nama, email, telepon, dan alamat, lalu membuka status order lewat tautan email. Kupon dan retur tetap khusus member. |
| **Member (Pembeli)** | Pengguna terdaftar yang telah *login*. | Semua hak akses Guest, mengelola profil & alamat pengiriman (termasuk edit, hapus, dan pilih alamat utama), memperbarui sesi lewat *refresh token*, melakukan *checkout* dengan Midtrans Snap, memakai kupon, membatalkan pesanan `PENDING`, memantau status pembayaran/pengiriman, melihat riwayat pesanan, menerima notifikasi in-app, dan memberi ulasan setelah pesanan `DELIVERED`. Mulai Fase 22 member juga menerima email status order. Mulai Fase 23 member dapat mengajukan retur atau tukar ukuran. Mulai Fase 28 member dapat mengganti email setelah verifikasi. Mulai Fase 30 member dapat masuk daftar tunggu ukuran yang habis. Mulai Fase 31 ulasan dapat disertai foto. Mulai Fase 33 member dapat memilih kirim atau ambil di toko. |
| **Staff (Fase 32)** | Petugas operasional toko. | Memproses order, stok, dan retur. Staff tidak mengubah kupon, ongkir, laporan, jejak admin, atau akun admin. |
| **Admin (Tahap 1.5 / Opsional)** | Pengelola toko. | Mengelola kategori, menambah/mengubah/mengaktifkan ulang produk sepatu, mengatur stok per varian ukuran, mengunggah & menandai foto utama ke object storage S3-compatible (Silo), memantau seluruh transaksi beserta detailnya, memperbarui status pemenuhan pesanan (`PROCESSING` / `SHIPPED` / `DELIVERED`), melihat ringkasan stok menipis, mengatur tarif ongkir dan kupon, menyembunyikan ulasan, serta melihat laporan penjualan. Mulai Fase 20 admin mencari dan memfilter daftar produk serta mengatur kategori yang tampil di etalase. Mulai Fase 23 admin menyetujui atau menolak retur, menerima barang retur, dan memproses refund. Mulai Fase 29 admin melihat jejak aksi dan mengunduh laporan CSV. Mulai Fase 32 admin penuh mengelola akun staff. Mulai Fase 33 admin menandai pesanan siap diambil. Mulai Fase 34 (opsional) admin mengatur stok per gudang. |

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
- **Cache & Rate Limiter:** Redis 7 (`github.com/redis/go-redis/v9`) — *caching* katalog/kategori sepatu, *rate limiting* endpoint sensitif, dan *blacklist* token saat *logout*. IP klien untuk rate limit hanya diambil dari `X-Forwarded-For` jika request datang dari proxy di `TRUSTED_PROXIES`.
- **Object Storage Lokal:** **Silo** (Compose service `silo`, image `pgsty/silo`, API kompatibel S3/MinIO) + SDK Go `github.com/minio/minio-go/v7` — penyimpanan foto sepatu self-hosted gratis. *Catatan:* image resmi `minio/minio` / `quay.io/minio/minio` sudah tidak dipublish gratis (Oktober 2025). Nama service Compose = `silo` (runtime); variabel env tetap `MINIO_*` karena kontrak koneksi mengikuti API/SDK MinIO-compatible.
- **Payment Gateway SDK:** Midtrans Go SDK (`github.com/midtrans/midtrans-go`) — pembuatan transaksi Snap dan verifikasi *webhook* notifikasi.
- **Email transaksional:** Gmail SMTP (`smtp.gmail.com`, port `587`, STARTTLS) dengan App Password. Dipakai untuk tautan pemulihan password. Mulai Fase 22 juga dipakai untuk email status order. Mulai Fase 24 dipakai untuk tautan status order tamu. Mulai Fase 28 dipakai untuk verifikasi ganti email. Mulai Fase 30 dipakai untuk pemberitahuan restock. Kredensial hanya di `.env`, tidak di kode atau log.
- **Keamanan & Validasi:** `golang-jwt/jwt/v5`, `golang.org/x/crypto/bcrypt`, `go-playground/validator/v10`, `gin-contrib/cors`.
- **Dokumentasi & Logging:** Swaggo (`swaggo/gin-swagger`) untuk dokumentasi REST API interaktif dan `rs/zerolog` untuk *structured JSON logging*. Mulai Fase 26, Swagger hanya aktif jika `APP_ENV` bukan `production`.

### 3.3 DevOps, Local Environment & CI/CD
- **Containerization:** Docker + Docker Compose — orkestrasi lokal untuk `frontend`, `backend`, `postgres`, `redis`, `silo`, dan `nginx`.
- **Hot Reload Lokal:** `air` (untuk Go) dan Next.js Fast Refresh.
- **Webhook Tunneling Lokal:** Cloudflare Tunnel (`cloudflared` gratis) — mengekspos endpoint *webhook* Gin lokal agar dapat menerima callback dari Midtrans Sandbox.
- **Testing:** `stretchr/testify` (unit & integration test Go), Vitest + Playwright (frontend).
- **CI/CD:** GitHub Actions + GitHub Container Registry (`ghcr.io`) — otomatisasi *linting*, pengujian, dan *build* Docker *image*.

---

## 4. Fitur Lengkap (Functional Requirements)

### 4.1 Modul Katalog (`catalog`) — Kategori & Varian Ukuran Sepatu
- **Manajemen Kategori:** Menampilkan daftar kategori sepatu (contoh: *Running*, *Sneakers*, *Casual*, *Basketball*, *Training*) dengan URL berbasis *slug* (`/categories/[slug]`). Mulai Fase 20, kategori punya penanda etalase `is_storefront`. Daftar publik hanya menampilkan kategori etalase.
- **Katalog:** Halaman katalog ada di `/catalog`. Filter dan pencarian tetap memakai query URL. Mulai Fase 20, daftar produk publik hanya menampilkan produk aktif dari kategori etalase; aturan ada di §4.14.
- **Deskripsi produk:** Setiap produk wajib punya deskripsi 20–2000 karakter setelah dipangkas. Daftar produk publik dan admin mengembalikan `description`. Kartu katalog menampilkan cuplikan. Halaman detail menampilkan deskripsi lengkap.
- **Pencarian & Filter Multi-Parameter:**
  - Pencarian berdasarkan nama atau merek sepatu. Mulai Fase 21, pencarian juga mencakup deskripsi dan SKU.
  - Filter berdasarkan kategori, ukuran sepatu (misal EU `38`–`45`), rentang harga minimum–maksimum, dan ketersediaan stok. Mulai Fase 21, katalog juga bisa difilter merek.
  - Pengurutan produk (*Terbaru*, *Harga Terendah*, *Harga Tertinggi*).
- **Halaman Detail Produk (`/products/[slug]`):**
  - Galeri gambar sepatu dari object storage S3-compatible (Silo) yang dioptimasi oleh `next/image` dengan transisi galeri dari **Motion Primitives**.
  - Pemilih varian ukuran interaktif berbasis **Origin UI + shadcn/ui** dengan acuan gaya dari **AntiSlopUI**: menampilkan setiap ukuran beserta status stoknya; ukuran dengan `stock == 0` dinonaktifkan (*disabled*).
  - Validasi jumlah pembelian agar tidak melebihi stok ukuran yang tersedia.
  - Mulai Fase 21, detail produk menampilkan panduan ukuran EU.
  - Mulai Fase 30, member yang login dapat masuk daftar tunggu pada ukuran yang stoknya 0.
- **Optimasi Redis:** Respons daftar kategori dan halaman pertama katalog disimpan melalui abstraksi `CacheStore` (**Redis**, `TTL` 5 menit) dan otomatis dihapus (*cache invalidation*) ketika ada perubahan data produk/stok.

### 4.2 Keranjang Belanja (Shopping Cart — Client State + Stock Validation)
- Menyimpan item berdasarkan kombinasi unik `product_id` + `product_variant_id` (ukuran spesifik).
- Mengubah kuantitas (`+` / `-`), menghapus item, dan menampilkan ringkasan subtotal secara *real-time* di dalam *slide-over cart drawer* dengan animasi **Motion Primitives** dan ikon **Phosphor Icons**.
- Validasi ulang ketersediaan stok varian ukuran ke endpoint katalog ketika pengguna membuka halaman keranjang atau menuju *checkout*.

### 4.3 Modul Member (`member`) — Autentikasi & Akun
- **Registrasi & Login:** Pendaftaran akun baru (nama lengkap, email unik, password di-*hash* dengan `bcrypt`) dan *login* yang menghasilkan *Access Token* (JWT) + *Refresh Token*.
- **Refresh Token:** `POST /api/v1/auth/refresh` menukar *refresh token* yang masih berlaku (dan belum di-*blacklist*) menjadi pasangan *access* + *refresh* baru. Access token yang kedaluwarsa tidak boleh langsung mengakhiri sesi jika refresh masih sah.
- **Logout Aman:** *Token* yang di-*logout* dicatat ke *blacklist* di **Redis** hingga masa berlakunya habis.
- **Profil Member:** Member dapat melihat profil (`GET /api/v1/me`), mengubah nama (`PUT /api/v1/me`), dan mengganti password (`PUT /api/v1/me/password`) setelah memverifikasi password saat ini. Sampai Fase 27, email tidak diubah. Mulai Fase 28, member dapat meminta ganti email; aturan ada di §4.22.
- **Pemulihan password (Fase 14):** Pengguna yang lupa password dapat meminta tautan reset. Detail aturan ada di §4.8.
- **Manajemen Alamat Pengiriman:** Member dapat menambah, mengedit, menghapus, dan memilih alamat utama untuk pengiriman pesanan. Hanya satu alamat `is_default = true` per member.

### 4.4 Modul Order (`order`) & Modul Payment (`payment` — Midtrans Sandbox)
1. **Inisiasi Checkout (`POST /api/v1/checkout`):**
   - Service `order` memvalidasi identitas member, alamat pengiriman, dan daftar item di keranjang. Mulai Fase 24, checkout tamu memakai nama, email, telepon, dan alamat tanpa akun.
   - Menggunakan **Transaction Manager** dan **Pessimistic Locking** (`SELECT ... FOR UPDATE`) pada tabel `product_variants` untuk memastikan stok ukuran mencukupi dan langsung melakukan reservasi/pengurangan stok sementara secara *atomic*. Mulai Fase 27, setiap order baru menyimpan batas waktu bayar yang juga dikirim ke Midtrans; aturan ada di §4.21.
   - Mulai Fase 33, checkout menerima metode `delivery` atau `pickup`.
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
     - Mulai Fase 23, `refund` / `partial_refund` hanya memperbarui catatan refund. Status order dan stok tidak berubah.
4. **Riwayat & Detail Pesanan (`/account/orders`):** Menampilkan daftar seluruh pesanan member beserta status terkini, rincian sepatu/ukuran yang dibeli, tombol lanjut bayar jika status masih `PENDING`, dan tombol batalkan jika status masih `PENDING`. Daftar order member dan admin menampilkan 1–3 foto pratinjau item. Foto diambil dari foto utama produk saat ini, karena snapshot order tidak menyimpan gambar. Jika produk tidak punya foto, daftar menampilkan placeholder.
5. **Pembatalan Member (`POST /api/v1/orders/:order_number/cancel`):** Hanya pemilik order dan hanya jika status `PENDING`. Sebelum status lokal diubah, backend wajib menutup transaksi Midtrans yang belum dibayar (`expire`). Jika Snap belum membuat charge Core API, backend membuat ulang Snap dengan `order_id` yang sama agar token/URL lama tidak berlaku. Jika Midtrans sudah `settlement`/`capture`, cancel ditolak. Jika penutupan Midtrans gagal, order tetap `PENDING` dan stok tidak dikembalikan. Pembatalan bersifat *idempoten*, mengubah status menjadi `CANCELLED`, dan **mengembalikan stok ukuran** dalam satu transaksi. Order `PAID` tidak dibatalkan lewat alur ini. Mulai Fase 23, refund order yang sudah dibayar hanya lewat retur yang disetujui admin setelah barangnya diterima toko; aturan ada di §4.17.
6. **Pemenuhan setelah bayar:** Setelah `PAID`, admin dapat memajukan status secara berurutan: `PAID` → `PROCESSING` → `SHIPPED` → `DELIVERED`. Saat `SHIPPED`, admin wajib mengisi `tracking_number` (maksimal 64 karakter). Status pembayaran Midtrans (`EXPIRED` / `FAILED` / `CANCELLED` dari webhook) tetap berlaku untuk order yang belum `PAID`. Webhook tidak boleh menimpa status pemenuhan yang sudah berjalan. Mulai Fase 33, pesanan `pickup` memakai `PAID` → `PROCESSING` → `READY_FOR_PICKUP` → `DELIVERED`, dan nomor resi hanya wajib untuk pesanan yang dikirim. Mulai Fase 23, backend mencatat `delivered_at` saat order menjadi `DELIVERED`.
7. **Rekonsiliasi pembayaran (Fase 13):** Status order `PENDING` tidak boleh bergantung hanya pada webhook. Detail aturan ada di §4.7.
8. **Ongkir dan kupon (Fase 16–17):** Total yang dikirim ke Midtrans dihitung di backend, termasuk ongkir dan diskon. Detail aturan ada di §4.10 dan §4.11.

### 4.5 Operasional Admin (Fase 10)
- **Dashboard:** Ringkasan jumlah produk, order per status, dan daftar varian ukuran dengan stok menipis (ambang default `stock <= 3`). Mulai Fase 19, dashboard juga menampilkan chart status order, chart atau daftar stok menipis, dan omzet bulan berjalan dari laporan yang sudah ada. Kartu status membuka daftar order dengan filter status itu.
- **Detail transaksi:** Admin dapat membuka `GET /api/v1/admin/orders/:order_number` (item, alamat snapshot, pembayaran, status). Untuk order `PENDING`, backend merekonsiliasi status ke Midtrans. Response admin tidak mengembalikan `snap_token` atau `snap_redirect_url`.
- **Filter order:** `GET /api/v1/admin/orders` mendukung `status`, pencarian `order_number`, dan *pagination*.
- **Reaktivasi produk:** Produk nonaktif dapat diaktifkan kembali (`is_active = true`) agar muncul lagi di katalog publik.
- **Foto utama:** Admin dapat menandai satu gambar produk sebagai `is_primary`.
- **Daftar produk admin (Fase 20):** `GET /api/v1/admin/products` mendukung `q`, `category`, `is_active`, dan *pagination*. UI admin menampilkan tabel dengan pencarian dan filter itu.
- **Daftar kategori admin (Fase 20):** Panel admin membaca `GET /api/v1/admin/categories`, yang memuat semua kategori termasuk yang disembunyikan dari etalase.

### 4.6 Notifikasi In-App (Fase 12)
- Notifikasi disimpan di database toko, tanpa layanan email/push berbayar.
- Member menerima notifikasi saat status pesanannya berubah (`PAID`, `CANCELLED`, `EXPIRED`, `FAILED`, `PROCESSING`, `SHIPPED`, `DELIVERED`).
- Member dapat melihat daftar notifikasi, menandai satu atau semua sebagai sudah dibaca, dan melihat jumlah yang belum dibaca.
- Mulai Fase 22, perubahan status yang sama juga dikirim ke email akun memakai Gmail SMTP. Notifikasi in-app tetap ada. Aturan email ada di §4.16.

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
- Mulai Fase 31, ulasan dapat disertai foto. Aturan ada di §4.25.

### 4.10 Ongkir (Fase 16)
- Ongkir dihitung di backend dari kota pada alamat pengiriman yang dipilih. Nilai ongkir dari client diabaikan. Mulai Fase 33, pesanan `pickup` memakai ongkir 0.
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
- Mulai Fase 23, retur tidak mengembalikan pemakaian kupon. Mulai Fase 24, kupon tetap khusus member.

### 4.12 Laporan Admin (Fase 18)
- Admin dapat melihat laporan untuk rentang tanggal: omzet, jumlah order dibayar, produk terlaris, dan ukuran yang paling sering habis.
- Omzet hanya menghitung order yang sudah dibayar dan tidak dibatalkan: `PAID`, `PROCESSING`, `SHIPPED`, `DELIVERED`.
- Omzet adalah jumlah `total_amount` order tersebut. Laporan juga mengembalikan `items_subtotal`, `discount_amount`, dan `shipping_fee`, dengan hubungan `omzet = items_subtotal - discount_amount + shipping_fee`.
- Produk terlaris memakai `line_subtotal`, yaitu jumlah harga baris sebelum diskon kupon dan tanpa ongkir. Jumlah `line_subtotal` seluruh produk pada rentang itu sama dengan `items_subtotal`.
- Ukuran yang paling sering habis didefinisikan sebagai ukuran yang paling banyak terjual pada order berbayar di rentang itu. Stok historis tidak disimpan, jadi daftar ini tidak memakai stok saat ini dan tidak berubah hanya karena restock atau stok dinolkan admin.
- Nama produk dan ukuran pada laporan diambil dari snapshot order, bukan dari katalog saat laporan dibuka.
- Laporan hanya untuk admin. Member dan guest tidak boleh mengakses endpoint laporan. Staff Fase 32 juga tidak boleh mengakses laporan.
- Mulai Fase 23, omzet di atas tetap dihitung sebagai omzet kotor. Laporan menambah `refund_amount` dan `net_revenue = omzet - refund_amount`; aturan ada di §4.17.
- Mulai Fase 29, laporan dapat diunduh CSV dengan angka yang sama dengan laporan JSON, termasuk `refund_amount` dan `net_revenue`.

### 4.13 Perapian Etalase dan Panel Admin (Fase 19)
- Pengunjung pertama membuka landing di `/`. Katalog pindah ke `/catalog`.
- Landing menampilkan hero bergambar dari foto produk katalog, tombol ke katalog dan pasangan yang masih ada stok, kategori toko, pintasan ukuran EU ke `/catalog?size=...`, carousel, produk terbaru, produk yang masih ada stok, dan ringkasan cara belanja: pilih ukuran, masuk keranjang, bayar.
- Landing hanya menampilkan kategori katalog toko. Daftar produk terbaru dan daftar produk yang masih ada stok tidak boleh mengulang kumpulan produk yang sama.
- Kartu produk menampilkan sisa stok atau status stok menipis dari `total_stock`. Mulai Fase 20, kartu menampilkan jumlah ukuran yang masih ada, dan status habis atau stok menipis mengikuti aturan §4.14.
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

### 4.14 Kebersihan Katalog dan Stok Etalase (Fase 20)
- **Penanda etalase:** Kategori punya `is_storefront` dengan default `true`. Migrasi mengisi `false` untuk kategori lama yang cocok dengan pola kategori tes di `frontend/src/features/catalog/store-categories.ts` (misalnya `race-cat-...`, `coupon-race-...`, `preview-cat-...`, dan `test`). Data lama hanya disembunyikan, tidak dihapus.
- **Pengelolaan admin:** `GET /api/v1/admin/categories` mengembalikan semua kategori beserta `is_storefront`. Halaman kategori dan pilihan kategori pada form produk di panel admin memakai endpoint ini. Admin mengatur `is_storefront` lewat `POST /api/v1/admin/categories` dan `PUT /api/v1/admin/categories/:id`. Jika field itu tidak dikirim, kategori baru memakai `true` dan kategori lama mempertahankan nilainya.
- **Produk etalase:** Produk tampil di publik hanya jika `is_active = true` dan kategorinya `is_storefront = true`. Penyaringan dilakukan di query backend, sehingga total dan pagination ikut benar.
- **Akses langsung:** Produk di luar etalase diperlakukan seperti produk nonaktif. Detail produk dan ulasan publik mengembalikan `404`, ulasan baru dan penambahan wishlist ditolak, wishlist tidak menampilkannya, serta quote dan checkout menolaknya. Halaman kategori tersembunyi mengembalikan `404`. Riwayat order, pengembalian stok, laporan, dan panel admin tetap berjalan untuk produk itu.
- **Cache:** Perubahan `is_storefront` menginvalidasi cache katalog.
- **Tes integrasi:** Tes integrasi tidak meninggalkan data di database toko. Pakai database tes terpisah, atau daftarkan `t.Cleanup` sebelum fixture dibuat dan gagalkan tes jika pembersihan gagal. Fixture yang dipakai untuk checkout harus berada di kategori etalase.
- **Data stok:** Daftar produk publik dan admin mengembalikan `total_stock`, `available_size_count` (jumlah ukuran dengan `stock > 0`), dan `low_stock_size_count` (jumlah ukuran dengan `stock` 1–3).
- **Label stok kartu:** Kartu produk dan hero landing menampilkan jumlah ukuran yang masih ada, misalnya `3 sizes available`. Status habis jika `available_size_count = 0`. Status stok menipis jika semua ukuran yang masih ada tinggal 1–3 pasang (`low_stock_size_count = available_size_count`). Ambang 3 sama dengan dashboard admin.
- **Daftar produk admin:** Mendukung `q` (nama atau merek), `category` (slug atau ID), dan `is_active`, termasuk produk dari kategori tersembunyi. UI admin menampilkannya sebagai tabel.
- **Frontend:** Penyaringan kategori tes berdasarkan nama di frontend dihapus, supaya kategori yang ditampilkan admin benar-benar muncul.

### 4.15 Pencarian, Merek, dan Panduan Ukuran (Fase 21)
- Pencarian katalog (`q`, maksimal 100 karakter) mencakup nama, merek, deskripsi, dan SKU varian mana pun, termasuk ukuran yang stoknya habis. Pencarian di daftar produk admin tetap pada nama atau merek.
- Katalog publik dapat difilter merek lewat parameter `brand` pada `GET /api/v1/products`. Nilainya satu merek, dicocokkan utuh tanpa membedakan huruf besar-kecil, dan digabung dengan filter lain memakai AND. Merek yang tidak dikenal menghasilkan daftar kosong. `brand` yang dikirim lebih dari sekali atau query string yang rusak ditolak `400`.
- Nama merek maksimal 100 karakter, baik saat admin menyimpan produk maupun saat dipakai sebagai filter.
- `GET /api/v1/brands` mengembalikan pilihan merek (`name`, `product_count`) dari produk etalase yang aktif, urut nama, maksimal 200 merek. Penulisan yang hanya berbeda huruf besar-kecil atau spasi di tepi digabung menjadi satu. Nilai `name` dipakai sebagai parameter `brand`.
- Daftar merek dan halaman pertama per merek disimpan di cache Redis dan ikut diinvalidasi bersama cache katalog. Halaman per merek di-cache jika tidak ada filter lain dan penulisannya sama persis dengan merek yang tersimpan.
- Detail produk menampilkan panduan ukuran EU 38–45 beserta perkiraan panjang telapak dalam sentimeter. Ukuran yang tidak dijual produk itu ditandai.
- Halaman produk dan katalog memakai Open Graph dan canonical URL. Canonical memakai origin dari `NEXT_PUBLIC_SITE_URL` dan tidak memuat query filter.

### 4.16 Email Transaksi Pesanan (Fase 22)
- Backend mengirim email saat order menjadi `PAID`, `CANCELLED`, `EXPIRED`, `FAILED`, `SHIPPED`, dan `DELIVERED`. Status `PROCESSING` tetap hanya notifikasi in-app.
- Email `SHIPPED` memuat nomor resi.
- Email memakai Gmail SMTP yang sudah dipakai pemulihan password dan dikirim ke email akun, setelah transaksi status order commit.
- Setiap status hanya dikirim paling banyak sekali. Webhook atau pembacaan ulang tidak mengirim email status yang sama lagi.
- Niat kirim dicatat bersama perubahan status. Kiriman ditandai dimulai saat isi pesan mulai dikirim ke SMTP. Crash sebelum titik itu boleh dicoba lagi.
- Jika SMTP gagal atau menolak pesan sebelum pesan diterima, kiriman boleh dicoba lagi. Jika hasil SMTP tidak pasti, status itu tidak dikirim ulang.
- Kegagalan kirim dicatat di log tanpa secret, token, atau isi tautan.
- Pengiriman email tidak mengubah status order atau stok.
- Detail order member menjelaskan bahwa konfirmasi juga dikirim ke email akun, dan menampilkan status kirim yang sebenarnya: sudah dikirim, masih menunggu, hasil tidak pasti, atau tidak tercatat pada order lama. Halaman itu tidak mengklaim email sudah sampai jika kiriman belum diterima SMTP.
- Mulai Fase 25, template email transaksi memakai bahasa Indonesia.

### 4.17 Retur, Tukar Ukuran, dan Refund (Fase 23)

**Pengajuan**
- Hanya member pemilik order `DELIVERED` yang boleh mengajukan, paling lambat 7 × 24 jam setelah `delivered_at`. Untuk order lama yang sudah `DELIVERED`, migrasi mengisi `delivered_at` dari `updated_at`.
- Satu pengajuan bertipe `RETURN` (retur dengan refund) atau `EXCHANGE` (tukar ukuran), berisi alasan 10–500 karakter dan satu atau lebih item beserta jumlahnya.
- Jumlah per item tidak boleh melebihi jumlah yang dibeli dikurangi jumlah pada pengajuan lain yang `PENDING`, `APPROVED`, atau `COMPLETED`. Barang pengganti hasil tukar ukuran tidak bisa diajukan lagi.
- Status order tetap `DELIVERED`. Tombol batal tetap hanya untuk order `PENDING`.

**Alur**
- `PENDING` → `APPROVED`: admin menyetujui dan member mengirim barang kembali. Belum ada perubahan stok atau refund.
- `PENDING` → `REJECTED`: admin menolak dengan alasan.
- `APPROVED` → `COMPLETED`: admin menandai barang sudah diterima toko dan menentukan per item apakah barang layak jual. Stok hanya kembali untuk item yang layak jual. Perubahan stok, status, dan pembuatan catatan refund terjadi dalam satu transaksi dan hanya sekali.
- `APPROVED` → `REJECTED`: admin menutup pengajuan dengan alasan jika barang tidak sampai atau tidak sesuai. Tidak ada perubahan stok atau refund.
- `COMPLETED` dan `REJECTED` bersifat final. Member melihat status pengajuan dan refund di detail order. Admin melihat antrean retur.

**Tukar ukuran**
- Varian pengganti harus ukuran lain dari produk yang sama, produknya masih tampil di etalase, dan harga saat ini sama dengan `unit_price` pada order. Tidak ada selisih bayar atau refund.
- Stok pengganti dicek saat pengajuan dan persetujuan, lalu dikunci dan dikurangi saat barang diterima. Jika saat itu syarat tidak terpenuhi, seluruh langkah dibatalkan dan pengajuan tetap `APPROVED`.

**Nominal refund**
- Backend menghitung nominal dari snapshot order. Nominal dari client diabaikan.
- `discount_amount` dibagi ke setiap item sebanding dengan `subtotal` item terhadap `items_subtotal`. Nilai bersih item = `subtotal` - bagian diskonnya. Jumlah nilai bersih semua item harus sama dengan `items_subtotal - discount_amount`.
- Refund sebagian memakai bagian nilai bersih item sesuai jumlah yang diretur. Pembulatan Rupiah dihitung kumulatif per item, sehingga semua retur atas satu item berjumlah tepat sama dengan nilai bersihnya.
- Ongkir awal tidak dikembalikan. Pemakaian kupon tidak dikembalikan. Biaya kirim balik dan kirim pengganti diatur di luar aplikasi.
- Total refund satu order tidak boleh melebihi `items_subtotal - discount_amount`. Jika nominalnya 0, retur selesai tanpa catatan refund.

**Pelaksanaan refund**
- Satu pengajuan punya paling banyak satu catatan refund. Midtrans dipanggil setelah transaksi database commit, memakai Refund API (`POST /v2/{order_id}/refund`) dengan `refund_key` yang stabil.
- Jalur `MIDTRANS` dipakai jika `payment_type` didukung Refund API. Per Desember 2026 daftarnya `credit_card`, `gopay`, `shopeepay`, `dana`, `ovo`, `qris`, `kredivo`, dan `akulaku`. Daftar dan batasnya dicek ulang di [dokumentasi Midtrans](https://docs.midtrans.com/reference/refund-transaction) saat implementasi.
- Jalur `MANUAL` dipakai untuk metode lain, misalnya Virtual Account dan minimarket, serta jika `payment_type` kosong. Admin mentransfer di luar aplikasi, lalu menandai refund selesai dengan nomor referensi transfer. Aplikasi tidak menyimpan nomor rekening pembeli.
- Status refund: `PROCESSING`, `AWAITING_MANUAL`, `FAILED`, `SUCCEEDED`. Refund Midtrans menjadi `SUCCEEDED` setelah Midtrans menerimanya, lewat respons sukses atau entri `refund_key` yang sama pada daftar `refunds` di status transaksi.
- Jika hasil panggilan tidak pasti (timeout atau error server), refund tetap `PROCESSING`. Backend mengecek status Midtrans lewat job berkala sebelum mencoba lagi dengan `refund_key` yang sama. Pengecekan status yang gagal, termasuk respons `401` atau `404`, tidak dianggap bukti bahwa refund belum ada, dan Refund API tidak dipanggil lagi sampai status berhasil dibaca. Refund seperti ini tidak boleh dialihkan ke manual.
- Jika Midtrans menolak dengan pasti, misalnya karena batas waktu refund lewat, refund sebagian tidak didukung, atau fitur refund belum aktif, backend mengecek daftar refund Midtrans. Status menjadi `FAILED` hanya jika status Midtrans berhasil dibaca dan `refund_key` itu tidak ada. Jika pengecekan status gagal, refund tetap `PROCESSING`. Admin dapat mencoba lagi atau mengalihkannya ke `MANUAL` hanya setelah status Midtrans memastikan key itu belum diterima. `refund_key` baru hanya dibuat jika percobaan sebelumnya pasti gagal, key lama sudah tidak ada di status Midtrans, dan batas pakai ulang 7 hari sudah lewat.
- Webhook `refund` dan `partial_refund` memicu pengecekan status ke Midtrans, karena rincian refund tidak tercakup `signature_key`. Pemrosesannya idempoten.

**Laporan**
- Omzet, jumlah order dibayar, produk terlaris, dan ukuran terlaris tetap memakai snapshot order.
- `refund_amount` adalah jumlah refund `SUCCEEDED` yang `refunded_at`-nya masuk rentang laporan. `net_revenue = omzet - refund_amount` dan bisa bernilai negatif pada rentang tertentu.

### 4.18 Checkout Tamu (Fase 24)
- Tamu checkout dengan nama, email, telepon, dan alamat tanpa akun. Validasi alamat sama dengan alamat member.
- Order tamu punya `user_id` kosong dan `guest_email` terisi (huruf kecil). Order member tetap punya `user_id`. Order tamu tidak dikaitkan ke akun member walaupun emailnya sama.
- Request tanpa token diproses sebagai tamu. Token login yang tidak sah atau kedaluwarsa ditolak `401`. Member yang login tetap memakai alur alamat akun.
- Harga, ongkir, dan stok dihitung di backend lewat jalur yang sama dengan member.
- **Kupon:** Kupon khusus member. Quote dan checkout tamu yang mengirim kode kupon ditolak, dan frontend mengarahkan tamu untuk login.
- **Batas:** Satu order tamu maksimal 5 pasang. Satu email maksimal punya 2 order tamu `PENDING`, dan batas ini tetap berlaku saat checkout bersamaan. Checkout, quote, dan permintaan tautan tamu memakai rate limit Redis per IP.
- **Tautan status:** Tautan dikirim ke `guest_email` setelah order dibuat dan disertakan di email status Fase 22. Token berlaku 30 hari sejak diterbitkan, bisa dibuka berkali-kali, hanya membuka satu order, dan disimpan sebagai hash. Karena token mentah tidak disimpan, setiap email menerbitkan token baru.
- **Tautan baru:** Tamu dapat meminta tautan baru dengan nomor order dan email. Respons selalu sama. Jika cocok, backend mencabut token lama dan mengirim token baru.
- **Isi halaman:** Status, item, rincian biaya, dan nomor resi. Order `PENDING` direkonsiliasi ke Midtrans. Selama `PENDING`, tamu dapat melanjutkan pembayaran dan membatalkan order dengan aturan yang sama seperti member. Respons checkout tamu hanya memberi kredensial Snap untuk pembayaran saat itu.
- Token yang salah, kedaluwarsa, atau dicabut mendapat respons `404` yang sama. Halaman status memakai `Referrer-Policy: no-referrer` dan `noindex`.
- Order tamu tidak membuat notifikasi in-app dan tidak bisa dipakai untuk ulasan atau retur. Admin tetap melihat dan memprosesnya.

### 4.19 Bahasa Indonesia di Etalase (Fase 25)
- Landing, katalog, keranjang, checkout, akun, dan notifikasi memakai bahasa Indonesia.
- Template email transaksi memakai bahasa Indonesia.
- Panel admin tetap bahasa Inggris, kecuali diminta sebaliknya.
- Format harga tetap Rupiah.

### 4.20 Hardening Produksi (Fase 26)
- Swagger hanya aktif jika `APP_ENV` bukan `production`.
- Password admin di `.env.example` ditandai khusus lokal dan wajib diganti di production.
- Host gambar produksi diizinkan, atau semua foto dilayani lewat `/silo-assets`.
- `docs/deploy.md` menjelaskan HTTPS, backup Postgres, dan backup volume Silo.
- Token sesi pindah ke cookie `HttpOnly`, plus proteksi CSRF.
- Ada satu alur Playwright: login, keranjang, sampai halaman checkout.

### 4.21 Batas Waktu Pembayaran (Fase 27)
- Cara menahan stok tidak berubah. Checkout tetap mengurangi `product_variants.stock`, dan stok kembali lewat jalur Fase 11 dan Fase 13. Tidak ada tabel reservasi terpisah.
- Setiap order baru menyimpan `payment_expires_at = created_at + PAYMENT_WINDOW_MINUTES`. Default 120 menit (2 jam), dapat diatur lewat env dalam rentang 15–1440 menit. Perubahan env tidak mengubah order yang sudah ada.
- Batas yang sama dikirim ke Midtrans Snap lewat `expiry.start_time` dan `expiry.duration`, ditambah `page_expiry`, supaya batas bayar di Midtrans tidak melewati batas order.
- Job rekonsiliasi Fase 13 memakai `payment_expires_at`. Jika Midtrans memberi batas yang lebih awal, batas Midtrans yang dipakai. Sebelum stok dikembalikan, backend tetap mengecek dan menutup transaksi Midtrans. Jika Midtrans sudah lunas, order menjadi `PAID`. Jika penutupan gagal, order tetap `PENDING`.
- Order yang dibuat sebelum fase ini punya `payment_expires_at` kosong dan tetap mengikuti aturan Fase 13.
- Detail order member, tamu, dan admin mengembalikan `payment_expires_at`. Quote mengembalikan durasi bayar dalam menit.
- Checkout memberi tahu lama waktu bayar. Detail order `PENDING` menampilkan hitung mundur. Saat hitung mundur habis, tombol lanjut bayar disembunyikan dan halaman memuat ulang status dari backend. Selama backend masih `PENDING`, halaman menampilkan bahwa status sedang diperiksa.

### 4.22 Ganti Email Profil (Fase 28)
- Member meminta ganti email setelah memasukkan password saat ini.
- Backend menyimpan permintaan tertunda dan mengirim tautan ke email baru.
- Email akun baru berubah setelah tautan yang masih berlaku dibuka.
- Email yang sudah dipakai akun lain ditolak.
- Email lama tetap dipakai untuk login sampai verifikasi selesai.
- Token verifikasi disimpan dalam bentuk hash dan tidak ditulis ke log.

### 4.23 Jejak Admin dan Ekspor Laporan (Fase 29)
- Aksi penting admin dicatat: siapa, aksi, objek, dan waktu.
- Jejak mencakup perubahan stok, status order, kupon, ongkir, dan keputusan retur.
- Jejak tidak menyimpan password, token, atau secret.
- Daftar jejak admin mendukung filter aksi dan pagination.
- Laporan dapat diunduh CSV untuk omzet, refund, omzet bersih, order dibayar, produk terlaris, dan ukuran terlaris. Angka CSV sama dengan laporan JSON.

### 4.24 Daftar Tunggu Restock (Fase 30)
- Member dapat menambah dan menghapus ukuran dari daftar tunggu.
- Hanya ukuran dengan stok 0 yang boleh didaftarkan.
- Tamu tidak masuk daftar tunggu.
- Saat admin menambah stok ukuran itu dari 0, backend mengirim notifikasi in-app dan email, lalu menandai permintaan selesai.
- Pengiriman bersifat idempoten jika stok diubah lagi.

### 4.25 Foto Ulasan (Fase 31)
- Ulasan dapat memiliki foto, dengan batas jumlah dan ukuran file.
- Unggahan memeriksa tipe file yang diizinkan. Foto disimpan di Silo.
- Hanya pemilik ulasan yang boleh menambah atau menghapus fotonya, selama ulasan belum disembunyikan.
- Daftar ulasan publik hanya mengembalikan foto dari ulasan yang tampil.
- Admin tetap menyembunyikan atau menampilkan ulasan, termasuk fotonya.

### 4.26 Beberapa Peran Admin (Fase 32)
- Ada peran `staff` di samping `admin`.
- Endpoint admin dicek per izin.
- Staff boleh memproses order, stok, dan retur, termasuk menerima barang retur dan memproses refund.
- Staff tidak boleh mengubah kupon, ongkir, laporan, jejak admin, atau akun admin.
- Admin penuh dapat membuat atau menonaktifkan akun staff.
- Staff tidak bisa menaikkan perannya sendiri.
- Menu admin mengikuti izin akun yang login.

### 4.27 Ambil di Toko (Fase 33)
- Checkout menerima metode `delivery` atau `pickup`.
- `pickup` memakai ongkir 0 dan tidak wajib alamat kirim kota.
- Status pemenuhan pickup: `PAID` → `PROCESSING` → `READY_FOR_PICKUP` → `DELIVERED`.
- Pesanan kirim tetap memakai alur `SHIPPED` plus nomor resi.
- Nomor resi hanya wajib untuk pesanan yang dikirim.

### 4.28 Multi-Gudang (Fase 34)
- Setiap varian ukuran punya stok per gudang.
- Stok etalase adalah jumlah stok gudang yang aktif.
- Checkout mengunci dan mengurangi stok pada gudang yang dipilih aturan toko, tanpa membuat stok gabungan minus.
- Admin dapat melihat stok per gudang dan memindah stok antar gudang dalam satu transaksi.
- Kartu dan detail produk tetap menampilkan ketersediaan ukuran secara gabungan.
- Fase ini opsional dan dikerjakan jika toko punya lebih dari satu tempat stok. Fase 35 tidak bergantung pada fase ini.

### 4.29 Pemantauan Produksi (Fase 35)
- `/healthz` tetap untuk proses hidup.
- `/api/v1/health` sudah memeriksa Postgres, Redis, dan Silo dan tetap dipertahankan. `/readyz` memakai ulang pemeriksaan yang sama: `200` jika semua siap dan `503` jika salah satu gagal. Responsnya hanya berisi status siap, tanpa rincian dependensi.
- `/readyz` tidak memakai rate limit Redis, karena limiter itu mengembalikan `500` saat Redis mati. Hasil pemeriksaan disimpan sebentar di memori agar probe tidak membebani dependensi. Nginx meneruskan `/readyz` ke backend.
- Backend mencatat metrik jumlah request, status error, dan hasil job rekonsiliasi. Metrik hanya tersedia di jaringan internal.
- Log error tidak memuat token, password, atau kunci Midtrans.
- `docs/deploy.md` menjelaskan cek uptime dan lokasi log.
- Jika API tidak siap, toko menampilkan error yang jelas.
- Panel admin tidak mendapat dashboard metrik baru, kecuali diminta.

---

## 5. Rancangan Skema Database (PostgreSQL)

- **`users`**: `id`, `name`, `email` (unique), `password_hash`, `role` (`member` | `admin`; mulai Fase 32 juga `staff`), `created_at`, `updated_at`.
- **`addresses`**: `id`, `user_id` (FK), `recipient_name`, `phone`, `street_address`, `city`, `postal_code`, `is_default`, `created_at`, `updated_at`.
- **`categories`**: `id`, `name`, `slug` (unique), `description`, `created_at`. Mulai Fase 20 juga `is_storefront` (default `true`).
- **`products`**: `id`, `category_id` (FK), `name`, `slug` (unique), `brand`, `description` (wajib, 20–2000 karakter), `base_price`, `is_active`, `created_at`, `updated_at`.
- **`product_images`**: `id`, `product_id` (FK), `image_url`, `is_primary`, `sort_order`.
- **`product_variants`**: `id`, `product_id` (FK), `size` (misal `"40"`, `"41"`, `"42"`), `sku` (unique), `price_override` (nullable), `stock` (integer >= 0), `updated_at`. Mulai Fase 34, stok etalase adalah jumlah stok gudang aktif; `stock` tetap menjadi angka gabungan yang dibaca etalase.
- **`orders`**: `id`, `order_number` (unique, dikirim sebagai `order_id` ke Midtrans), `user_id` (FK, mulai Fase 24 boleh kosong untuk order tamu), `guest_email` (mulai Fase 24, nullable), `shipping_address_snapshot` (JSONB), `items_subtotal`, `shipping_fee`, `discount_amount`, `coupon_code` (nullable), `total_amount`, `status` (`PENDING`, `PAID`, `PROCESSING`, `SHIPPED`, `DELIVERED`, `EXPIRED`, `FAILED`, `CANCELLED`; mulai Fase 33 juga `READY_FOR_PICKUP`), `fulfillment_method` (mulai Fase 33: `delivery` | `pickup`), `snap_token`, `snap_redirect_url`, `payment_type`, `paid_at`, `tracking_number` (nullable), `shipped_at` (nullable), `delivered_at` (mulai Fase 23, nullable), `payment_expires_at` (mulai Fase 27, nullable), `created_at`, `updated_at`.
- **`order_items`**: `id`, `order_id` (FK), `product_variant_id` (FK), `product_name_snapshot`, `size_snapshot`, `unit_price`, `quantity`, `subtotal`.
- **`wishlist_items`**: `id`, `user_id` (FK), `product_id` (FK), `created_at` (unique per member + product).
- **`notifications`**: `id`, `user_id` (FK), `type`, `title`, `body`, `order_number` (nullable), `read_at` (nullable), `created_at`.
- **`password_reset_tokens`**: `id`, `user_id` (FK), `token_hash` (unique), `expires_at`, `used_at` (nullable), `created_at`.
- **`order_status_emails`** (Fase 22): `id`, `order_id` (FK), `user_id` (FK), `status` (`PAID` | `CANCELLED` | `EXPIRED` | `FAILED` | `SHIPPED` | `DELIVERED`), `claimed_at` (nullable), `send_started_at` (nullable), `sent_at` (nullable), `created_at`. Unik per order + status.
- **`product_reviews`**: `id`, `user_id` (FK), `product_id` (FK), `order_id` (FK), `rating` (1–5), `comment`, `is_hidden`, `created_at`, `updated_at` (unique per member + product).
- **`shipping_rates`**: `id`, `city` (unique, case-insensitive), `fee`, `is_default`, `created_at`, `updated_at`. Hanya satu baris `is_default = true`.
- **`coupons`**: `id`, `code` (unique), `discount_type` (`PERCENT` | `FIXED`), `discount_value`, `min_subtotal`, `max_discount` (nullable), `usage_limit` (nullable), `per_user_limit`, `starts_at`, `ends_at`, `is_active`, `created_at`, `updated_at`.
- **`coupon_redemptions`**: `id`, `coupon_id` (FK), `user_id` (FK), `order_id` (FK), `created_at`.
- **`return_requests`** (Fase 23): `id`, `order_id` (FK), `user_id` (FK), `type` (`RETURN` | `EXCHANGE`), `reason`, `status` (`PENDING` | `APPROVED` | `REJECTED` | `COMPLETED`), `admin_note` (nullable), `decided_by` (FK, nullable), `decided_at` (nullable), `received_at` (nullable), `created_at`, `updated_at`.
- **`return_request_items`** (Fase 23): `id`, `return_request_id` (FK), `order_item_id` (FK), `quantity`, `exchange_variant_id` (nullable), `exchange_size_snapshot` (nullable), `is_resellable` (nullable sampai barang diterima), `refund_amount` (0 untuk `EXCHANGE`). Unik per pengajuan + item order.
- **`refunds`** (Fase 23): `id`, `return_request_id` (FK, unique), `order_id` (FK), `amount`, `method` (`MIDTRANS` | `MANUAL`), `status` (`PROCESSING` | `AWAITING_MANUAL` | `FAILED` | `SUCCEEDED`), `refund_key` (unique, nullable), `refund_key_issued_at` (nullable), `manual_reference` (nullable), `failure_reason` (nullable), `processed_by` (FK, nullable), `refunded_at` (nullable), `created_at`, `updated_at`. `refund_key_issued_at` mencatat pemakaian pertama `refund_key` yang sedang berlaku agar batas pakai ulang 7 hari bisa ditegakkan.
- **`guest_order_tokens`** (Fase 24): `id`, `order_id` (FK), `token_hash` (unique), `expires_at`, `revoked_at` (nullable), `created_at`.
- **`email_change_tokens`** (Fase 28): `id`, `user_id` (FK), `new_email`, `token_hash` (unique), `expires_at`, `used_at` (nullable), `created_at`.
- **`admin_audit_logs`** (Fase 29): `id`, `actor_id` (FK), `action`, `object_type`, `object_id`, `created_at`. Tidak menyimpan password, token, atau secret.
- **`restock_waitlist`** (Fase 30): `id`, `user_id` (FK), `product_variant_id` (FK), `notified_at` (nullable), `created_at` (unique per member + varian yang masih aktif).
- **`review_images`** (Fase 31): `id`, `review_id` (FK), `image_url`, `sort_order`.
- **`warehouses`** (Fase 34): `id`, `name`, `is_active`, `created_at`, `updated_at`.
- **`warehouse_stocks`** (Fase 34): `id`, `warehouse_id` (FK), `product_variant_id` (FK), `stock` (integer >= 0), `updated_at` (unique per gudang + varian).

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
| `GET` | `/api/v1/categories` | `catalog` | Public | Daftar kategori sepatu (di-*cache* di Redis). Mulai Fase 20 hanya kategori etalase. |
| `GET` | `/api/v1/brands` | `catalog` | Public | Mulai Fase 21, pilihan merek dari produk etalase yang aktif beserta jumlah produknya (di-*cache* di Redis, dibatasi *rate limit*). |
| `GET` | `/api/v1/products` | `catalog` | Public | Katalog sepatu dengan *pagination*, pencarian & filter. Setiap item menyertakan `description`. Mulai Fase 20 hanya produk etalase, plus `available_size_count` dan `low_stock_size_count`. Mulai Fase 21 pencarian mencakup deskripsi dan SKU, serta filter `brand`. |
| `GET` | `/api/v1/products/:slug` | `catalog` | Public | Detail produk lengkap beserta daftar varian ukuran & stok. Mulai Fase 20, produk di luar etalase mengembalikan `404`. |
| `GET` | `/api/v1/products/:slug/reviews` | `review` | Public | Daftar ulasan produk yang tidak disembunyikan, plus rata-rata rating. Mulai Fase 20 hanya untuk produk etalase. Mulai Fase 31 menyertakan foto ulasan yang tampil. |
| `POST` | `/api/v1/checkout` | `order` | Member | Validasi stok ukuran, hitung ongkir dan kupon di backend, buat order, dan generate Midtrans `snap_token`. Mulai Fase 24 juga untuk tamu, tanpa kupon. Mulai Fase 27 menyimpan batas waktu bayar. Mulai Fase 33 menerima `delivery` atau `pickup`. |
| `POST` | `/api/v1/checkout/quote` | `order` | Member | Menghitung subtotal, ongkir, diskon, dan total tanpa membuat order. Mulai Fase 24 juga untuk tamu, tanpa kupon. |
| `GET` | `/api/v1/orders` | `order` | Member | Daftar riwayat pesanan member, termasuk 1–3 foto pratinjau item. Order `PENDING` pada halaman itu direkonsiliasi ke Midtrans. |
| `GET` | `/api/v1/orders/:order_number` | `order` | Member | Detail pesanan & status pembayaran terkini. Untuk order `PENDING`, backend merekonsiliasi status ke Midtrans. Item menyertakan `product_id` agar ulasan bisa dikirim. Mulai Fase 23 item juga menyertakan `id` agar pengajuan retur merujuk baris order yang benar. Mulai Fase 27 menyertakan `payment_expires_at`. |
| `POST` | `/api/v1/orders/:order_number/cancel` | `order` | Member | Membatalkan order `PENDING` milik member, menutup transaksi Midtrans yang belum dibayar, dan mengembalikan stok. |
| `GET` | `/api/v1/guest/orders/:token` | `order` | Public | Mulai Fase 24, status order tamu lewat token tautan email. |
| `POST` | `/api/v1/guest/orders/:token/cancel` | `order` | Public | Mulai Fase 24, membatalkan order tamu `PENDING` lewat token. |
| `POST` | `/api/v1/guest/order-links` | `order` | Public | Mulai Fase 24, meminta tautan status baru dengan nomor order dan email. Respons selalu sama. |
| `POST` | `/api/v1/orders/:order_number/returns` | `order` | Member | Mulai Fase 23, mengajukan retur atau tukar ukuran maksimal 7 hari setelah `DELIVERED`. |
| `GET` | `/api/v1/orders/:order_number/returns` | `order` | Member | Mulai Fase 23, status pengajuan retur milik member. |
| `POST` | `/api/v1/me/email` | `member` | Member | Mulai Fase 28, meminta ganti email setelah verifikasi password. |
| `POST` | `/api/v1/auth/verify-email` | `member` | Public | Mulai Fase 28, mengaktifkan email baru memakai token yang masih berlaku. |
| `GET` | `/api/v1/waitlist` | `catalog` | Member | Mulai Fase 30, daftar tunggu restock milik member. |
| `POST` | `/api/v1/waitlist` | `catalog` | Member | Mulai Fase 30, menambah ukuran habis ke daftar tunggu. |
| `DELETE` | `/api/v1/waitlist/:id` | `catalog` | Member | Mulai Fase 30, menghapus ukuran dari daftar tunggu. |
| `POST` | `/api/v1/payments/midtrans/notification` | `payment` | Webhook | Menerima & memverifikasi notifikasi status dari Midtrans. |
| `GET` | `/api/v1/wishlist` | `wishlist` | Member | Daftar produk yang disimpan member. Mulai Fase 20 hanya produk etalase. |
| `POST` | `/api/v1/wishlist` | `wishlist` | Member | Menyimpan produk ke wishlist. Mulai Fase 20 hanya produk etalase. |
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
| `POST` | `/api/v1/reviews/:id/images` | `review` | Member | Mulai Fase 31, unggah foto ulasan milik member. |
| `DELETE` | `/api/v1/reviews/:id/images/:imageId` | `review` | Member | Mulai Fase 31, hapus foto ulasan milik member yang belum disembunyikan. |
| `GET` | `/api/v1/admin/categories` | `catalog` | Admin | Mulai Fase 20, semua kategori termasuk yang tersembunyi, beserta `is_storefront`. |
| `POST` | `/api/v1/admin/categories` | `catalog` | Admin | Membuat kategori sepatu. Mulai Fase 20 menerima `is_storefront`. |
| `PUT` | `/api/v1/admin/categories/:id` | `catalog` | Admin | Mengubah kategori sepatu. Mulai Fase 20 menerima `is_storefront`. |
| `DELETE` | `/api/v1/admin/categories/:id` | `catalog` | Admin | Menghapus kategori yang tidak punya produk. |
| `GET` | `/api/v1/admin/products` | `catalog` | Admin | Daftar produk termasuk yang nonaktif. Setiap item menyertakan `description` dan foto utama. Mulai Fase 20 mendukung `q`, `category`, dan `is_active`. |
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
| `PUT` | `/api/v1/admin/orders/:order_number/fulfillment` | `order` | Admin | Memajukan status pemenuhan (`PROCESSING` / `SHIPPED` / `DELIVERED`). `tracking_number` wajib saat `SHIPPED` dan maksimal 64 karakter. Mulai Fase 32 juga untuk staff. Mulai Fase 33 pickup memakai `READY_FOR_PICKUP`. |
| `GET` | `/api/v1/admin/returns` | `order` | Admin | Mulai Fase 23, antrean retur. Mulai Fase 32 juga untuk staff. |
| `PUT` | `/api/v1/admin/returns/:id` | `order` | Admin | Mulai Fase 23, menyetujui atau menolak retur. Mulai Fase 32 juga untuk staff. |
| `POST` | `/api/v1/admin/returns/:id/receive` | `order` | Admin | Mulai Fase 23, menandai barang diterima dan kelayakan jualnya, lalu memproses stok dan refund. Mulai Fase 32 juga untuk staff. |
| `POST` | `/api/v1/admin/returns/:id/refund/retry` | `order` | Admin | Mulai Fase 23, mencoba lagi refund Midtrans yang `FAILED`. Mulai Fase 32 juga untuk staff. |
| `POST` | `/api/v1/admin/returns/:id/refund/manual` | `order` | Admin | Mulai Fase 23, mengalihkan refund `FAILED` ke manual atau menandai refund manual selesai dengan nomor referensi. Mulai Fase 32 juga untuk staff. |
| `GET` | `/api/v1/admin/reviews` | `review` | Admin | Daftar ulasan, termasuk yang disembunyikan. |
| `PUT` | `/api/v1/admin/reviews/:id/visibility` | `review` | Admin | Menyembunyikan atau menampilkan kembali sebuah ulasan. |
| `GET` | `/api/v1/admin/shipping-rates` | `order` | Admin | Daftar tarif ongkir. |
| `POST` | `/api/v1/admin/shipping-rates` | `order` | Admin | Menambah tarif ongkir kota atau tarif default. |
| `PUT` | `/api/v1/admin/shipping-rates/:id` | `order` | Admin | Mengubah tarif ongkir. |
| `DELETE` | `/api/v1/admin/shipping-rates/:id` | `order` | Admin | Menghapus tarif kota. Tarif default tidak dihapus. |
| `GET` | `/api/v1/admin/coupons` | `coupon` | Admin | Daftar kupon. |
| `POST` | `/api/v1/admin/coupons` | `coupon` | Admin | Membuat kupon. |
| `PUT` | `/api/v1/admin/coupons/:id` | `coupon` | Admin | Mengubah kupon. |
| `GET` | `/api/v1/admin/reports` | `order` | Admin | Laporan omzet, order dibayar, produk terlaris, dan ukuran yang sering habis. Mulai Fase 23 juga `refund_amount` dan `net_revenue`. |
| `GET` | `/api/v1/admin/reports.csv` | `order` | Admin | Mulai Fase 29, unduh laporan CSV dengan angka yang sama dengan laporan JSON. |
| `GET` | `/api/v1/admin/audit-logs` | `order` | Admin | Mulai Fase 29, jejak aksi admin dengan filter dan pagination. |
| `GET` | `/api/v1/admin/staff` | `member` | Admin | Mulai Fase 32, daftar akun staff. |
| `POST` | `/api/v1/admin/staff` | `member` | Admin | Mulai Fase 32, membuat akun staff. |
| `PUT` | `/api/v1/admin/staff/:id` | `member` | Admin | Mulai Fase 32, menonaktifkan atau mengaktifkan akun staff. |
| `GET` | `/api/v1/admin/warehouses` | `catalog` | Admin | Mulai Fase 34, daftar gudang. |
| `POST` | `/api/v1/admin/warehouses` | `catalog` | Admin | Mulai Fase 34, membuat gudang. |
| `PUT` | `/api/v1/admin/warehouses/:id` | `catalog` | Admin | Mulai Fase 34, mengubah gudang. |
| `POST` | `/api/v1/admin/warehouse-stocks/transfer` | `catalog` | Admin | Mulai Fase 34, memindah stok antar gudang dalam satu transaksi. |
| `GET` | `/healthz` | `platform` | Public | Proses hidup. |
| `GET` | `/api/v1/health` | `platform` | Public | Status Postgres, Redis, dan Silo beserta versi API. |
| `GET` | `/readyz` | `platform` | Public | Mulai Fase 35, `200` jika Postgres, Redis, dan Silo siap, selain itu `503`. Memakai ulang pemeriksaan `/api/v1/health`. |

---

## 7. Arsitektur Sistem, Clean Architecture & Struktur Monorepo

### 7.1 Prinsip Clean Architecture & Modularitas (`backend/`)
1. **Dependency Rule (Arah Ketergantungan Satu Arah):**
   - `entity/` (Core Domain) berada di lapisan terdalam dan **tidak boleh mengimpor** package eksternal seperti `gin`, `gorm`, `redis`, `minio`, atau `midtrans-go`.
   - `service/` (Use Case) hanya bergantung pada `entity/` dan *interface* (`Repository`, `CacheStore`, `PaymentGateway`, `TransactionManager`).
   - `handler/` (HTTP Gin) dan `repository/` (PostgreSQL) berada di lapisan terluar yang mengimplementasikan *interface* atau menerjemahkan request/response melalui `dto/` dan `model/`.
2. **Feature-Based Modularity (`internal/modules/`):**
   - Kode bisnis dipecah menjadi modul independen (`catalog`, `member`, `order`, `payment`, `wishlist`, `notification`, `review`, `coupon`). Retur, daftar tunggu, jejak admin, dan gudang tetap di modul yang sudah ada, kecuali implementasi nanti membutuhkan modul baru yang tetap mengikuti batas konteks yang sama.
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
│   ├── Dockerfile                  # Multi-stage build image Go; image production membawa migrations/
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
  4. Memverifikasi `docker build` untuk `backend/Dockerfile`, termasuk memastikan image production berjalan sebagai user non-root dan berisi file migrasi yang bisa dibaca.
- **Frontend Pipeline (berjalan saat ada perubahan di `frontend/**` atau workflow):**
  1. Menjalankan `npm ci`, `npm run lint`, dan `npx tsc --noEmit`.
  2. Menjalankan `npm run test` (Vitest unit tests).
  3. Menjalankan `npm run build` untuk memastikan tidak ada kegagalan kompilasi Next.js.
  4. Memverifikasi `docker build` untuk `frontend/Dockerfile`.

### 9.2 Continuous Delivery (`.github/workflows/cd.yml`)
Berjalan otomatis ketika kode di-*merge* ke branch `main`:
1. Melakukan *build* *image* produksi untuk `backend` dan `frontend`.
2. Melakukan *push* *image* ke **GitHub Container Registry (`ghcr.io`)** menggunakan `GITHUB_TOKEN` bawaan.
3. Jika secret deploy terisi, server mengambil commit yang sama, checkout commit itu, menarik image dengan tag SHA, menaikkan stack, lalu me-reload Nginx. `.env` di server tidak ditimpa.

---

## 10. Non-Functional Requirements & Kriteria Keberhasilan

- **Anti-Overselling:** Simulasi 10 permintaan *checkout* bersamaan untuk varian ukuran sepatu dengan stok tersisa 1 hanya boleh meloloskan 1 transaksi, sementara 9 lainnya menerima respons stok habis (`409 Conflict`).
- **Testabilitas Tinggi:** Seluruh *use case* bisnis di `internal/modules/*/service` dapat diuji secara terisolasi (*unit test*) tanpa harus menyalakan database PostgreSQL atau menembak API Midtrans sungguhan; logika murni frontend (schema/filter/store) diuji dengan Vitest.
- **Continuous Test Gate:** Setiap fase fitur yang selesai harus lulus unit test modul terkait di CI sebelum dianggap *done*.
- **Keamanan Kredensial:** `MIDTRANS_SERVER_KEY`, `JWT_SECRET`, dan kredensial database/object storage (`MINIO_*`) dikelola melalui file `.env` (diabaikan di `.gitignore`) dan tidak pernah terekspos ke *client bundle* Next.js.
- **Performa Katalog & UI:** Endpoint `GET /api/v1/products` dan `GET /api/v1/categories` yang terkena *cache hit* Redis merespons di bawah `50ms` di lingkungan lokal, sementara animasi **Motion Primitives** tetap menjaga *frame rate* mulus tanpa membebani *initial bundle* dan mengikuti acuan **AntiSlopUI** agar UI tetap bersih serta tidak berlebihan.
- **Kemudahan Onboarding:** Seluruh stack lokal dapat dinyalakan dari nol hanya dengan menyalin `.env.example` ke `.env` dan menjalankan `docker compose up -d`.
- **Kesiapan produksi (Fase 26 dan 35):** Swagger tertutup di production, sesi memakai cookie `HttpOnly` plus CSRF, ada backup Postgres dan Silo, serta `/readyz` dan metrik internal untuk pemantauan.
- **Di luar Fase 20–35:** API kurir berbayar, mesin rekomendasi, aplikasi mobile, dan hapus produk permanen.