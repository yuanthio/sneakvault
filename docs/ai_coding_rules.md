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
2. **Hormati Penanda Fase di PRD:** Aturan yang ditandai “Mulai Fase N”, “(Fase N)”, atau berada di bagian khusus Fase N (misalnya PRD §4.14–§4.29) baru berlaku saat fase itu dikerjakan. Hal yang sama berlaku untuk kolom, tabel, dan endpoint bertanda fase di PRD §5–§6. Sebelum fase itu tiba, pertahankan perilaku lama dan jangan menyiapkan skema, endpoint, atau UI-nya lebih dulu.
3. **Tanyakan Keputusan Bisnis yang Belum Diatur:** Jika PRD belum mengatur keputusan yang menyentuh uang, stok, atau hak akses (misalnya nominal refund atau pemakaian kupon oleh tamu), tanyakan kepada pengguna sebelum implementasi. Setelah disepakati, catat keputusannya di `docs/prd.md`.
4. **Perubahan Minimal, Terarah & Tepat Sasaran:** Fokus hanya pada bagian yang diminta atau terdampak langsung. Jangan melakukan *rewrite* massal pada kode yang sudah berjalan baik jika tidak diminta.
5. **100% Gratis, Open-Source & Self-Hosted:** Jangan menambahkan *dependency*, layanan SaaS berbayar, atau SDK komersial yang bertentangan dengan prinsip stack gratis/lokal di `docs/prd.md`. Midtrans Sandbox dan Gmail SMTP yang sudah ditetapkan PRD tetap dipakai.
6. **Kejujuran Teknis:** Jangan mengarang nama *package*, versi API, *method*, atau status pengujian yang belum dijalankan/diverifikasi. Jika ada asumsi atau ketidakpastian, nyatakan secara eksplisit.
7. **Jaga Kelengkapan Output:** Saat menghasilkan file konfigurasi, migrasi, atau kode sumber, tulis kode yang utuh dan siap pakai—hindari placeholder malas seperti `// TODO: implement logic here` pada bagian inti yang diminta.
8. **Kerjakan Scope yang Diminta:** Jika pengguna meminta satu fase atau subfase (misalnya **20A**), selesaikan hanya itu. Jangan lanjut ke subfase berikutnya tanpa permintaan baru.

---

## 2. Alur Kerja AI

1. **Baca dulu, baru ubah.** Pahami PRD, checklist roadmap fase terkait, dan aturan ini. Jangan mulai dari tebakan.
2. **Ikuti pemisahan backend → frontend.** Mulai Fase 9, setiap fase dikerjakan **backend dulu** (`*A`), baru **frontend** (`*B`). Jangan mulai frontend suatu fase sebelum endpoint dan unit test backend fase itu hijau, kecuali pengguna secara eksplisit meminta sebaliknya. Fase 20–35 masing-masing hanya punya `A` dan `B`. Fase 34 opsional, jadi Fase 35 boleh dimulai setelah 33B jika pengguna memilih melewatinya.
3. **Jangan perluas fase.** Utang fase lama dikerjakan hanya jika diminta. Jangan mencampur Fase 21 ke dalam pengerjaan Fase 20. Jika perubahan fase berjalan memengaruhi fitur lama (misalnya status order baru terhadap laporan), sesuaikan bagian yang terdampak itu.
4. **Jaga aplikasi tetap jalan di antara `A` dan `B`.** Utamakan perubahan API yang kompatibel dengan frontend yang ada. Jika kontrak lama harus diputus (misalnya pemindahan sesi ke cookie di Fase 26), beri tahu pengguna sebelum melakukannya.
5. **Centang roadmap hanya setelah terverifikasi.** Ubah `- [ ]` menjadi `- [x]` di `docs/roadmap.md` hanya untuk tugas yang sudah dikerjakan **dan** dicek. Jangan centang verifikasi browser jika pengguna bilang akan mengecek sendiri, atau jika browser memang belum dijalankan.
6. **Jangan commit atau push** kecuali pengguna memintanya secara eksplisit.
7. **Jangan menulis rencana ke dokumen sebelum diminta.** Jika pengguna hanya meminta penjelasan atau usulan fase, sampaikan di chat. Tambahkan rencana itu ke `docs/prd.md` dan `docs/roadmap.md` setelah pengguna menyetujuinya.
8. **Verifikasi sesuai jenis perubahan:**
   - Backend: unit test service terkait; `go test -race` pada paket yang berubah bila memungkinkan. Jika query SQL atau migrasi berubah, jalankan juga tes integrasi terkait.
   - Frontend: `tsc --noEmit`, lint, dan `npm run test`. Jalankan `next build` jika checklist memintanya atau jika konfigurasi, dependency, maupun rute berubah.
   - UI: verifikasi browser hanya jika pengguna meminta, atau jika aturan tugas mewajibkannya. Jika pengguna menunda cek tampilan, nyatakan itu secara terbuka.
