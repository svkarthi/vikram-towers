#!/usr/bin/env bash
set -euo pipefail

# Restore a gzipped PostgreSQL SQL backup into a target database.
# Usage:
#   ./deployments/scripts/restore-db.sh <backup-file.sql.gz> [--compose-file FILE] [--target-db DB] --yes
#
# Example (restore drill into a temporary database):
#   ./deployments/scripts/restore-db.sh ./backups/vikram_towers_20261205.sql.gz --target-db vikram_towers_restore_test --yes

if [ $# -lt 1 ]; then
  echo "Usage: $0 <backup-file.sql.gz> [--compose-file FILE] [--target-db DB] --yes" >&2
  exit 1
fi

BACKUP_FILE="$1"
shift

COMPOSE_FILE="docker-compose.yml"
POSTGRES_USER="${POSTGRES_USER:-vikram_app}"
TARGET_DB="${POSTGRES_DB:-vikram_towers}"
CONFIRMED="false"

while [ $# -gt 0 ]; do
  case "$1" in
    --compose-file)
      COMPOSE_FILE="$2"
      shift 2
      ;;
    --target-db)
      TARGET_DB="$2"
      shift 2
      ;;
    --yes)
      CONFIRMED="true"
      shift
      ;;
    *)
      echo "Unknown argument: $1" >&2
      exit 1
      ;;
  esac
done

if [ ! -f "${BACKUP_FILE}" ]; then
  echo "ERROR: backup file not found: ${BACKUP_FILE}" >&2
  exit 1
fi

if [ "${CONFIRMED}" != "true" ]; then
  echo "Refusing to restore without --yes flag (restoring overwrites objects in '${TARGET_DB}')." >&2
  exit 1
fi

echo "Restoring '${BACKUP_FILE}' into database '${TARGET_DB}' via ${COMPOSE_FILE}..."
gunzip -c "${BACKUP_FILE}" | docker compose -f "${COMPOSE_FILE}" exec -T postgres \
  psql -v ON_ERROR_STOP=1 -U "${POSTGRES_USER}" -d "${TARGET_DB}" >/dev/null

echo "Verifying restored schema in '${TARGET_DB}'..."
docker compose -f "${COMPOSE_FILE}" exec -T postgres \
  psql -U "${POSTGRES_USER}" -d "${TARGET_DB}" -c "\dt"

echo "Restore completed successfully."
