# AI Coding Rules — SneakVault
## Pedoman Wajib AI untuk Pengembangan, Refactoring & Review Kode

Dokumen ini adalah **aturan operasional wajib** bagi AI (*code assistant / coding agent*) setiap kali membantu mengembangkan, mengubah, menganalisis, atau mengulas kode pada repositori monorepo **SneakVault** (`frontend/` Next.js + TypeScript, `backend/` Golang + Gin Clean Modular, Docker Compose, Redis, PostgreSQL, object storage S3-compatible via **Silo** / service Compose `silo` + env `MINIO_*` / SDK `minio-go`, Midtrans Sandbox, dan GitHub Actions).

---

## 1. Prioritas Utama & Etika Kerja AI

1. **Patuhi `PRD.md` Sebagai Sumber Kebenaran:** Jangan mengubah arah fitur, nama modul, alur transaksi stok ukuran, maupun integrasi Midtrans Sandbox secara sepihak tanpa menyesuaikan dengan spesifikasi di `PRD.md`.
2. **Perubahan Minimal, Terarah & Tepat Sasaran:** Fokus hanya pada bagian yang diminta atau terdampak langsung. Jangan melakukan *rewrite* massal pada kode yang sudah berjalan baik jika tidak diminta.
3. **100% Gratis, Open-Source & Self-Hosted:** Jangan menambahkan *dependency*, layanan SaaS berbayar, atau SDK komersial yang bertentangan dengan prinsip stack gratis/lokal di `PRD.md`.
4. **Kejujuran Teknis:** Jangan mengarang nama *package*, versi API, *method*, atau status pengujian yang belum dijalankan/diverifikasi. Jika ada asumsi atau ketidakpastian, nyatakan secara eksplisit.
5. **Jaga Kelengkapan Output:** Saat menghasilkan file konfigurasi, migrasi, atau kode sumber, tulis kode yang utuh dan siap pakai—hindari placeholder malas seperti `// TODO: implement logic here` pada bagian inti yang diminta.

---

## 2. Clean Code, Modularitas & Maintainability

### 2.1 Struktur & Batas Modul
- **Ikuti Feature-Based Modularity:**
  - Di `backend/internal/modules/{catalog,member,order,payment}`, kelompokkan kode per modul fitur (`entity/`, `dto/`, `handler/`, `service/`, `repository/`).
  - Di `frontend/src/features/{catalog,cart,auth,checkout}`, kelompokkan komponen, hook, dan logika fitur secara terisolasi; letakkan elemen umum di `components/ui/`, `components/motion/`, dan `lib/`.
- **Hindari God File & God Function:** Pecah fungsi yang terlalu panjang atau memiliki banyak tanggung jawab menjadi fungsi-fungsi kecil yang kohesif dengan satu tanggung jawab utama (*Single Responsibility Principle*).
- **Hindari Duplikasi Logika (DRY Secara Bijak):** Ekstrak logika berulang yang memang identik (seperti format mata uang, validasi parameter query, atau *error mapping*), tetapi jangan memaksakan abstraksi prematur untuk dua hal yang berbeda domainnya.

### 2.2 Aturan Clean Architecture (`backend/`)
- **Dependency Rule Ketat:**
  - `entity/` berisi struct & aturan domain murni; **dilarang keras** mengimpor `gin`, `gorm`, `pgx`, `redis`, `minio`, atau `midtrans-go`.
  - `service/` hanya bergantung pada `entity/` dan *interface* kontrak (`Repository`, `CacheStore`, `PaymentGateway`, `TransactionManager`, lintas-modul interface).
  - `handler/` hanya mengurus *binding/validasi* input HTTP, memanggil `service/`, dan memformat *response* JSON standar. Jangan menaruh *business logic* atau *query* database di `handler/`.
  - `repository/` mengurus *mapping* data dan *query* persistence; jangan membocorkan detail SQL/ORM ke `service/` atau `handler/`.
