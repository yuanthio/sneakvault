# AI Coding Rules — SneakVault
## Pedoman Wajib AI untuk Pengembangan, Refactoring & Review Kode

Dokumen ini adalah **aturan operasional wajib** bagi AI (*code assistant / coding agent*) setiap kali membantu mengembangkan, mengubah, menganalisis, atau mengulas kode pada repositori monorepo **SneakVault** (`frontend/` Next.js + TypeScript, `backend/` Golang + Gin Clean Modular, Docker Compose, Redis, PostgreSQL, object storage S3-compatible via **Silo** / service Compose `silo` + env `MINIO_*` / SDK `minio-go`, Midtrans Sandbox, dan GitHub Actions).

Dokumen acuan (baca dalam urutan ini sebelum mengubah kode):

1. `docs/prd.md` — sumber kebenaran fitur, skema, dan endpoint
2. `docs/roadmap.md` — fase, subfase, dan checklist
3. `docs/ai_coding_rules.md` — aturan kerja dan kualitas (dokumen ini)

---

## 1. Prioritas Utama & Etika Kerja AI

1. **Patuhi `docs/prd.md` Sebagai Sumber Kebenaran:** Jangan mengubah arah fitur, nama modul, alur transaksi stok ukuran, maupun integrasi Midtrans Sandbox secara sepihak. Jika implementasi menuntut perubahan spesifikasi, sesuaikan `docs/prd.md` hanya bila pengguna meminta atau fase yang dikerjakan memang mengubah kontrak produk.
2. **Perubahan Minimal, Terarah & Tepat Sasaran:** Fokus hanya pada bagian yang diminta atau terdampak langsung. Jangan melakukan *rewrite* massal pada kode yang sudah berjalan baik jika tidak diminta.
3. **100% Gratis, Open-Source & Self-Hosted:** Jangan menambahkan *dependency*, layanan SaaS berbayar, atau SDK komersial yang bertentangan dengan prinsip stack gratis/lokal di `docs/prd.md`.
4. **Kejujuran Teknis:** Jangan mengarang nama *package*, versi API, *method*, atau status pengujian yang belum dijalankan/diverifikasi. Jika ada asumsi atau ketidakpastian, nyatakan secara eksplisit.
5. **Jaga Kelengkapan Output:** Saat menghasilkan file konfigurasi, migrasi, atau kode sumber, tulis kode yang utuh dan siap pakai—hindari placeholder malas seperti `// TODO: implement logic here` pada bagian inti yang diminta.
6. **Kerjakan Scope yang Diminta:** Jika pengguna meminta satu fase atau subfase (misalnya **9A**), selesaikan hanya itu. Jangan lanjut ke subfase berikutnya tanpa permintaan baru.

---

## 2. Alur Kerja AI

1. **Baca dulu, baru ubah.** Pahami PRD, checklist roadmap fase terkait, dan aturan ini. Jangan mulai dari tebakan.
2. **Ikuti pemisahan backend → frontend.** Mulai Fase 9, setiap fase dikerjakan **backend dulu** (`*A`), baru **frontend** (`*B`). Jangan mulai frontend suatu fase sebelum endpoint dan unit test backend fase itu hijau, kecuali pengguna secara eksplisit meminta sebaliknya.
3. **Jangan perluas fase.** Utang fase lama (misalnya verifikasi browser Fase 8) dikerjakan hanya jika diminta. Jangan mencampur Fase 10 ke dalam pengerjaan Fase 9.
4. **Centang roadmap hanya setelah terverifikasi.** Ubah `- [ ]` menjadi `- [x]` di `docs/roadmap.md` hanya untuk tugas yang sudah dikerjakan **dan** dicek. Jangan centang verifikasi browser jika pengguna bilang akan mengecek sendiri, atau jika browser memang belum dijalankan.
5. **Jangan commit atau push** kecuali pengguna memintanya secara eksplisit.
6. **Verifikasi sesuai jenis perubahan:**
   - Backend: unit test service terkait; `go test -race` pada paket yang berubah bila memungkinkan.
   - Frontend: `tsc --noEmit`, lint, dan `npm run test`.
   - UI: verifikasi browser hanya jika pengguna meminta, atau jika aturan tugas mewajibkannya. Jika pengguna menunda cek tampilan, nyatakan itu secara terbuka.
