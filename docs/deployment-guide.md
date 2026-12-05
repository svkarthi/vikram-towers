# Free-First Deployment Guide (GitHub Pages Web + Oracle Cloud Always Free Backend)

This guide deploys **Vikram Towers** at **₹0 recurring infrastructure cost**:

- **Web App:** GitHub Pages (`https://svkarthi.github.io/vikram-towers/`)
- **Backend (Go API + PostgreSQL 16 + Caddy HTTPS):** Oracle Cloud Always Free Linux VM (`docker-compose.oracle.yml`)

*(If you prefer hosting both web and API on a single Linux VM instead, use `docker-compose.prod.yml`.)*

---

## Part 1: Deploy Backend on Oracle Cloud Always Free VM

### 1. Create the VM & Open Ports 80/443

1. In Oracle Cloud Console, create an Always Free **Ubuntu 22.04/24.04** instance (Ampere ARM `VM.Standard.A1.Flex` or `VM.Standard.E2.1.Micro`).
2. In your VCN **Security List -> Ingress Rules**, allow TCP ports **80** and **443** from `0.0.0.0/0`. **Do NOT open port 5432.**
3. SSH into the VM and open Ubuntu's local firewall (`iptables`/`ufw`):
   ```bash
   sudo iptables -I INPUT 6 -m state --state NEW -p tcp --dport 80 -j ACCEPT
   sudo iptables -I INPUT 6 -m state --state NEW -p tcp --dport 443 -j ACCEPT
   sudo netfilter-persistent save
   ```
4. Install Docker Engine & Docker Compose plugin:
   ```bash
   curl -fsSL https://get.docker.com | sudo sh
   sudo usermod -aG docker $USER
   # Log out and log back in so docker group takes effect
   ```

### 2. Choose Your HTTPS Domain (₹0 Option Included)

Because GitHub Pages serves over HTTPS, browsers require your backend API to also use **HTTPS**:
- **Custom domain:** Point `api.yourdomain.com` (`A` record) to your Oracle VM's public IP.
- **₹0 no-domain option:** Use `<ORACLE_PUBLIC_IP>.nip.io` (for example, `129.154.10.20.nip.io`). Caddy automatically issues a free Let's Encrypt TLS certificate for it.

### 3. Clone, Configure `.env`, and Start Backend

```bash
git clone https://github.com/svkarthi/vikram-towers.git
cd vikram-towers
cp .env.example .env
```

Edit `.env` on the Oracle VM:

```env
APP_ENV=production
LOG_LEVEL=info
HOTEL_TIMEZONE=Asia/Kolkata

# Replace with your domain or <ORACLE_PUBLIC_IP>.nip.io
HOTEL_DOMAIN=129.154.10.20.nip.io

# Exact origin of your GitHub Pages site (scheme + host only, no trailing slash or path)
CORS_ALLOWED_ORIGINS=https://svkarthi.github.io

POSTGRES_DB=vikram_towers
POSTGRES_USER=vikram_app
POSTGRES_PASSWORD=<generate-32-char-random-password>

JWT_SECRET=<generate-64-char-random-secret>
ACCESS_TOKEN_TTL=15m
REFRESH_TOKEN_TTL=168h
```

Start the stack (no Node.js needed on the VM):

```bash
docker compose -f docker-compose.oracle.yml up -d --build
```

Run migrations and seed your initial administrator:

```bash
docker compose -f docker-compose.oracle.yml exec api /app/migrate -direction=up

docker compose -f docker-compose.oracle.yml exec \
  -e SEED_ADMIN_EMAIL=admin@vikramtowers.local \
  -e SEED_ADMIN_NAME="Hotel Administrator" \
  -e SEED_ADMIN_PASSWORD="<strong-admin-password>" \
  api /app/seed-admin
```

Verify HTTPS API health from your laptop:

```bash
curl -f https://<HOTEL_DOMAIN>/healthz
curl -f https://<HOTEL_DOMAIN>/readyz
```

### 4. Schedule Daily Database Backups

```bash
crontab -e
```

Add:

```cron
0 2 * * * cd /home/ubuntu/vikram-towers && ./deployments/scripts/backup-db.sh docker-compose.oracle.yml ./backups >> /var/log/vikram-backup.log 2>&1
```

Sync `./backups` off the VM using `rclone` or `rsync` so the only copy is never on the same VM.

---

## Part 2: Enable Web Hosting on GitHub Pages

1. Open your GitHub repository: `https://github.com/svkarthi/vikram-towers`
2. Go to **Settings -> Pages**:
   - Under **Build and deployment -> Source**, select **GitHub Actions**.
3. Go to **Settings -> Secrets and variables -> Actions -> Variables** tab:
   - Click **New repository variable**.
   - Name: `VITE_API_BASE_URL`
   - Value: `https://<HOTEL_DOMAIN>/api/v1` (e.g. `https://129.154.10.20.nip.io/api/v1`)
4. Go to **Actions -> Deploy Web to GitHub Pages -> Run workflow** (it also runs automatically on every push to `main` touching `web/`).
5. Open `https://svkarthi.github.io/vikram-towers/` — you should see the green **API Online** badge and be able to sign in!