9. **Laporkan hasil apa adanya:** apa yang berubah, tes yang benar-benar dijalankan, dan apa yang belum diverifikasi.

---

## 3. Clean Code, Modularitas & Maintainability

### 3.1 Struktur & Batas Modul
- **Ikuti Feature-Based Modularity:**
  - Di `backend/internal/modules/{catalog,member,order,payment,wishlist,notification,review,coupon}`, kelompokkan kode per modul fitur (`entity/`, `dto/`, `handler/`, `service/`, `repository/`).
  - Fitur Fase 20–35 ditempatkan di modul yang sudah ada: retur di `order`, daftar tunggu dan gudang di `catalog`, staff dan ganti email di `member`, jejak admin di `order`. Modul baru hanya dibuat jika batas konteksnya memang berbeda, lalu dicatat di PRD §7.1.
  - Adapter infrastruktur berada di `backend/internal/platform/{config,postgres,redis,minio,midtrans,mail}`. Pengiriman email baru memperluas `platform/mail`.
  - Di `frontend/src/features/{catalog,cart,auth,checkout,orders,wishlist,admin,notification,review}`, kelompokkan komponen, hook, dan logika fitur secara terisolasi; letakkan elemen umum di `components/ui/`, `components/motion/`, dan `lib/`. Fitur frontend baru boleh dibuat jika domainnya belum punya tempat.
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
- **Kontrak Lintas Modul:** Jika modul `order` membutuhkan reservasi stok dari `catalog`, pembuatan transaksi atau refund dari `payment`, validasi kupon dari `coupon`, penulisan notifikasi dari `notification`, atau pengiriman email dari `platform/mail`, gunakan *interface* yang didefinisikan secara eksplisit agar mudah di-*mock* pada *unit test*.

### 3.3 Keterbacaan & Kejelasan Penulisan
- **Penamaan Jelas & Semantik:** Gunakan nama variabel, fungsi, tipe, dan *file* yang deskriptif sesuai konteks domain sepatu & e-commerce (misalnya `variantID`, `shoeSize`, `availableStock`, `orderNumber`, `snapToken`). Hindari singkatan ambigu kecuali istilah standar yang umum (`id`, `url`, `http`, `dto`, `tx`, `ctx`).
- **Alur Kontrol Datar (*Early Return*):** Gunakan *guard clause* dan *early return* untuk kasus *error*/validasi agar *nesting* `if/else` tidak terlalu dalam.
- **Komentar yang Bermakna:** Tulis komentar singkat untuk menjelaskan **mengapa** sebuah keputusan dibuat (misalnya alasan *row locking* `FOR UPDATE`, *idempotency webhook*, atau *TTL cache* Redis), bukan sekadar mengulang apa yang sudah jelas terbaca dari kode.
- **Bahasa:** Kode, identifier, komentar teknis, dan pesan error API memakai **English**. Dokumen produk (`docs/*.md`) dan komunikasi ke pengguna memakai **Indonesia**, kecuali pengguna meminta bahasa lain.
- **Bahasa UI:** Sampai Fase 24, teks UI dan email tetap **English**. Mulai Fase 25, teks etalase, akun member, notifikasi, dan email memakai **Indonesia**, sedangkan panel admin tetap **English**. Frontend memetakan error lewat `error.code` yang stabil; jangan menerjemahkan `code` atau mencocokkan isi `message`.
- **Envelope JSON:** Pakai format yang sudah ada di `shared/response`: sukses `{ success, data, meta? }`, gagal `{ success, error: { code, message } }`. Jangan membuat bentuk response baru per modul. Unduhan file seperti CSV laporan boleh memakai respons file, tetapi error-nya tetap memakai envelope ini.