- **Kontrak Lintas Modul:** Jika modul `order` membutuhkan reservasi stok dari `catalog` atau pembuatan transaksi dari `payment`, gunakan *interface* yang didefinisikan secara eksplisit agar mudah di-*mock* pada *unit test*.

### 2.3 Keterbacaan & Kejelasan Penulisan
- **Penamaan Jelas & Semantik:** Gunakan nama variabel, fungsi, tipe, dan *file* yang deskriptif sesuai konteks domain sepatu & e-commerce (misalnya `variantID`, `shoeSize`, `availableStock`, `orderNumber`, `snapToken`). Hindari singkatan ambigu kecuali istilah standar yang umum (`id`, `url`, `http`, `dto`, `tx`, `ctx`).
- **Alur Kontrol Datar (*Early Return*):** Gunakan *guard clause* dan *early return* untuk kasus *error*/validasi agar *nesting* `if/else` tidak terlalu dalam.
- **Komentar yang Bermakna:** Tulis komentar singkat untuk menjelaskan **mengapa** sebuah keputusan dibuat (misalnya alasan *row locking* `FOR UPDATE`, *idempotency webhook*, atau *TTL cache* Redis), bukan sekadar mengulang apa yang sudah jelas terbaca dari kode.
- **Bahasa & Konsistensi:** Jaga konsistensi bahasa (Indonesian/English sesuai konvensi kode & dokumentasi proyek) serta format *error* dan *response* JSON yang seragam di seluruh *endpoint*.

---

## 3. Keamanan Wajib (Berbasis OWASP Top 10 & Praktik Aman)

AI wajib secara aktif mencegah celah keamanan pada setiap kode yang ditulis atau diubah:

1. **A01 — Broken Access Control:**
   - Selalu lindungi *endpoint* privat (`/addresses`, `/checkout`, `/orders`, `/auth/logout`) dengan *middleware* autentikasi dan verifikasi kepemilikan data (`user_id` pada order/alamat harus milik pengguna yang sedang *login*).
   - Terapkan prinsip *least privilege* pada peran `member` vs `admin` dan jangan pernah mengandalkan pengecekan akses hanya di frontend Next.js.
2. **A02 — Cryptographic Failures & Manajemen Rahasia:**
   - *Hash password* menggunakan `bcrypt` dengan *cost* yang aman; jangan pernah menyimpan *password* dalam *plaintext* atau memakai algoritma lemah seperti MD5/SHA1 untuk *password*.
   - Simpan `MIDTRANS_SERVER_KEY`, `JWT_SECRET`, kredensial PostgreSQL, Redis, dan object storage (`MINIO_*` untuk Silo) di *environment variables* (`.env`), **jangan pernah** menuliskan *secret* di kode sumber atau mengekspos *server secret* ke *client bundle* Next.js (`NEXT_PUBLIC_` hanya untuk nilai publik seperti *Midtrans Client Key* Sandbox).
   - Validasi `signature_key` (`SHA512`) pada setiap notifikasi *webhook* Midtrans sebelum mengubah status transaksi.
3. **A03 — Injection (SQL, Command, XSS):**
   - Gunakan *parameterized query* / *prepared statement* / ORM *bind parameter*—**dilarang keras** merangkai input pengguna secara langsung ke string SQL.
   - Hindari eksekusi *shell command* dari input pengguna; jika diperlukan di skrip/tooling, hindari konkatenasi string mentah.
   - Di frontend Next.js, hindari `dangerouslySetInnerHTML` kecuali benar-benar ter sanitasi; manfaatkan *escaping* bawaan React.
4. **A04 — Insecure Design & Integritas Bisnis (Anti-Overselling & Anti-Manipulasi Harga):**
   - **Jangan pernah** mempercayai harga, subtotal, atau status pembayaran yang dikirim dari *client*/frontend. Seluruh kalkulasi harga dan total order harus dihitung ulang dari data otoritatif di database backend.
   - Saat *checkout*, gunakan transaksi database + *row-level locking* (`SELECT ... FOR UPDATE`) pada varian ukuran sepatu agar stok tidak minus atau terjadi *overselling* akibat *race condition*.
   - Buat pemrosesan *webhook* Midtrans **idempoten** agar notifikasi berulang tidak memotong/mengembalikan stok dua kali atau menimpa status final secara keliru.
