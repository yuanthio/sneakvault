# Midtrans Sandbox Webhook (Local Tunnel)

Phase 5 requires Midtrans to reach your local Gin API.

## 1. Run the stack

Daily local development keeps Postgres, Redis, and Silo in Docker, then runs the API on the host:

```powershell
docker compose up -d
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\dev-backend.ps1
```

Backend listens on `http://localhost:8080`.

## 2. Start a public tunnel

```bash
cloudflared tunnel --url http://localhost:8080
```

Copy the generated `https://....trycloudflare.com` URL.

## 3. Configure Midtrans Sandbox

Dashboard → **Settings → Configuration → Payment Notification URL** (Sandbox):

```text
https://<your-tunnel-host>/api/v1/payments/midtrans/notification
```

## 4. Verify

1. Complete a Snap Sandbox payment from `/checkout` or **Continue payment** on `/account/orders/:order_number`.
2. Midtrans posts a signed notification.
3. Order status becomes `PAID` (or `EXPIRED` / `CANCELLED` / `FAILED`) and stock is reconciled when payment fails.

Signature formula (verified by backend):

`SHA512(order_id + status_code + gross_amount + MIDTRANS_SIGNATURE_SECRET_KEY)`

Copy **Signature Secret Key** from Midtrans Sandbox → Settings → Access Keys into `.env` as `MIDTRANS_SIGNATURE_SECRET_KEY`, then restart the backend process. If left empty, the backend falls back to `MIDTRANS_SERVER_KEY` (legacy only).