### 3.4 Konvensi Repo
- **Migrasi:** file baru di `backend/migrations/` memakai pola `0000NN_nama.up.sql` dan `0000NN_nama.down.sql`. Jangan mengubah migrasi lama yang sudah dipakai; buat nomor berikutnya. Isi data lama dengan nilai default atau backfill yang aman, dan pastikan constraint `CHECK` (status order, role, tipe notifikasi) ikut diperluas saat nilainya bertambah.
- **Swagger:** setiap penambahan/perubahan endpoint wajib memperbarui anotasi handler dan regenerate `backend/docs` (`swag init` dengan flag yang sudah dipakai proyek, termasuk parse dependency/internal bila diperlukan). Kewajiban ini tetap berlaku setelah rute Swagger ditutup di production pada Fase 26.
- **Env baru:** perbarui `.env.example`, `docker-compose.yml`, dan `deploy/docker-compose.prod.yml` bila relevan. Nilai `NEXT_PUBLIC_*` ditanam saat build, jadi perbarui juga build args di `frontend/Dockerfile` dan workflow CI/CD. Jangan commit `.env`.
- **Health/version:** jika fase mengubah versi API, samakan string versi health dan `@version` Swagger di `backend/cmd/api/main.go` dengan fase berjalan; jangan biarkan label usang seperti fase lama.
- **Windows lokal:** di PowerShell, `curl` adalah alias `Invoke-WebRequest`. Untuk HTTP smoke check, pakai `curl.exe` atau `Invoke-RestMethod`.

---

## 4. Keamanan Wajib (Berbasis OWASP Top 10 & Praktik Aman)

AI wajib secara aktif mencegah celah keamanan pada setiap kode yang ditulis atau diubah:

1. **A01 — Broken Access Control:**
   - Selalu lindungi *endpoint* privat (`/addresses`, `/me`, `/checkout`, `/orders`, `/wishlist`, `/notifications`, `/reviews`, `/auth/logout`, dan `/waitlist` mulai Fase 30) dengan *middleware* autentikasi dan verifikasi kepemilikan data (`user_id` pada order/alamat/notifikasi/ulasan/retur/daftar tunggu harus milik pengguna yang sedang *login*).
   - Mulai Fase 24, checkout dan quote boleh dibuka untuk tamu sesuai §5.13. Pengecualian ini tidak berlaku untuk endpoint privat lain.
   - Endpoint `/api/v1/admin/*` wajib `JWT` + `RequireAdmin`. Jangan pernah mengandalkan pengecekan akses hanya di frontend Next.js.
   - Terapkan prinsip *least privilege* pada peran `member` vs `admin`. Mulai Fase 32, endpoint admin memakai pemeriksaan izin per aksi sesuai §5.18, dan endpoint tanpa izin eksplisit tetap khusus `admin`.
2. **A02 — Cryptographic Failures & Manajemen Rahasia:**
   - *Hash password* menggunakan `bcrypt` dengan *cost* yang aman; jangan pernah menyimpan *password* dalam *plaintext* atau memakai algoritma lemah seperti MD5/SHA1 untuk *password*.
   - Simpan `MIDTRANS_SERVER_KEY`, `JWT_SECRET`, kredensial PostgreSQL, Redis, dan object storage (`MINIO_*` untuk Silo) di *environment variables* (`.env`), **jangan pernah** menuliskan *secret* di kode sumber atau mengekspos *server secret* ke *client bundle* Next.js (`NEXT_PUBLIC_` hanya untuk nilai publik seperti *Midtrans Client Key* Sandbox).
   - Validasi `signature_key` (`SHA512`) pada setiap notifikasi *webhook* Midtrans sebelum mengubah status transaksi.
   - Token untuk tautan email (reset password, status order tamu, ganti email) dibuat dengan `crypto/rand`, disimpan sebagai hash, punya masa berlaku, dan tidak dikembalikan di respons API.
3. **A03 — Injection (SQL, Command, XSS):**
   - Gunakan *parameterized query* / *prepared statement* / ORM *bind parameter*—**dilarang keras** merangkai input pengguna secara langsung ke string SQL.
   - Hindari eksekusi *shell command* dari input pengguna; jika diperlukan di skrip/tooling, hindari konkatenasi string mentah.
   - Escape karakter wildcard `LIKE` pada pencarian dan batasi panjang kata kunci. Kolom urutan hanya boleh berasal dari daftar yang diizinkan.
   - Di frontend Next.js, hindari `dangerouslySetInnerHTML` kecuali benar-benar tersanitasi; manfaatkan *escaping* bawaan React.
   - Tolak karakter baris baru pada header email dan escape data pengguna di isi email HTML.
   - Netralkan sel CSV yang diawali `=`, `+`, `-`, `@`, tab, atau carriage return agar tidak dijalankan sebagai formula.
