#!/bin/sh
set -eu

service="${1:-banking-api}"

case "$service" in
  banking-api)
    exec /app/banking-api
    ;;
  platform-api)
    exec /app/platform-api
    ;;
  ledger-worker)
    exec /app/ledger-worker
    ;;
  reconciliation-worker)
    exec /app/reconciliation-worker
    ;;
  *)
    echo "Unsupported service: $service" >&2
    echo "Expected: banking-api, platform-api, ledger-worker, or reconciliation-worker" >&2
    exit 64
    ;;
esac
