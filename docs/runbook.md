# Operational Runbook — Vikram Towers

## Health & Monitoring Checks

- **Liveness:** `GET /healthz` (HTTP 200 if Go process is up).
- **Readiness:** `GET /readyz` (HTTP 200 if PostgreSQL answers `SELECT 1`; HTTP 503 if DB is unreachable).
- **Container status:**
  ```bash
  docker compose -f docker-compose.prod.yml ps
  ```
- **Structured JSON logs:**
  ```bash
  docker compose -f docker-compose.prod.yml logs -f --tail=100 api
  ```
  Sensitive fields (`password`, `token`, `authorization`, `id_document`, `aadhaar`, `passport`, `card_number`, `cvv`) are automatically redacted as `[REDACTED]`.

## Running a Backup & Testing a Restore

1. **Create backup:**
   ```bash
   ./deployments/scripts/backup-db.sh docker-compose.prod.yml ./backups
   ```
2. **Test restore into a temporary database (safe drill):**
   ```bash
   docker compose -f docker-compose.prod.yml exec -T postgres psql -U vikram_app -d postgres -c "CREATE DATABASE vikram_restore_drill;"
   ./deployments/scripts/restore-db.sh ./backups/<file>.sql.gz --compose-file docker-compose.prod.yml --target-db vikram_restore_drill --yes
   docker compose -f docker-compose.prod.yml exec -T postgres psql -U vikram_app -d postgres -c "DROP DATABASE vikram_restore_drill;"
   ```
3. **Production disaster restore:** Stop the `api` container first (`docker compose -f docker-compose.prod.yml stop api`), run `restore-db.sh` with `--yes` against `vikram_towers`, then start `api` again.

## Deploying Updates

```bash
git pull origin main
docker compose -f docker-compose.prod.yml up -d --build
docker compose -f docker-compose.prod.yml exec api /app/migrate -direction=up
```

## Security Maintenance

- **Rotating `JWT_SECRET`:** Update `JWT_SECRET` in `.env` and restart `api`. Existing access tokens will expire/invalidate and staff will re-authenticate cleanly.
- **Deactivating departing staff:** Use the **Staff & Roles** screen in the web app to deactivate the user. All active refresh tokens for that user are revoked immediately.
