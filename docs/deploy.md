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
- `NEXT_PUBLIC_MIDTRANS_CLIENT_KEY` — Sandbox/production client key

## Server setup

1. Install Docker + Compose.
2. Clone this repository to `DEPLOY_PATH`.
3. Copy `.env.example` to `.env` and fill production secrets (`APP_ENV=production`).
4. Export `GHCR_OWNER` (lowercase GitHub owner) and `IMAGE_TAG` (`latest` or a commit SHA).
5. Log in to GHCR once: `echo $GHCR_TOKEN | docker login ghcr.io -u USER --password-stdin`.

Manual pull:

```bash
docker compose -f deploy/docker-compose.prod.yml pull
docker compose -f deploy/docker-compose.prod.yml up -d
```

Nginx in that compose file serves `/`, `/api`, and `/s3` on port 80.
