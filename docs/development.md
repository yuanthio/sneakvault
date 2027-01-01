# Development Harian — SneakVault

Panduan singkat untuk menjalankan, mengecek, dan mengetes SneakVault di lokal. Semua perintah dijalankan dari root proyek:

```text
d:\Yuanthio\Project Latihan\sneakvault
```

Stack lokal memakai Docker Compose: PostgreSQL, Redis, Silo, backend Go, dan frontend Next.js. Migrasi database jalan otomatis saat backend start.

Jangan commit file `.env`. Jangan menuliskan secret, JWT, atau password ke log.

---

## 1. Pertama kali

1. Salin template env:

```powershell
Copy-Item .env.example .env
```

2. Isi nilai lokal di `.env`, terutama `JWT_SECRET`, kunci Midtrans Sandbox, akun admin, dan Gmail SMTP App Password (`SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM`) jika ingin mengetes pemulihan password atau email status order.
3. Nyalakan stack:

```powershell
docker compose up -d --build
```

---

## 2. Setiap hari

### Nyalakan

```powershell
docker compose up -d
docker compose ps
```

Tunggu sampai `postgres`, `redis`, dan `silo` berstatus **healthy**.

### Cek cepat

Di PowerShell, pakai `curl.exe`. Perintah `curl` adalah alias `Invoke-WebRequest`.

```powershell
curl.exe -s http://localhost:8080/health
```

Buka di browser:

| Layanan | URL |
| --- | --- |
| Toko | http://localhost:3000 |
| API health | http://localhost:8080/health |
| Swagger | http://localhost:8080/swagger/index.html |
| Login | http://localhost:3000/login |
| Admin | http://localhost:3000/admin |

Login admin memakai `ADMIN_EMAIL` dan `ADMIN_PASSWORD` dari `.env`.

### Saat mengubah kode

- Ubah `frontend/` atau `backend/` seperti biasa.
- Frontend memakai Fast Refresh.
- Backend memakai Air.
- Biasanya tidak perlu restart manual.

### Lihat log

```powershell
docker compose logs -f frontend
docker compose logs -f backend
```

Tekan `Ctrl+C` untuk berhenti mengikuti log. Container tetap jalan.

### Restart satu service

```powershell
docker compose restart backend
docker compose restart frontend
```

### Rebuild

Pakai ini hanya jika `Dockerfile`, dependency, atau `.env` berubah:

```powershell
docker compose up -d --build
```

Jika hanya kunci di `.env` yang berubah:

```powershell
docker compose up -d --force-recreate backend frontend
```

### Matikan di akhir hari

```powershell
docker compose stop
```

Pakai `stop` supaya data Postgres, Redis, dan foto Silo tetap ada.

Jangan jalankan `docker compose down -v` kecuali memang ingin menghapus volume.

---

## 3. Tes pembayaran Midtrans Sandbox

Checkout hanya untuk member. Admin tidak dipakai untuk tes beli.

### Syarat

1. Stack lokal sudah jalan.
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

```powershell
docker compose logs -f backend
```

Cari request:

```text
POST /api/v1/payments/midtrans/notification
```

Jika request itu tidak muncul, biasanya tunnel mati atau URL notifikasi di dashboard Midtrans belum sesuai.

Admin bisa melihat order toko di http://localhost:3000/admin/orders.

Detail tunnel juga ada di [`docs/midtrans-webhook-local.md`](./midtrans-webhook-local.md).

---

## 4. Tes otomatis

### Backend

```powershell
docker compose exec backend go test -race ./...
```

Tes integrasi memakai database terpisah `<POSTGRES_DB>_test` (misalnya `sneakvault_test`) yang dibuat dan dimigrasi otomatis, serta key Redis berawalan khusus. Data dan cache toko tidak disentuh.

### Frontend

```powershell
docker compose exec frontend npm run test
docker compose exec frontend npx tsc --noEmit
docker compose exec frontend npm run lint
```

---

## 5. Opsional

### Nginx lokal

Tidak wajib untuk development harian. Jika ingin memakainya:

Isi `TRUSTED_PROXIES=nginx` di `.env`, lalu jalankan:

```powershell
docker compose --profile with-nginx up -d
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

---

## 6. Masalah yang sering muncul

| Gejala | Yang dicek |
| --- | --- |
| Halaman `localhost:3000` tidak terbuka | `docker compose ps`, lalu `docker compose logs frontend` |
| API gagal | `curl.exe -s http://localhost:8080/health` dan `docker compose logs backend` |
| Compile Next.js lama di Windows | Tunggu sampai halaman selesai dimuat; ini normal di bind-mount Windows |
| Snap muncul, status tetap `PENDING` | Tunnel `cloudflared` dan Payment Notification URL |
| Setelah ubah `.env` perilaku lama masih terjadi | Recreate `backend` dan `frontend` |
| Member tidak bisa checkout | Login member, keranjang tidak kosong, dan sudah ada alamat |

---

## 7. Dokumen terkait

- [`docs/prd.md`](./prd.md) — spesifikasi produk
- [`docs/roadmap.md`](./roadmap.md) — fase dan checklist
- [`docs/ai_coding_rules.md`](./ai_coding_rules.md) — aturan kerja kode
- [`docs/midtrans-webhook-local.md`](./midtrans-webhook-local.md) — tunnel webhook Midtrans
- [`docs/deploy.md`](./deploy.md) — deploy dari GHCR
