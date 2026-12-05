#!/usr/bin/env bash
set -euo pipefail

# Backup PostgreSQL from Docker Compose into a timestamped gzip archive.
# Usage:
#   ./deployments/scripts/backup-db.sh [compose-file] [output-dir]
# Example (production):
#   ./deployments/scripts/backup-db.sh docker-compose.prod.yml ./backups
#
# IMPORTANT: Always copy backups to an off-VM location (e.g., rclone to cloud storage
# or rsync to another machine). Never keep the only backup on the same VM.

COMPOSE_FILE="${1:-docker-compose.yml}"
BACKUP_DIR="${2:-./backups}"
POSTGRES_USER="${POSTGRES_USER:-vikram_app}"
POSTGRES_DB="${POSTGRES_DB:-vikram_towers}"
RETENTION_DAYS="${RETENTION_DAYS:-14}"

mkdir -p "${BACKUP_DIR}"
TIMESTAMP="$(date -u +%Y%m%dT%H%M%SZ)"
OUT_FILE="${BACKUP_DIR}/${POSTGRES_DB}_${TIMESTAMP}.sql.gz"

echo "Creating backup of database '${POSTGRES_DB}' via ${COMPOSE_FILE}..."
docker compose -f "${COMPOSE_FILE}" exec -T postgres \
  pg_dump -U "${POSTGRES_USER}" -d "${POSTGRES_DB}" --clean --if-exists --no-owner --no-privileges \
  | gzip -9 > "${OUT_FILE}"

if [ ! -s "${OUT_FILE}" ]; then
  echo "ERROR: backup file is empty: ${OUT_FILE}" >&2
  rm -f "${OUT_FILE}"
  exit 1
fi

echo "Backup written: ${OUT_FILE} ($(du -h "${OUT_FILE}" | awk '{print $1}'))"

# Prune local backups older than RETENTION_DAYS
find "${BACKUP_DIR}" -type f -name "${POSTGRES_DB}_*.sql.gz" -mtime +"${RETENTION_DAYS}" -delete 2>/dev/null || true