4. **A04 — Insecure Design & Integritas Bisnis (Anti-Overselling & Anti-Manipulasi Harga):**
   - **Jangan pernah** mempercayai harga, subtotal, ongkir, diskon, nominal refund, atau status pembayaran yang dikirim dari *client*/frontend. Seluruh kalkulasi harga dan total order harus dihitung ulang dari data otoritatif di database backend.
   - Saat *checkout*, gunakan transaksi database + *row-level locking* (`SELECT ... FOR UPDATE`) pada varian ukuran sepatu agar stok tidak minus atau terjadi *overselling* akibat *race condition*. Aturan yang sama berlaku untuk kuota kupon, tukar ukuran, batas order tamu, dan pemindahan stok. Kunci beberapa baris dalam urutan tetap agar tidak terjadi deadlock.
   - Buat pemrosesan *webhook* Midtrans **idempoten** agar notifikasi berulang tidak memotong/mengembalikan stok dua kali atau menimpa status final secara keliru.
   - Pembatalan order `PENDING` dan pengembalian stok juga wajib atomik serta idempoten. Begitu pula rekonsiliasi, penerimaan barang retur, dan refund.
   - Setiap status order baru wajib diperiksa dampaknya pada webhook, rekonsiliasi, dashboard, laporan, notifikasi, email, ulasan, dan filter di frontend.
