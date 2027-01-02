#!/usr/bin/env sh
set -eu
ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT_DIR"
if [ ! -f .env.production ]; then
  echo "Missing .env.production; copy .env.example and configure secrets." >&2
  exit 1
fi
docker compose --env-file .env.production -f compose.yaml config --quiet
docker compose --env-file .env.production -f compose.yaml pull
docker compose --env-file .env.production -f compose.yaml up -d --remove-orphans
attempt=0
until docker compose --env-file .env.production -f compose.yaml exec -T banking-api wget -q --spider http://127.0.0.1:8080/readyz; do
  attempt=$((attempt + 1))
  if [ "$attempt" -ge 30 ]; then
    docker compose --env-file .env.production -f compose.yaml ps >&2
    exit 1
  fi
  sleep 5
done
echo "Containers started and banking-api readiness passed."
