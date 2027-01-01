# Development Harian — SneakVault

Panduan singkat untuk menjalankan, mengecek, dan mengetes SneakVault di lokal. Semua perintah dijalankan dari root proyek:

```text
d:\Yuanthio\Project Latihan\sneakvault
```

Alur harian memakai pola hybrid:

- Docker hanya menjalankan PostgreSQL, Redis, dan Silo.
- Backend Go dan frontend Next.js jalan langsung di Windows.

Itu membuat tes manual di browser jauh lebih cepat daripada Next.js di dalam container dengan bind mount dari disk `D:`. Migrasi database tetap jalan otomatis saat backend start.

Stack penuh di Docker masih tersedia lewat profil `full`, jika suatu saat ingin menyalakan frontend dan backend sebagai container.

Jangan commit file `.env`. Jangan menuliskan secret, JWT, atau password ke log.

Syarat host: Node.js, npm, dan Go. Air opsional; tanpa Air, skrip backend memakai `go run`.

---

## 1. Pertama kali

1. Salin template env:

```powershell
Copy-Item .env.example .env
```

2. Isi nilai lokal di `.env`, terutama `JWT_SECRET`, kunci Midtrans Sandbox, akun admin, dan Gmail SMTP App Password (`SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM`) jika ingin mengetes pemulihan password atau email status order.
3. Pasang dependency frontend dan Air:

```powershell
cd frontend
npm ci
cd ..
go install github.com/air-verse/air@v1.61.7
```

4. Nyalakan infrastruktur Docker, lalu backend dan frontend di terminal terpisah. Lihat bagian 2.

---

## 2. Setiap hari

### Nyalakan infrastruktur

```powershell
docker compose up -d
docker compose ps
```

`docker compose up -d` hanya menyalakan `postgres`, `redis`, dan `silo`. Tunggu sampai ketiganya berstatus **healthy**.

### Nyalakan backend

Buka terminal baru:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\dev-backend.ps1
```

Biarkan terminal itu tetap terbuka. Backend tersedia di http://localhost:8080.

### Nyalakan frontend

Buka terminal baru lagi:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\dev-frontend.ps1
```

Biarkan terminal itu tetap terbuka. Tunggu sampai log menampilkan `Ready`.

### Cek cepat

Di PowerShell, pakai `curl.exe`. Perintah `curl` adalah alias `Invoke-WebRequest`.

```powershell
curl.exe -s http://localhost:8080/api/v1/health
```

Buka di browser:

| Layanan | URL |
| --- | --- |
| Toko | http://localhost:3000 |
| API health | http://localhost:8080/api/v1/health |
| Swagger | http://localhost:8080/swagger/index.html |
| Login | http://localhost:3000/login |
| Admin | http://localhost:3000/admin |

Pakai `localhost`, bukan `127.0.0.1`, supaya origin browser cocok dengan `CORS_ALLOWED_ORIGINS`.

Login admin memakai `ADMIN_EMAIL` dan `ADMIN_PASSWORD` dari `.env`.

### Saat mengubah kode

- Ubah `frontend/` atau `backend/` seperti biasa.
- Frontend memakai Fast Refresh / Turbopack.
- Backend memakai Air jika terpasang; jika tidak, restart skrip backend setelah mengubah kode Go.
- Biasanya tidak perlu restart manual untuk perubahan frontend.

### Restart

Hentikan skrip backend atau frontend dengan `Ctrl+C`, lalu jalankan lagi perintah di atas.

Jika kunci di `.env` berubah, restart kedua skrip itu. Infrastruktur Docker tidak perlu di-rebuild.

### Matikan di akhir hari

Hentikan backend dan frontend dengan `Ctrl+C`, lalu:

```powershell
docker compose stop
```

Pakai `stop` supaya data Postgres, Redis, dan foto Silo tetap ada.

Jangan jalankan `docker compose down -v` kecuali memang ingin menghapus volume.

---

## 3. Tes pembayaran Midtrans Sandbox

Checkout hanya untuk member. Admin tidak dipakai untuk tes beli.

### Syarat

1. Infrastruktur, backend, dan frontend sudah jalan.
2. `.env` berisi kunci Midtrans Sandbox, termasuk `MIDTRANS_SIGNATURE_SECRET_KEY` jika tersedia.
3. Member sudah login dan punya alamat kirim.

### Nyalakan tunnel webhook

Midtrans tidak bisa mengakses `localhost`. Buka terminal terpisah dan biarkan perintah ini tetap jalan:

```powershell
cloudflared tunnel --url http://localhost:8080
```

Salin URL `https://....trycloudflare.com`.

### Isi URL notifikasi Midtrans

Di dashboard Midtrans Sandbox, buka **Settings → Configuration → Payment Notification URL**, lalu isi:

```text
https://<tunnel-anda>/api/v1/payments/midtrans/notification
```

Setiap kali `cloudflared` dijalankan ulang, URL tunnel biasanya berubah. Update lagi URL di dashboard.

### Alur tes di browser

1. Login sebagai member di http://localhost:3000/login
2. Pastikan ada alamat di http://localhost:3000/account/addresses
3. Tambah sepatu ke keranjang
4. Buka http://localhost:3000/checkout
5. Klik **Pay with Midtrans**
6. Selesaikan pembayaran simulasi di popup Snap Sandbox
7. Cek status di http://localhost:3000/account/orders

Jika webhook berhasil, order menjadi `PAID`.

