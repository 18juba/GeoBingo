#!/usr/bin/env sh
# Backup diário do PostgreSQL (uso típico via cron):
#   0 4 * * * cd /opt/geobingo && ./deploy/backup-db.sh >> /var/log/geobingo-backup.log 2>&1
#
# Restauração:
#   gunzip -c backups/geobingo-AAAAMMDD-HHMMSS.sql.gz | \
#     docker compose -f docker-compose.yml -f docker-compose.prod.yml exec -T db \
#       sh -ec 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
set -eu

BACKUP_DIR="${BACKUP_DIR:-./backups}"
KEEP_DAYS="${KEEP_DAYS:-14}"
COMPOSE_FILES="${COMPOSE_FILES:--f docker-compose.yml -f docker-compose.prod.yml}"

mkdir -p "$BACKUP_DIR"
STAMP="$(date -u +%Y%m%d-%H%M%S)"
TARGET="${BACKUP_DIR}/geobingo-${STAMP}.sql.gz"
TMP="${TARGET}.tmp"

trap 'rm -f "$TMP"' EXIT

# shellcheck disable=SC2086
docker compose $COMPOSE_FILES exec -T db \
  sh -ec 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges' \
  | gzip -c > "$TMP"

if [ ! -s "$TMP" ]; then
  echo "Erro: backup vazio." >&2
  exit 1
fi

mv "$TMP" "$TARGET"
find "$BACKUP_DIR" -type f -name 'geobingo-*.sql.gz' -mtime +"$KEEP_DAYS" -delete
echo "Backup salvo em: $TARGET"