7. **Laporkan hasil apa adanya:** apa yang berubah, tes yang benar-benar dijalankan, dan apa yang belum diverifikasi.

---

## 3. Clean Code, Modularitas & Maintainability

### 3.1 Struktur & Batas Modul
- **Ikuti Feature-Based Modularity:**
  - Di `backend/internal/modules/{catalog,member,order,payment,wishlist,notification,review}`, kelompokkan kode per modul fitur (`entity/`, `dto/`, `handler/`, `service/`, `repository/`). Modul `notification` dibuat saat Fase 12 dikerjakan. Modul `review` dibuat saat Fase 15 dikerjakan.
  - Di `frontend/src/features/{catalog,cart,auth,checkout,orders,wishlist,admin,notification,review}`, kelompokkan komponen, hook, dan logika fitur secara terisolasi; letakkan elemen umum di `components/ui/`, `components/motion/`, dan `lib/`.
- **Layout rute Next.js:**
  - Halaman toko/member memakai grup `frontend/src/app/(site)/` + `SiteHeader`.
  - Halaman pengelola memakai grup `frontend/src/app/(admin)/` + shell admin (sidebar + top bar). Jangan menempelkan navbar toko ke `/admin*`.
- **Hindari God File & God Function:** Pecah fungsi yang terlalu panjang atau memiliki banyak tanggung jawab menjadi fungsi-fungsi kecil yang kohesif dengan satu tanggung jawab utama (*Single Responsibility Principle*).
- **Hindari Duplikasi Logika (DRY Secara Bijak):** Ekstrak logika berulang yang memang identik (seperti format mata uang, validasi parameter query, atau *error mapping*), tetapi jangan memaksakan abstraksi prematur untuk dua hal yang berbeda domainnya.

### 3.2 Aturan Clean Architecture (`backend/`)
- **Dependency Rule Ketat:**
  - `entity/` berisi struct & aturan domain murni; **dilarang keras** mengimpor `gin`, `gorm`, `pgx`, `redis`, `minio`, atau `midtrans-go`.
  - `service/` hanya bergantung pada `entity/` dan *interface* kontrak (`Repository`, `CacheStore`, `PaymentGateway`, `TransactionManager`, lintas-modul interface).
  - `handler/` hanya mengurus *binding/validasi* input HTTP, memanggil `service/`, dan memformat *response* JSON standar. Jangan menaruh *business logic* atau *query* database di `handler/`.
  - `repository/` mengurus *mapping* data dan *query* persistence; jangan membocorkan detail SQL/ORM ke `service/` atau `handler/`.
- **Kontrak Lintas Modul:** Jika modul `order` membutuhkan reservasi stok dari `catalog`, pembuatan transaksi dari `payment`, atau penulisan notifikasi dari `notification`, gunakan *interface* yang didefinisikan secara eksplisit agar mudah di-*mock* pada *unit test*.

### 3.3 Keterbacaan & Kejelasan Penulisan
- **Penamaan Jelas & Semantik:** Gunakan nama variabel, fungsi, tipe, dan *file* yang deskriptif sesuai konteks domain sepatu & e-commerce (misalnya `variantID`, `shoeSize`, `availableStock`, `orderNumber`, `snapToken`). Hindari singkatan ambigu kecuali istilah standar yang umum (`id`, `url`, `http`, `dto`, `tx`, `ctx`).
- **Alur Kontrol Datar (*Early Return*):** Gunakan *guard clause* dan *early return* untuk kasus *error*/validasi agar *nesting* `if/else` tidak terlalu dalam.
- **Komentar yang Bermakna:** Tulis komentar singkat untuk menjelaskan **mengapa** sebuah keputusan dibuat (misalnya alasan *row locking* `FOR UPDATE`, *idempotency webhook*, atau *TTL cache* Redis), bukan sekadar mengulang apa yang sudah jelas terbaca dari kode.
- **Bahasa:** Kode, identifier, komentar teknis, dan pesan error API memakai **English**. Dokumen produk (`docs/*.md`) dan komunikasi ke pengguna memakai **Indonesia**, kecuali pengguna meminta bahasa lain.
- **Envelope JSON:** Pakai format yang sudah ada di `shared/response`: sukses `{ success, data, meta? }`, gagal `{ success, error: { code, message } }`. Jangan membuat bentuk response baru per modul.

