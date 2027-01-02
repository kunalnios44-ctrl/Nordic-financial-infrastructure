#!/usr/bin/env sh
set -eu
ROOT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
cd "$ROOT_DIR"
if [ ! -f .env.production ]; then
  echo "Missing .env.production; copy .env.example and configure secrets." >&2
  exit 1
fi

IMAGE_REF=$(awk -F= '$1 == "NFI_IMAGE" { print substr($0, index($0, "=") + 1); exit }' .env.production)
case "$IMAGE_REF" in
  ghcr.io/kunalnios44-ctrl/nordic-financial-infrastructure@sha256:*) ;;
  *)
    echo "NFI_IMAGE must be a GHCR image pinned by sha256 digest." >&2
    exit 1
    ;;
esac
IMAGE_DIGEST=${IMAGE_REF##*@sha256:}
case "$IMAGE_DIGEST" in
  ''|*[!0-9a-f]*)
    echo "NFI_IMAGE contains an invalid SHA-256 digest." >&2
    exit 1
    ;;
esac
if [ "${#IMAGE_DIGEST}" -ne 64 ]; then
  echo "NFI_IMAGE must contain exactly 64 hexadecimal digest characters." >&2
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