5. **A05 — Security Misconfiguration:**
   - Konfigurasi CORS secara ketat (hindari `AllowAllOrigins: true` dengan kredensial di lingkungan produksi/non-lokal).
   - Aktifkan *rate limiting* berbasis Redis pada *endpoint* sensitif seperti `POST /api/v1/auth/login`, `POST /api/v1/auth/register`, dan `POST /api/v1/checkout`.
   - Nonaktifkan *debug mode* detail internal pada lingkungan non-lokal dan pastikan `.env` serta file kredensial lokal selalu masuk `.gitignore`.
6. **A06 — Vulnerable & Outdated Components:**
   - Gunakan *package* yang terawat, *pinned/reproducible* di `go.mod`/`go.sum` dan `package-lock.json`/`pnpm-lock.yaml`, serta hindari menambahkan *library* berat tanpa kebutuhan jelas.
7. **A07 — Identification & Authentication Failures:**
   - Terapkan validasi kredensial yang aman, masa berlaku token yang jelas, dan *token blacklist* di Redis saat *logout* agar token yang sudah keluar tidak bisa dipakai ulang.
8. **A08 — Software & Data Integrity Failures:**
   - Verifikasi keaslian payload *webhook* Midtrans dan pastikan migrasi skema database (`golang-migrate`) terstruktur serta dapat direproduksi.
9. **A09 — Security Logging & Monitoring Failures:**
   - Catat *log* terstruktur (`zerolog`) untuk kejadian penting (gagal *login*, percobaan *checkout* gagal/stok habis, *webhook* Midtrans masuk/valid/tidak valid), tetapi **dilarang keras** mencatat *password*, *JWT token*, *Server Key*, atau data sensitif penuh ke *log*.
10. **A10 — Server-Side Request Forgery (SSRF) & File Upload Safety:**
    - Jika ada pengambilan URL eksternal atau unggahan gambar produk sepatu ke object storage (Silo / API MinIO), validasi tipe MIME/ekstensi file, batasi ukuran file, dan cegah akses ke alamat internal/metadata yang tidak semestinya.

---

## 4. Performa, Kecepatan Loading Halaman & Efisiensi Sistem

### 4.1 Performa Frontend (Next.js App Router + TypeScript)
- **Utamakan Server Components untuk Data Awal:** Render halaman katalog, kategori, dan detail produk sepatu menggunakan *Server Components* / *server fetching* yang tepat agar *first load* cepat, HTML awal informatif, dan SEO produk sepatu kuat. Batasi `'use client'` hanya pada komponen interaktif (seperti *SizePicker*, *CartDrawer*, *FilterSidebar*, form *checkout*, dan *Motion Primitives* wrapper).
- **Optimasi Gambar & Bundle:**
  - Gunakan `next/image` dengan ukuran/rasio yang sesuai untuk foto produk dari object storage S3-compatible (Silo) agar tidak terjadi *layout shift* (CLS) maupun unduhan gambar raksasa.
  - Hindari mengimpor seluruh *icon pack* secara tidak efisien; gunakan impor terarah dari `@phosphor-icons/react`.
  - Jaga animasi **Motion Primitives** tetap ringan (utamakan properti *compositor-friendly* seperti `transform` dan `opacity`, serta hormati `prefers-reduced-motion`).
- **Cegah Re-Render & Request Berlebihan:**
  - Gunakan **TanStack Query** dengan `staleTime` dan *query key* yang terstruktur untuk *caching* serta *deduplication* request.
  - Gunakan **Zustand** dengan *selector* spesifik agar perubahan *state* keranjang tidak memicu *re-render* seluruh halaman.