### 3.4 Konvensi Repo
- **Migrasi:** file baru di `backend/migrations/` memakai pola `00000N_nama.up.sql` dan `00000N_nama.down.sql`. Jangan mengubah migrasi lama yang sudah dipakai; buat nomor berikutnya.
- **Swagger:** setiap penambahan/perubahan endpoint wajib memperbarui anotasi handler dan regenerate `backend/docs` (`swag init` dengan flag yang sudah dipakai proyek, termasuk parse dependency/internal bila diperlukan).
- **Env baru:** perbarui `.env.example` dan Compose terkait. Jangan commit `.env`.
- **Health/version:** jika fase mengubah versi API, samakan string versi health dengan fase berjalan; jangan biarkan label usang seperti fase lama.
- **Windows lokal:** di PowerShell, `curl` adalah alias `Invoke-WebRequest`. Untuk HTTP smoke check, pakai `curl.exe` atau `Invoke-RestMethod`.

---

## 4. Keamanan Wajib (Berbasis OWASP Top 10 & Praktik Aman)

AI wajib secara aktif mencegah celah keamanan pada setiap kode yang ditulis atau diubah:

1. **A01 — Broken Access Control:**
   - Selalu lindungi *endpoint* privat (`/addresses`, `/me`, `/checkout`, `/orders`, `/wishlist`, `/notifications`, `/auth/logout`) dengan *middleware* autentikasi dan verifikasi kepemilikan data (`user_id` pada order/alamat/notifikasi harus milik pengguna yang sedang *login*).
   - Endpoint `/api/v1/admin/*` wajib `JWT` + `RequireAdmin`. Jangan pernah mengandalkan pengecekan akses hanya di frontend Next.js.
   - Terapkan prinsip *least privilege* pada peran `member` vs `admin`.
2. **A02 — Cryptographic Failures & Manajemen Rahasia:**
   - *Hash password* menggunakan `bcrypt` dengan *cost* yang aman; jangan pernah menyimpan *password* dalam *plaintext* atau memakai algoritma lemah seperti MD5/SHA1 untuk *password*.
   - Simpan `MIDTRANS_SERVER_KEY`, `JWT_SECRET`, kredensial PostgreSQL, Redis, dan object storage (`MINIO_*` untuk Silo) di *environment variables* (`.env`), **jangan pernah** menuliskan *secret* di kode sumber atau mengekspos *server secret* ke *client bundle* Next.js (`NEXT_PUBLIC_` hanya untuk nilai publik seperti *Midtrans Client Key* Sandbox).
   - Validasi `signature_key` (`SHA512`) pada setiap notifikasi *webhook* Midtrans sebelum mengubah status transaksi.
3. **A03 — Injection (SQL, Command, XSS):**
   - Gunakan *parameterized query* / *prepared statement* / ORM *bind parameter*—**dilarang keras** merangkai input pengguna secara langsung ke string SQL.
   - Hindari eksekusi *shell command* dari input pengguna; jika diperlukan di skrip/tooling, hindari konkatenasi string mentah.
   - Di frontend Next.js, hindari `dangerouslySetInnerHTML` kecuali benar-benar tersanitasi; manfaatkan *escaping* bawaan React.
4. **A04 — Insecure Design & Integritas Bisnis (Anti-Overselling & Anti-Manipulasi Harga):**
   - **Jangan pernah** mempercayai harga, subtotal, atau status pembayaran yang dikirim dari *client*/frontend. Seluruh kalkulasi harga dan total order harus dihitung ulang dari data otoritatif di database backend.
   - Saat *checkout*, gunakan transaksi database + *row-level locking* (`SELECT ... FOR UPDATE`) pada varian ukuran sepatu agar stok tidak minus atau terjadi *overselling* akibat *race condition*.
   - Buat pemrosesan *webhook* Midtrans **idempoten** agar notifikasi berulang tidak memotong/mengembalikan stok dua kali atau menimpa status final secara keliru.
   - Pembatalan order `PENDING` dan pengembalian stok juga wajib atomik serta idempoten.
