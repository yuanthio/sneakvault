# Deploy SneakVault from GHCR

Phase 7 CD builds production images on every push to `main` and can roll them out to a staging/production host.

## Required GitHub secrets

| Secret | Purpose |
| --- | --- |
| `DEPLOY_HOST` | SSH hostname or IP of the target server |
| `DEPLOY_USER` | SSH user |
| `DEPLOY_SSH_KEY` | Private key for that user |
| `DEPLOY_PATH` | Absolute path of the checked-out repo on the server |

If `DEPLOY_HOST` is empty, CD still pushes images to `ghcr.io` and skips the SSH rollout.

## Optional GitHub variables

- `NEXT_PUBLIC_API_BASE_URL` — public API URL baked into the frontend image
- `NEXT_PUBLIC_SITE_URL` — public site origin baked into canonical and Open Graph URLs
- `NEXT_PUBLIC_MIDTRANS_CLIENT_KEY` — Sandbox/production client key

## Server setup

1. Install Docker + Compose.
2. Clone this repository to `DEPLOY_PATH`. User SSH deploy harus bisa `git fetch` dari remote `origin`.
3. Copy `.env.example` to `.env` and fill production secrets (`APP_ENV=production`). File ini tidak dilacak Git, jadi tidak tertimpa saat deploy.
4. Export `GHCR_OWNER` (lowercase GitHub owner) dan `IMAGE_TAG` (commit SHA yang image-nya sudah di-push, atau `latest`).
5. Log in to GHCR once: `echo $GHCR_TOKEN | docker login ghcr.io -u USER --password-stdin`.

Manual pull, setelah `git fetch` lalu checkout commit yang sama dengan image:

```bash
docker compose -f deploy/docker-compose.prod.yml pull
docker compose -f deploy/docker-compose.prod.yml up -d
docker compose -f deploy/docker-compose.prod.yml exec -T nginx nginx -t
docker compose -f deploy/docker-compose.prod.yml exec -T nginx nginx -s reload
```

Nginx in that compose file serves `/`, `/api`, and `/s3` on port 80. Image backend production sudah membawa folder `migrations` dan menjalankannya saat start.

## Rollout CD

Setelah image ter-push, CD mengambil commit yang sama di server, memaksa checkout commit itu, lalu pull image dengan tag SHA. Perubahan lokal pada file yang dilacak Git di server akan dibuang. `.env` tidak ikut berubah. Setelah stack naik, Nginx dicek lalu di-reload supaya perubahan `deploy/nginx/default.conf` ikut terpakai.

## IP klien dan rate limit

Backend hanya membaca `X-Forwarded-For` dari proxy di `TRUSTED_PROXIES`. Dengan `APP_ENV=production`, nilai bawaannya adalah service `nginx`. Ubah nilainya di `.env` pada root repo jika perlu, atau isi `none` untuk tidak memercayai proxy mana pun. Jika `APP_ENV` diisi nilai lain seperti `staging`, tulis `TRUSTED_PROXIES=nginx` secara eksplisit.

Nginx menimpa `X-Forwarded-For` dengan IP pengirim. Jika ada CDN atau load balancer di depan Nginx, atur `set_real_ip_from` dan `real_ip_header` di `deploy/nginx/default.conf` agar setiap pengunjung tetap punya batas rate limit sendiri.
