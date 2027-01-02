#!/usr/bin/env sh
set -eu
ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT_DIR"
ENV_FILE=.env.production
BACKUP_DIR=${BACKUP_DIR:-"$ROOT_DIR/backups"}
RETENTION_DAYS=${RETENTION_DAYS:-14}
[ -f "$ENV_FILE" ] || { echo "Missing $ENV_FILE" >&2; exit 1; }
mkdir -p "$BACKUP_DIR"
chmod 700 "$BACKUP_DIR"
set -a
. "./$ENV_FILE"
set +a
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
OUT="$BACKUP_DIR/nfi-$STAMP.dump"
docker compose --env-file "$ENV_FILE" -f compose.yaml exec -T postgres pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc > "$OUT"
chmod 600 "$OUT"
test -s "$OUT"
find "$BACKUP_DIR" -type f -name 'nfi-*.dump' -mtime +"$RETENTION_DAYS" -delete
echo "Created PostgreSQL backup: $OUT"
echo "Restore-test this backup on an isolated database before treating it as recovery proof."