5. **A05 — Security Misconfiguration:**
   - Konfigurasi CORS secara ketat (hindari `AllowAllOrigins: true` dengan kredensial di lingkungan produksi/non-lokal).
   - Aktifkan *rate limiting* berbasis Redis pada *endpoint* sensitif seperti `POST /api/v1/auth/login`, `POST /api/v1/auth/register`, `POST /api/v1/auth/refresh`, dan `POST /api/v1/checkout`.
   - Nonaktifkan *debug mode* detail internal pada lingkungan non-lokal dan pastikan `.env` serta file kredensial lokal selalu masuk `.gitignore`.
6. **A06 — Vulnerable & Outdated Components:**
   - Gunakan *package* yang terawat, *pinned/reproducible* di `go.mod`/`go.sum` dan `package-lock.json`/`pnpm-lock.yaml`, serta hindari menambahkan *library* berat tanpa kebutuhan jelas.
7. **A07 — Identification & Authentication Failures:**
   - Terapkan validasi kredensial yang aman, masa berlaku token yang jelas, dan *token blacklist* di Redis saat *logout* agar token yang sudah keluar tidak bisa dipakai ulang.
   - Refresh token wajib divalidasi, ditolak jika kedaluwarsa atau sudah di-*blacklist*, lalu di-*rotate* (token lama masuk *blacklist*). Jangan menerima refresh token yang sudah dipakai ulang.
   - Access token yang kedaluwarsa tidak boleh langsung mengakhiri sesi jika refresh token masih sah.
8. **A08 — Software & Data Integrity Failures:**
   - Verifikasi keaslian payload *webhook* Midtrans dan pastikan migrasi skema database (`golang-migrate`) terstruktur serta dapat direproduksi.
9. **A09 — Security Logging & Monitoring Failures:**
   - Catat *log* terstruktur (`zerolog`) untuk kejadian penting (gagal *login*, gagal *refresh*, percobaan *checkout* gagal/stok habis, *webhook* Midtrans masuk/valid/tidak valid), tetapi **dilarang keras** mencatat *password*, *JWT token*, *refresh token*, *Server Key*, atau data sensitif penuh ke *log*.
10. **A10 — Server-Side Request Forgery (SSRF) & File Upload Safety:**
    - Jika ada pengambilan URL eksternal atau unggahan gambar produk sepatu ke object storage (Silo / API MinIO), validasi tipe MIME/ekstensi file, batasi ukuran file, dan cegah akses ke alamat internal/metadata yang tidak semestinya.

---

## 5. Aturan Domain Fase 9–14

Aturan ini mengikat saat mengerjakan akun member, operasional admin, siklus pesanan, notifikasi, dan pemulihan password. Detail checklist tetap ada di `docs/roadmap.md` dan `docs/prd.md`.

### 5.1 Akun member (Fase 9)
- Hanya **satu** alamat `is_default = true` per member.
- Edit/hapus/set default alamat wajib cek kepemilikan `user_id`.
- Jika alamat utama dihapus, tetapkan alamat tersisa tertua sebagai utama; jika tidak ada sisa, biarkan tanpa alamat utama.
- `PUT /me` hanya mengubah nama. Email tidak diubah pada fase ini.
- Ganti password wajib memverifikasi password saat ini, lalu hash bcrypt password baru.

### 5.2 Operasional admin (Fase 10)
- Filter/detail order admin, dashboard, reaktivasi produk, dan set foto utama tetap di belakang `RequireAdmin`.
- Hanya satu foto `is_primary` per produk.
- Reaktivasi produk (`is_active = true`) wajib invalidasi cache katalog Redis.

