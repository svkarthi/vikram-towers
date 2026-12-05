# Free-First Production Deployment Guide

This guide deploys **Vikram Towers** onto a single Linux VM using Docker Compose (`postgres`, `api`, and `caddy`), targeting **₹0 recurring infrastructure cost** while remaining portable to any Linux host.

> **Cost & Free-Tier Caveats:** The software stack is 100% open source. Free Linux VM tiers (such as Oracle Cloud Always Free ARM/AMD VMs) depend on regional capacity and account eligibility. Optional costs may apply for a custom domain name, Play Store registration (not required for direct APK distribution), or off-VM backup storage beyond free allowances.

## 1. Prerequisites on the Linux VM

- Ubuntu 22.04+ or Debian 12+ with Docker Engine and Docker Compose plugin installed.
- Firewall / Security List allowing inbound TCP ports **80** and **443** (and **22** for SSH).
- **Do NOT open port 5432.** `docker-compose.prod.yml` intentionally does not publish PostgreSQL to the host network.
- A DNS `A` record pointing your domain (e.g. `hotel.example.com`) to the VM's public IPv4 address.

## 2. Clone and Configure Environment

```bash
git clone https://github.com/svkarthi/vikram-towers.git
cd vikram-towers
cp .env.example .env
```

Edit `.env` with strong production values (never commit `.env`):

```env
APP_ENV=production
LOG_LEVEL=info
HOTEL_TIMEZONE=Asia/Kolkata
HOTEL_DOMAIN=hotel.example.com
CORS_ALLOWED_ORIGINS=https://hotel.example.com

POSTGRES_DB=vikram_towers
POSTGRES_USER=vikram_app
POSTGRES_PASSWORD=<generate-a-32-char-random-password>

JWT_SECRET=<generate-a-64-char-random-secret>
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=168h
```

## 3. Build and Start Services

```bash
docker compose -f docker-compose.prod.yml up -d --build
```

Caddy automatically obtains and renews a Let's Encrypt HTTPS certificate for `HOTEL_DOMAIN`, serves the compiled React web app at `https://<HOTEL_DOMAIN>/`, and proxies `/api/*`, `/healthz`, and `/readyz` to the Go API container.

## 4. Run Migrations and Seed the Initial Administrator

```bash
docker compose -f docker-compose.prod.yml exec api /app/migrate -direction=up

docker compose -f docker-compose.prod.yml exec \
  -e SEED_ADMIN_EMAIL=admin@yourdomain.com \
  -e SEED_ADMIN_NAME="Hotel Administrator" \
  -e SEED_ADMIN_PASSWORD="<strong-initial-password>" \
  api /app/seed-admin
```

Verify readiness:

```bash
curl -f https://hotel.example.com/healthz
curl -f https://hotel.example.com/readyz
```

## 5. Automated Daily Backups (Off-VM Copy Required)

Schedule a daily cron job on the VM (`crontab -e`):

```cron
0 2 * * * cd /path/to/vikram-towers && ./deployments/scripts/backup-db.sh docker-compose.prod.yml ./backups >> /var/log/vikram-backup.log 2>&1
```

Immediately sync `./backups` off the VM using `rclone` (e.g., to Google Drive / Backblaze B2 free tier / Cloudflare R2 free tier) or `rsync` to another machine. **Never keep the only copy of backups on the same VM.**