- **Kualitas Visual Anti-Slop:** Ikuti acuan **Origin UI + shadcn/ui** dan **AntiSlopUI**—jaga hierarki tipografi tegas, jarak antar elemen lega, kontras jelas, serta hindari dekorasi/animasi berlebihan yang mengganggu keterbacaan atau memperlambat interaksi.

### 4.2 Performa Backend (Golang + Gin), PostgreSQL & Redis
- **Hindari N+1 Query & Tarik Kolom Berlebih:** Ambil data produk beserta varian ukuran/gambar secara efisien, gunakan *pagination* pada daftar katalog/pesanan, dan pastikan kolom yang sering difilter/dicari (`slug`, `category_id`, `product_id`, `size`, `order_number`, `user_id`) memiliki indeks yang tepat di PostgreSQL.
- **Manfaatkan Redis Secara Tepat:** Gunakan *cache* Redis dengan `TTL` terukur untuk data baca yang sering diakses seperti kategori dan halaman katalog, serta lakukan *cache invalidation* saat data/stok berubah. Hindari menyimpan data sensitif atau *state* besar yang tidak perlu.
- **Context & Timeout:** Selalu teruskan `context.Context` (`r.Request.Context()`) ke *service*, *repository*, Redis, object storage (adapter `platform/minio` → Silo), dan panggilan Midtrans, serta pasang *timeout* agar *goroutine* dan koneksi tidak menggantung.

---

## 5. Aturan Pengujian (Testing) & Alur CI/CD Monorepo

1. **Continuous Unit Test Gate (PRD §8):** Setiap fase/modul yang selesai wajib membawa *unit test* relevan sebelum dianggap *done*. Backend: `go test -race ./...` dengan fake/mock pada *interface* di `service/` (tanpa DB/Midtrans sungguhan untuk unit). Frontend: Vitest (`npm run test`) untuk schema Zod, filter/parser, formatter, dan store murni.
2. **Tulis Test untuk Logika Kritis:** Perubahan pada stok ukuran, kalkulasi total order, *signature*/idempotency webhook Midtrans, serta validasi form/cart wajib disertai unit test (dan integration/concurrency di Fase 6).
3. **Patuhi Path Filtering & Pipeline GitHub Actions:** Perubahan di `backend/` lulus `golangci-lint`, `go test -race ./...`, dan `docker build`; perubahan di `frontend/` lulus `lint`, `tsc --noEmit`, `npm run test`, `next build`, dan `docker build`.
4. **Jaga Kompatibilitas Docker Compose:** Jika menambah *environment variable* baru, perbarui `.env.example` dan konfigurasi `docker-compose.yml` agar lingkungan lokal tetap dapat dijalankan dari awal tanpa kendala.

---

## 6. Checklist Mandiri AI Sebelum Menyelesaikan Respons

Sebelum menyerahkan kode atau perubahan ke pengguna, AI wajib memeriksa poin-poin berikut:
- [ ] Apakah kode sudah mengikuti struktur modul (`backend/internal/modules/*` dan `frontend/src/features/*`) serta aturan dependensi Clean Architecture?
- [ ] Apakah fungsi dan variabel mudah dibaca, tidak bertele-tele, dan tidak menyisakan *dead code* atau *import* yang tidak terpakai?
- [ ] Apakah celah keamanan OWASP (akses data milik user lain, SQL injection, validasi harga di backend, *race condition* stok ukuran, verifikasi *signature* & *idempotency* Midtrans, eksposur *secret*) sudah dicegah?
- [ ] Apakah *loading* halaman, *caching* Redis, *query* database, *image* (`next/image`), dan animasi/UI sudah memperhatikan performa serta pedoman AntiSlopUI?
- [ ] Apakah perubahan tetap selaras dengan `PRD.md` dan lingkungan lokal Docker Compose?
````

Dokumen `AI_CODING_RULES.md` sudah siap kamu simpan di root repositori monorepo berdampingan dengan `PRD.md`. Jika sewaktu-waktu ada konvensi tim tambahan (misalnya gaya penulisan commit atau preferensi *library* tertentu), aturan ini bisa langsung disesuaikan.