### 5.3 Siklus pesanan (Fase 11)
- Member hanya boleh membatalkan order miliknya yang berstatus `PENDING`.
- Transisi pemenuhan admin berurutan: `PAID` → `PROCESSING` → `SHIPPED` → `DELIVERED`. `tracking_number` wajib saat `SHIPPED`.
- Webhook Midtrans memetakan `deny` dan `failure` menjadi `FAILED`, lalu mengembalikan stok jika order masih `PENDING`.
- Webhook Midtrans tidak boleh menimpa status pemenuhan (`PROCESSING` / `SHIPPED` / `DELIVERED`).
- Status pemenuhan tidak mengembalikan stok. Stok hanya kembali pada pembatalan/expire/fail order yang masih menahan reservasi (`PENDING`).
- Refund Midtrans untuk order `PAID` di luar cakupan, kecuali PRD diubah.

### 5.4 Notifikasi in-app (Fase 12)
- Notifikasi hanya in-app dan tersimpan di PostgreSQL. Jangan menambah email/SMS/push berbayar.
- Member hanya boleh membaca/menandai notifikasi miliknya.
- Gagal menulis notifikasi setelah status order tersimpan **tidak boleh** membatalkan transaksi order/webhook; catat error di log tanpa secret.

### 5.5 Pemulihan password (Fase 14)
- Tautan reset dikirim lewat Gmail SMTP (`smtp.gmail.com:587`, STARTTLS) memakai App Password dari `.env`. Jangan memakai password akun Gmail.
- `SMTP_PASSWORD` dan App Password tidak boleh masuk kode, log, atau response API.
- Token reset disimpan sebagai hash, sekali pakai, dan kedaluwarsa 30 menit. Jangan log token atau tautan reset.
- Respons `forgot-password` selalu generik, baik email terdaftar maupun tidak.
- Unit test memakai mailer palsu. Jangan memanggil Gmail sungguhan di unit test.

---

## 6. Performa, Kecepatan Loading Halaman & Efisiensi Sistem

### 6.1 Performa Frontend (Next.js App Router + TypeScript)
- **Utamakan Server Components untuk Data Awal:** Render halaman katalog, kategori, dan detail produk sepatu menggunakan *Server Components* / *server fetching* yang tepat agar *first load* cepat, HTML awal informatif, dan SEO produk sepatu kuat. Batasi `'use client'` hanya pada komponen interaktif (seperti *SizePicker*, *CartDrawer*, *FilterSidebar*, form *checkout*, shell admin, dan *Motion Primitives* wrapper).
- **Optimasi Gambar & Bundle:**
  - Gunakan `next/image` dengan ukuran/rasio yang sesuai untuk foto produk dari object storage S3-compatible (Silo) agar tidak terjadi *layout shift* (CLS) maupun unduhan gambar raksasa.
  - Hindari mengimpor seluruh *icon pack* secara tidak efisien; gunakan impor terarah dari `@phosphor-icons/react`.
  - Jaga animasi **Motion Primitives** tetap ringan (utamakan properti *compositor-friendly* seperti `transform` dan `opacity`, serta hormati `prefers-reduced-motion`).
- **Cegah Re-Render & Request Berlebihan:**
  - Gunakan **TanStack Query** dengan `staleTime` dan *query key* yang terstruktur untuk *caching* serta *deduplication* request.
  - Gunakan **Zustand** dengan *selector* spesifik agar perubahan *state* keranjang tidak memicu *re-render* seluruh halaman.
- **Kualitas Visual Anti-Slop:** Ikuti acuan **Origin UI + shadcn/ui** dan **AntiSlopUI** (`frontend/docs/UI_KIT.md`)—jaga hierarki tipografi tegas, jarak antar elemen lega, kontras jelas, serta hindari dekorasi/animasi berlebihan yang mengganggu keterbacaan atau memperlambat interaksi. Shell admin harus terasa khas SneakVault, bukan dashboard generik.

### 6.2 Performa Backend (Golang + Gin), PostgreSQL & Redis
- **Hindari N+1 Query & Tarik Kolom Berlebih:** Ambil data produk beserta varian ukuran/gambar secara efisien, gunakan *pagination* pada daftar katalog/pesanan/notifikasi, dan pastikan kolom yang sering difilter/dicari (`slug`, `category_id`, `product_id`, `size`, `order_number`, `user_id`, `status`) memiliki indeks yang tepat di PostgreSQL.
- **Manfaatkan Redis Secara Tepat:** Gunakan *cache* Redis dengan `TTL` terukur untuk data baca yang sering diakses seperti kategori dan halaman katalog, serta lakukan *cache invalidation* saat data/stok berubah. Hindari menyimpan data sensitif atau *state* besar yang tidak perlu.
- **Context & Timeout:** Selalu teruskan `context.Context` (`r.Request.Context()`) ke *service*, *repository*, Redis, object storage (adapter `platform/minio` → Silo), dan panggilan Midtrans, serta pasang *timeout* agar *goroutine* dan koneksi tidak menggantung.