5. **A05 — Security Misconfiguration:**
   - Konfigurasi CORS secara ketat (hindari `AllowAllOrigins: true` dengan kredensial di lingkungan produksi/non-lokal).
   - Aktifkan *rate limiting* berbasis Redis pada *endpoint* sensitif seperti `POST /api/v1/auth/login`, `POST /api/v1/auth/register`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/forgot-password`, `POST /api/v1/auth/reset-password`, dan `POST /api/v1/checkout`. Endpoint baru yang publik, mengirim email, menerima unggahan, atau mengunduh laporan juga wajib dibatasi.
   - Nonaktifkan *debug mode* detail internal pada lingkungan non-lokal dan pastikan `.env` serta file kredensial lokal selalu masuk `.gitignore`.
   - Mulai Fase 26, Swagger tidak dipasang saat `APP_ENV=production`, dan backend production menolak kredensial contoh dari `.env.example`.
6. **A06 — Vulnerable & Outdated Components:**
   - Gunakan *package* yang terawat, *pinned/reproducible* di `go.mod`/`go.sum` dan `package-lock.json`/`pnpm-lock.yaml`, serta hindari menambahkan *library* berat tanpa kebutuhan jelas.
7. **A07 — Identification & Authentication Failures:**
   - Terapkan validasi kredensial yang aman, masa berlaku token yang jelas, dan *token blacklist* di Redis saat *logout* agar token yang sudah keluar tidak bisa dipakai ulang.
   - Refresh token wajib divalidasi, ditolak jika kedaluwarsa atau sudah di-*blacklist*, lalu di-*rotate* (token lama masuk *blacklist*). Jangan menerima refresh token yang sudah dipakai ulang.
   - Access token yang kedaluwarsa tidak boleh langsung mengakhiri sesi jika refresh token masih sah.
   - Pertahankan pemeriksaan versi token akun agar sesi lama bisa dicabut, misalnya setelah reset password atau saat akun staff dinonaktifkan.
   - Mulai Fase 26, sesi disimpan di cookie `HttpOnly` dengan `SameSite` dan `Secure` (di production). Semua request yang mengubah data dan memakai cookie wajib lolos pemeriksaan CSRF. Webhook Midtrans tetap diverifikasi lewat signature dan dikecualikan dari CSRF.
8. **A08 — Software & Data Integrity Failures:**
   - Verifikasi keaslian payload *webhook* Midtrans dan pastikan migrasi skema database (`golang-migrate`) terstruktur serta dapat direproduksi.
9. **A09 — Security Logging & Monitoring Failures:**
   - Catat *log* terstruktur (`zerolog`) untuk kejadian penting (gagal *login*, gagal *refresh*, percobaan *checkout* gagal/stok habis, *webhook* Midtrans masuk/valid/tidak valid), tetapi **dilarang keras** mencatat *password*, *JWT token*, *refresh token*, *Server Key*, cookie sesi, token CSRF, `snap_token`, token atau tautan email, `SMTP_PASSWORD`, atau data sensitif penuh ke *log*, jejak admin, maupun metrik. Access log tetap memakai pola rute (`c.FullPath()`) agar token di path tidak ikut tercatat.
10. **A10 — Server-Side Request Forgery (SSRF) & File Upload Safety:**
    - Jika ada pengambilan URL eksternal atau unggahan gambar (foto produk dan, mulai Fase 31, foto ulasan) ke object storage (Silo / API MinIO), validasi tipe file dari magic bytes, batasi ukuran dan jumlah file, buat nama objek di server, dan cegah akses ke alamat internal/metadata yang tidak semestinya.
    - `images.remotePatterns` di `next.config.ts` dan proxy `/silo-assets` hanya mengizinkan host dan path yang diperlukan. Jangan memakai wildcard host.

---

## 5. Aturan Domain

Bagian ini memuat batasan yang wajib dijaga. Aturan bertanda Fase 20–35 baru berlaku saat fase itu dikerjakan. Detail fitur dan checklist tetap ada di `docs/prd.md` dan `docs/roadmap.md`.

### 5.1 Akun member (Fase 9)
- Hanya **satu** alamat `is_default = true` per member.
- Edit/hapus/set default alamat wajib cek kepemilikan `user_id`.
- Jika alamat utama dihapus, tetapkan alamat tersisa tertua sebagai utama; jika tidak ada sisa, biarkan tanpa alamat utama.
- `PUT /me` hanya mengubah nama. Email hanya boleh berubah lewat alur verifikasi Fase 28 (§5.15).
- Ganti password wajib memverifikasi password saat ini, lalu hash bcrypt password baru.

### 5.2 Operasional admin (Fase 10)
- Filter/detail order admin, dashboard, reaktivasi produk, dan set foto utama tetap di belakang `RequireAdmin`. Mulai Fase 32, akses staff mengikuti §5.18.
- Hanya satu foto `is_primary` per produk.
- Reaktivasi produk (`is_active = true`) wajib invalidasi cache katalog Redis.

### 5.3 Siklus pesanan (Fase 11)
- Member hanya boleh membatalkan order miliknya yang berstatus `PENDING`.
- Transisi pemenuhan admin berurutan: `PAID` → `PROCESSING` → `SHIPPED` → `DELIVERED`. `tracking_number` wajib saat `SHIPPED`.
- Webhook Midtrans memetakan `deny` dan `failure` menjadi `FAILED`, lalu mengembalikan stok jika order masih `PENDING`.
- Webhook Midtrans tidak boleh menimpa status pemenuhan (`PROCESSING` / `SHIPPED` / `DELIVERED`, dan `READY_FOR_PICKUP` mulai Fase 33).
- Status pemenuhan tidak mengembalikan stok. Stok kembali pada pembatalan/expire/fail order yang masih menahan reservasi (`PENDING`). Mulai Fase 23, stok juga bisa kembali lewat barang retur yang diterima toko (§5.12).
- Sampai Fase 22, refund di luar cakupan. Mulai Fase 23, refund hanya lewat retur yang barangnya sudah diterima (§5.12).

### 5.4 Notifikasi in-app (Fase 12)
- Notifikasi in-app tersimpan di PostgreSQL. Jangan menambah email/SMS/push berbayar. Email status order mulai Fase 22 melengkapi notifikasi ini tanpa menggantikannya.
- Member hanya boleh membaca/menandai notifikasi miliknya.
- Gagal menulis notifikasi setelah status order tersimpan **tidak boleh** membatalkan transaksi order/webhook; catat error di log tanpa secret.

### 5.5 Rekonsiliasi pembayaran (Fase 13)
- Status pembayaran hanya berasal dari Midtrans. `PAID` mensyaratkan order `PENDING`, reservasi stok masih ada, dan `gross_amount` cocok.
- Webhook dan rekonsiliasi memakai jalur transisi status yang sama.
- Job berkala hanya berjalan di satu instance pada satu waktu dan menghormati pembatalan context.

### 5.6 Pemulihan password (Fase 14)
- Tautan reset dikirim lewat Gmail SMTP (`smtp.gmail.com:587`, STARTTLS) memakai App Password dari `.env`. Jangan memakai password akun Gmail.
- `SMTP_PASSWORD` dan App Password tidak boleh masuk kode, log, atau response API.
- Token reset disimpan sebagai hash, sekali pakai, dan kedaluwarsa 30 menit. Jangan log token atau tautan reset.
- Respons `forgot-password` selalu generik, baik email terdaftar maupun tidak.
- Unit test memakai mailer palsu. Jangan memanggil Gmail sungguhan di unit test.

### 5.7 Ulasan (Fase 15)
- Hanya pemilik order `DELIVERED` yang berisi produk itu yang boleh mengulas, satu ulasan per member per produk.
- Ulasan tersembunyi tidak tampil di publik, tidak masuk rata-rata rating, dan tidak boleh dihapus member. Admin hanya menyembunyikan atau menampilkan kembali.

### 5.8 Ongkir dan kupon (Fase 16–17)
- `total_amount = items_subtotal - discount_amount + shipping_fee`. Checkout menghitung ulang semuanya dan tidak memakai hasil quote dari client.
- Diskon hanya dari subtotal produk. Satu checkout memakai satu kupon.
- Pemakaian kupon dikembalikan tepat sekali saat order `CANCELLED`, `EXPIRED`, atau `FAILED`.
- Tarif default ongkir hanya satu dan tidak boleh dihapus.

### 5.9 Laporan admin (Fase 18)
- Laporan hanya membaca data dan memakai snapshot order. Dashboard, laporan JSON, dan CSV memakai sumber perhitungan yang sama.
- Pertahankan hubungan `omzet = items_subtotal - discount_amount + shipping_fee`. Mulai Fase 23, refund dicatat terpisah di `refund_amount` dan `net_revenue`.

### 5.10 Etalase dan UI (Fase 19)
- Katalog ada di `/catalog`. Landing tidak mengklaim mesin rekomendasi.
- Produk hanya dinonaktifkan. Deskripsi produk wajib 20–2000 karakter.
- Pakai Tailwind v4 dengan token tema di `globals.css`. Pakai ulang komponen `components/ui/` untuk dialog, alert dialog, select, skeleton, toast, dan chart.
- Aksi hapus atau yang tidak bisa dibatalkan memakai alert dialog. Toast untuk hasil aksi, sedangkan error validasi tetap di dekat input.

### 5.11 Katalog dan pencarian (Fase 20–21)
- Saring `is_storefront` di query backend agar total dan pagination benar. Terapkan juga pada detail produk, ulasan publik, wishlist, dan checkout, supaya produk tersembunyi tidak bisa dibuka atau dibeli lewat URL atau ID langsung.
- Panel admin membaca `GET /api/v1/admin/categories`. `is_storefront` pada `PUT` bersifat opsional agar frontend lama tidak menampilkan lagi kategori tersembunyi.
- Perubahan `is_storefront` menginvalidasi cache katalog. Naikkan versi cache key saat bentuk respons berubah.
- `available_size_count` dan `low_stock_size_count` dihitung dalam query daftar yang sama, tanpa N+1.
- Filter merek masuk ke cache key. Daftar pilihan merek hanya berasal dari produk etalase yang aktif.
- Canonical URL memakai basis URL dari `NEXT_PUBLIC_SITE_URL` dan tidak memuat kombinasi filter sembarang.

### 5.12 Email transaksi dan retur (Fase 22–23)
- Kirim email setelah transaksi database commit, dengan timeout, dan paling banyak sekali per transisi status. Kegagalan email tidak membatalkan order.
- Ikuti PRD §4.17. Kunci baris order saat pengajuan dan penerimaan retur agar batas jumlah dan total refund aman dari request bersamaan.
- Stok dan refund hanya diproses saat barang diterima. Jika stok pengganti kurang, seluruh langkah penerimaan dibatalkan.
- Nominal refund dihitung backend dari snapshot order setelah diskon kupon, tanpa ongkir.
- Periksa dokumentasi refund Midtrans terbaru sebelum 23A. Selalu kirim `amount`, karena Midtrans me-refund seluruh transaksi jika `amount` kosong.
- Panggil Midtrans di luar transaksi database dengan `refund_key` yang stabil. Selama hasilnya tidak pasti, cek statusnya dan jangan alihkan ke refund manual. Penolakan Refund API baru menjadi `FAILED` setelah status Midtrans memastikan `refund_key` belum diterima. Pengecekan status yang gagal tidak boleh dianggap refund belum ada, dan tidak boleh memicu panggilan Refund API atau `refund_key` baru.
- Webhook refund hanya memicu pengecekan status ke Midtrans dan tidak boleh diproses sebagai pembayaran baru.

### 5.13 Checkout tamu (Fase 24)
- Checkout tamu memakai jalur harga, ongkir, dan penguncian stok yang sama dengan member.
- Token login yang tidak sah atau kedaluwarsa harus ditolak `401`. Jangan diam-diam memperlakukannya sebagai tamu.
- Jangan mengaitkan order tamu ke akun member hanya karena emailnya sama.
- Ikuti batas order dan item tamu di PRD §4.18, dan tolak kupon dari tamu. Batas order `PENDING` per email harus aman dari checkout bersamaan.
- Token status hanya membuka satu order dan kredensial Snap hanya dikembalikan selama `PENDING`. Halaman status memakai `Referrer-Policy: no-referrer` dan `noindex`.
- Pastikan query, webhook, rekonsiliasi, notifikasi, dan daftar admin menangani `user_id` kosong.

### 5.14 Bahasa dan hardening (Fase 25–26)
- Judul dan isi notifikasi dibuat di `backend/internal/modules/notification/entity`. Terjemahkan di 25A atau petakan dari `type` di frontend, dan tentukan perlakuan untuk notifikasi lama.
- Setelah pindah ke cookie, jangan simpan token di `localStorage` atau mengembalikannya di body respons. Hapus token lama yang tersisa di browser.
- Jangan melonggarkan CORS demi cookie. Pastikan alur refresh dan logout tetap berjalan.

### 5.15 Batas waktu bayar dan ganti email (Fase 27–28)
- Pertahankan pengurangan stok saat checkout. Jangan membuat tabel reservasi terpisah.
- `payment_expires_at` dan batas yang dikirim ke Snap berasal dari perhitungan yang sama. Pembuatan ulang Snap untuk menutup transaksi tidak boleh memperpanjang batas itu.
- Pengembalian stok melewati jalur transisi order yang sudah ada. Cek status Midtrans dan tutup transaksinya lebih dulu, supaya pembeli tidak membayar order yang stoknya sudah dilepas.
- Hitung mundur di frontend hanya tampilan. Status akhir ditentukan backend.
- Token ganti email sekali pakai. Permintaan baru membatalkan token sebelumnya, dan keunikan email dicek lagi saat verifikasi.
- Batasi percobaan ganti email agar tidak dipakai menebak email terdaftar, dan beri tahu alamat lama saat email berubah.

### 5.16 Jejak admin dan daftar tunggu (Fase 29–30)
- Jejak admin hanya bisa ditambah. Tidak ada endpoint untuk mengubah atau menghapusnya. Catat pelaku dari sesi, dan catat juga aksi staff mulai Fase 32.
- Klaim entri daftar tunggu secara atomik sebelum mengirim pemberitahuan. Kegagalan kirim tidak membatalkan perubahan stok.
- Jangan mengirim pemberitahuan restock untuk produk nonaktif atau tersembunyi.

### 5.17 Foto ulasan (Fase 31)
- Pakai ulang validasi unggahan foto produk. Batas jumlah foto tetap berlaku saat unggahan terjadi bersamaan.
- Hapus metadata lokasi (EXIF) dari foto ulasan dan bersihkan objek di Silo saat foto atau ulasannya dihapus.

### 5.18 Peran staff (Fase 32)
- `staff` hanya boleh memproses order, stok, dan retur. Endpoint lain, termasuk laporan, jejak admin, kupon, ongkir, dan pengelolaan akun, tetap khusus `admin`.
- `PUT /api/v1/admin/variants/:variantId` juga mengubah harga. Staff hanya boleh mengubah stok.
- Registrasi publik selalu membuat `member`. Menonaktifkan staff langsung mencabut sesinya.
- Dashboard admin menampilkan omzet. Jangan kirim data omzet ke staff.

### 5.19 Ambil di toko, gudang, dan pemantauan (Fase 33–35)
- Order lama dianggap `delivery`. Ongkir `pickup` selalu 0 di backend. Masukkan `READY_FOR_PICKUP` ke omzet, dashboard, dan notifikasi.
- Pindahkan stok lama ke satu gudang default. Catat gudang asal tiap item order agar stok kembali ke gudang yang sama.
- Jaga `product_variants.stock` tetap sama dengan jumlah stok gudang aktif dalam transaksi yang sama.
- `/api/v1/health` sudah memeriksa Postgres, Redis, dan Silo. Pakai ulang pemeriksaannya untuk `/readyz`.
- Endpoint metrik tidak dibuka ke publik. Label metrik memakai pola rute, tanpa ID, email, atau nomor order.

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
- **Manfaatkan Redis Secara Tepat:** Gunakan *cache* Redis dengan `TTL` terukur untuk data baca yang sering diakses seperti kategori dan halaman katalog, serta lakukan *cache invalidation* saat data/stok berubah. Setiap filter baru wajib masuk ke cache key. Hindari menyimpan data sensitif atau *state* besar yang tidak perlu.
- **Context & Timeout:** Selalu teruskan `context.Context` (`r.Request.Context()`) ke *service*, *repository*, Redis, object storage (adapter `platform/minio` → Silo), SMTP, dan panggilan Midtrans, serta pasang *timeout* agar *goroutine* dan koneksi tidak menggantung.

---

## 7. Aturan Pengujian (Testing) & Alur CI/CD Monorepo

1. **Continuous Unit Test Gate (PRD §8):** Setiap fase/subfase yang selesai wajib membawa *unit test* relevan sebelum dianggap *done*. Backend: `go test -race ./...` dengan fake/mock pada *interface* di `service/` (tanpa DB/Midtrans sungguhan untuk unit). Frontend: Vitest (`npm run test`) untuk schema Zod, filter/parser, formatter, store murni, dan helper navigasi/status.
2. **Tulis Test untuk Logika Kritis:** Perubahan pada stok ukuran, kalkulasi total order, ongkir, kupon, laporan, *signature*/idempotency webhook Midtrans, rekonsiliasi, refresh token, ownership data member, cancel `PENDING`, transisi fulfillment, retur dan refund, checkout tamu, cookie dan CSRF, batas waktu bayar, izin staff, stok gudang, serta validasi form/cart wajib disertai unit test (dan integration/concurrency bila fase itu mensyaratkannya).
3. **Isolasi Tes Integrasi:** Tes di `backend/tests/integration` tidak boleh meninggalkan data di database toko. Pakai database tes terpisah, atau bersihkan semua fixture lewat `t.Cleanup` dan gagalkan tes jika pembersihan gagal. Jangan mengirim email sungguhan dari tes otomatis.
4. **E2E Playwright (mulai Fase 26):** Pakai akun dan data khusus tes. Jangan bergantung pada popup pembayaran Midtrans atau inbox email sungguhan. Perbarui alurnya jika login, keranjang, atau checkout berubah.
5. **Definition of Done subfase:**
   - **Backend (`*A`):** endpoint sesuai PRD, migrasi jika perlu, Swagger terbarui, unit test happy path + minimal 1 failure path, tes terkait hijau.
   - **Frontend (`*B`):** UI sesuai PRD/roadmap, helper/schema teruji Vitest, `tsc` + lint + `npm run test` hijau. Browser dicek jika diminta; jika ditunda, checklist browser di roadmap tetap kosong.
6. **Patuhi Path Filtering & Pipeline GitHub Actions:** Perubahan di `backend/` lulus `golangci-lint`, `go test -race ./...`, dan `docker build`; perubahan di `frontend/` lulus `lint`, `tsc --noEmit`, `npm run test`, `next build`, dan `docker build`.
7. **Jaga Kompatibilitas Docker Compose:** Jika menambah *environment variable* baru, perbarui `.env.example` dan konfigurasi `docker-compose.yml` agar lingkungan lokal tetap dapat dijalankan dari awal tanpa kendala. Jangan menjalankan `docker compose down -v` tanpa izin pengguna.
8. **Jangan klaim lulus** untuk perintah yang belum dijalankan atau yang gagal.

---

## 8. Checklist Mandiri AI Sebelum Menyelesaikan Respons

Sebelum menyerahkan kode atau perubahan ke pengguna, AI wajib memeriksa poin-poin berikut:
- [ ] Apakah scope sesuai fase/subfase yang diminta, tanpa melebar ke fase lain atau menerapkan aturan fase mendatang lebih awal?
- [ ] Apakah frontend yang ada tetap berjalan setelah subfase backend, atau pengguna sudah diberi tahu jika kontraknya harus diputus?
- [ ] Apakah kode sudah mengikuti struktur modul (`backend/internal/modules/*` dan `frontend/src/features/*`) serta aturan dependensi Clean Architecture?
- [ ] Apakah fungsi dan variabel mudah dibaca, tidak bertele-tele, dan tidak menyisakan *dead code* atau *import* yang tidak terpakai?
- [ ] Apakah celah keamanan OWASP (akses data milik user lain, SQL injection, validasi harga di backend, *race condition* stok ukuran, verifikasi *signature* & *idempotency* Midtrans, refresh token, eksposur *secret*) sudah dicegah?
- [ ] Apakah aturan domain di §5 sudah dipatuhi, termasuk dampaknya pada fitur lama seperti webhook, laporan, dan notifikasi?
- [ ] Apakah bahasa UI sesuai fase berjalan dan aksi berisiko memakai konfirmasi?
- [ ] Apakah *loading* halaman, *caching* Redis, *query* database, *image* (`next/image`), dan animasi/UI sudah memperhatikan performa serta pedoman AntiSlopUI?
- [ ] Apakah migrasi, Swagger, `.env.example`, dan tes relevan sudah ikut jika kontraknya berubah?
- [ ] Apakah tes yang diklaim benar-benar sudah dijalankan dan hasilnya dilaporkan jujur, tanpa meninggalkan data tes di database toko?
- [ ] Apakah checklist `docs/roadmap.md` hanya dicentang untuk tugas yang sudah diverifikasi?
- [ ] Apakah perubahan tetap selaras dengan `docs/prd.md` dan lingkungan lokal Docker Compose?