Jika popup Snap ditutup sebelum bayar, order tetap `PENDING`. Buka detail order, lalu klik **Continue payment**.

### Cek webhook dari terminal

Lihat log di terminal backend. Cari request:

```text
POST /api/v1/payments/midtrans/notification
```

Jika request itu tidak muncul, biasanya tunnel mati atau URL notifikasi di dashboard Midtrans belum sesuai.

Admin bisa melihat order toko di http://localhost:3000/admin/orders.

Detail tunnel juga ada di [`docs/midtrans-webhook-local.md`](./midtrans-webhook-local.md).

---

## 4. Tes otomatis

Tes di host membutuhkan infrastruktur Docker yang sudah **healthy**. Skrip di bawah tidak dijalankan lewat `docker compose exec`, karena backend dan frontend harian tidak berada di container.

### Backend

```powershell
cd backend
go test ./...
```

Tes integrasi memakai database terpisah `<POSTGRES_DB>_test` (misalnya `sneakvault_test`) yang dibuat dan dimigrasi otomatis, serta key Redis berawalan khusus. Data dan cache toko tidak disentuh. Isi `POSTGRES_HOST`, `REDIS_HOST`, dan variabel terkait dari `.env` sebelum menjalankan tes integrasi, atau jalankan tes itu dari sesi yang sudah memuat env host.

`go test -race` membutuhkan CGO dan compiler C. Di Windows tanpa gcc, jalankan race test di image backend:

```powershell
docker compose --profile full run --rm --no-deps backend go test -race ./...
```

Perintah itu memakai jaringan Compose, jadi Postgres/Redis harus bisa dijangkau dari container. Jika `.env` memakai `localhost`, override host service saat tes container:

```powershell
docker compose --profile full run --rm --no-deps -e POSTGRES_HOST=postgres -e REDIS_HOST=redis -e MINIO_ENDPOINT=silo:9000 backend go test -race ./...
```

### Frontend

```powershell
cd frontend
npm run test
npx tsc --noEmit
npm run lint
```

---

## 5. Opsional

### Stack penuh di Docker

Kalau ingin frontend dan backend tetap di container:

```powershell
docker compose --profile full up -d --build
```

Mode ini lebih lambat untuk tes browser di Windows. Jangan jalankan bersamaan dengan skrip host, karena port `3000` dan `8080` akan bentrok.

Lihat log container:

```powershell
docker compose --profile full logs -f frontend
docker compose --profile full logs -f backend
```

### Nginx lokal

Tidak wajib untuk development harian. Nginx di Compose mem-proxy container frontend dan backend, jadi pakai bersama profil `full`:

Isi `TRUSTED_PROXIES=nginx` di `.env`, lalu jalankan:

```powershell
docker compose --profile full --profile with-nginx up -d
```

Nginx lokal tersedia di http://localhost.

### Proxy tepercaya dan IP klien

Backend hanya membaca `X-Forwarded-For` dari proxy yang terdaftar di `TRUSTED_PROXIES`. Request langsung ke port 8080 selalu memakai IP koneksinya, jadi header palsu tidak bisa melewati rate limit.

- Isi dengan daftar IP, CIDR, atau nama service Compose yang dipisah koma. `none` berarti tidak memercayai proxy mana pun.
- Jika kosong, `APP_ENV=production` memakai `nginx`, sedangkan lingkungan lain tidak memercayai proxy mana pun.
- Alamat nama host diperbarui setiap 5 detik.
- Nama host hanya diterima jika mengarah ke IP privat atau loopback. Proxy dengan IP publik harus ditulis sebagai IP atau CIDR.
- Tunnel `cloudflared` lokal tidak didaftarkan, sehingga semua request lewat tunnel berbagi satu batas rate limit.

### Database

Masuk ke Postgres:

```powershell
docker compose exec postgres psql -U sneakvault -d sneakvault
```

Dari host, database Docker tersedia di `localhost:5433`. Port `5432` dibiarkan untuk PostgreSQL Windows jika layanan itu terpasang.

---

## 6. Masalah yang sering muncul

| Gejala | Yang dicek |
| --- | --- |
| Halaman `localhost:3000` tidak terbuka | Skrip frontend masih jalan, dan log sudah `Ready` |
| API gagal | `curl.exe -s http://localhost:8080/api/v1/health` dan terminal backend |
| Port `3000` atau `8080` sudah dipakai | Matikan container profil `full`, atau hentikan proses host yang lama |
| Backend gagal login Postgres | Di Windows, Postgres lokal sering memakai `5432`. SneakVault memakai host port `5433` |
| Snap muncul, status tetap `PENDING` | Tunnel `cloudflared` dan Payment Notification URL |
| Setelah ubah `.env` perilaku lama masih terjadi | Restart skrip backend dan frontend |
| Member tidak bisa checkout | Login member, keranjang tidak kosong, dan sudah ada alamat |
| Browser memanggil API dari `127.0.0.1:3000` | Buka `http://localhost:3000` |

---

## 7. Dokumen terkait

- [`docs/prd.md`](./prd.md) — spesifikasi produk
- [`docs/roadmap.md`](./roadmap.md) — fase dan checklist
- [`docs/ai_coding_rules.md`](./ai_coding_rules.md) — aturan kerja kode
- [`docs/midtrans-webhook-local.md`](./midtrans-webhook-local.md) — tunnel webhook Midtrans
- [`docs/deploy.md`](./deploy.md) — deploy dari GHCR