---

## 7. Aturan Pengujian (Testing) & Alur CI/CD Monorepo

1. **Continuous Unit Test Gate (PRD §8):** Setiap fase/subfase yang selesai wajib membawa *unit test* relevan sebelum dianggap *done*. Backend: `go test -race ./...` dengan fake/mock pada *interface* di `service/` (tanpa DB/Midtrans sungguhan untuk unit). Frontend: Vitest (`npm run test`) untuk schema Zod, filter/parser, formatter, store murni, dan helper navigasi/status.
2. **Tulis Test untuk Logika Kritis:** Perubahan pada stok ukuran, kalkulasi total order, *signature*/idempotency webhook Midtrans, refresh token, ownership alamat/order/notifikasi, cancel `PENDING`, transisi fulfillment, serta validasi form/cart wajib disertai unit test (dan integration/concurrency bila fase itu mensyaratkannya).
3. **Definition of Done subfase:**
   - **Backend (`*A`):** endpoint sesuai PRD, migrasi jika perlu, Swagger terbarui, unit test happy path + minimal 1 failure path, tes terkait hijau.
   - **Frontend (`*B`):** UI sesuai PRD/roadmap, helper/schema teruji Vitest, `tsc` + lint + `npm run test` hijau. Browser dicek jika diminta; jika ditunda, checklist browser di roadmap tetap kosong.
4. **Patuhi Path Filtering & Pipeline GitHub Actions:** Perubahan di `backend/` lulus `golangci-lint`, `go test -race ./...`, dan `docker build`; perubahan di `frontend/` lulus `lint`, `tsc --noEmit`, `npm run test`, `next build`, dan `docker build`.
5. **Jaga Kompatibilitas Docker Compose:** Jika menambah *environment variable* baru, perbarui `.env.example` dan konfigurasi `docker-compose.yml` agar lingkungan lokal tetap dapat dijalankan dari awal tanpa kendala.
6. **Jangan klaim lulus** untuk perintah yang belum dijalankan atau yang gagal.

---

## 8. Checklist Mandiri AI Sebelum Menyelesaikan Respons

Sebelum menyerahkan kode atau perubahan ke pengguna, AI wajib memeriksa poin-poin berikut:
- [ ] Apakah scope sesuai fase/subfase yang diminta, tanpa melebar ke fase lain?
- [ ] Apakah kode sudah mengikuti struktur modul (`backend/internal/modules/*` dan `frontend/src/features/*`) serta aturan dependensi Clean Architecture?
- [ ] Apakah fungsi dan variabel mudah dibaca, tidak bertele-tele, dan tidak menyisakan *dead code* atau *import* yang tidak terpakai?
- [ ] Apakah celah keamanan OWASP (akses data milik user lain, SQL injection, validasi harga di backend, *race condition* stok ukuran, verifikasi *signature* & *idempotency* Midtrans, refresh token, eksposur *secret*) sudah dicegah?
- [ ] Apakah aturan domain fase terkait (alamat utama, fulfillment, notifikasi) sudah dipatuhi?
- [ ] Apakah *loading* halaman, *caching* Redis, *query* database, *image* (`next/image`), dan animasi/UI sudah memperhatikan performa serta pedoman AntiSlopUI?
- [ ] Apakah migrasi, Swagger, `.env.example`, dan tes relevan sudah ikut jika kontraknya berubah?
- [ ] Apakah tes yang diklaim benar-benar sudah dijalankan dan hasilnya dilaporkan jujur?
- [ ] Apakah checklist `docs/roadmap.md` hanya dicentang untuk tugas yang sudah diverifikasi?
- [ ] Apakah perubahan tetap selaras dengan `docs/prd.md` dan lingkungan lokal Docker Compose?
