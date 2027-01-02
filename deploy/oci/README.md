# Oracle Cloud deployment foundation

This directory contains a production-oriented Docker Compose stack for an OCI VM. It does not mean an OCI instance has already been provisioned or that the service is online.

## Services

- PostgreSQL 16 with a persistent volume and no published host port.
- Banking API, ledger worker, and reconciliation worker from the same GHCR image.
- Caddy is the only public application entrypoint and obtains/renews TLS for `PUBLIC_DOMAIN`.
- Prometheus and Blackbox Exporter probe API liveness and readiness.
- Grafana has a provisioned Prometheus data source and is not published publicly.
- Long-running services use Docker restart policies.

The ledger worker currently validates/normalizes outbox JSON and logs it; it is not an external event publisher. The reconciliation worker logs comparisons; it does not repair balances.

## Before provisioning OCI

1. Choose an OCI home region and check Always Free Ampere A1 capacity. Availability is not guaranteed.
2. Select an Ubuntu 24.04 ARM64 VM only if the console confirms eligibility and capacity. Check current OCI pricing and limits before confirming.
3. Configure ingress: TCP 22 only from your trusted IP; TCP 80 and 443 from the internet. Do not open 5432, 9090, 3000, or 9115.
4. Create a DNS A record for the domain pointing to the VM public IP. Caddy needs public DNS and reachable ports 80/443.
5. Install Docker Engine and the Compose plugin.
6. Copy this directory to the VM. Create `.env.production` from `.env.example` and replace every placeholder. Use a long hexadecimal-only database password so the PostgreSQL URL remains valid without URL-encoding issues.
7. Use a real HTTPS JWT issuer/JWKS endpoint. The API requires valid JWT configuration to start.
8. Use a successfully built image. Prefer an immutable SHA tag for controlled releases.

Do not create the VM until you have checked the OCI estimate and confirmed the region/shape.

## Deploy

```sh
cp .env.example .env.production
chmod 600 .env.production
# Edit .env.production and replace all placeholders.
sh ./deploy.sh
```

If the GHCR package is private, authenticate Docker with a read-only package token before pulling. Never commit tokens or production environment files.

Check:

```sh
docker compose --env-file .env.production -f compose.yaml ps
docker compose --env-file .env.production -f compose.yaml logs --tail=100 banking-api
curl -fsS "https://YOUR_DOMAIN/healthz"
curl -fsS -o /dev/null -w '%{http_code}\n' "https://YOUR_DOMAIN/readyz"
```

Liveness is not proof that an authenticated payment works.

## Monitoring

Prometheus probes API endpoints internally every 30 seconds. Grafana is only on the Docker network; access it through an SSH tunnel:

```sh
ssh -L 3000:127.0.0.1:3000 ubuntu@YOUR_VM_PUBLIC_IP
```

For independent public uptime history, the owner must configure an external monitor (such as UptimeRobot) against `https://YOUR_DOMAIN/healthz` every five minutes and configure alert email. This repository does not provision that third-party account.

## Backups

Run `sh ./backup-postgres.sh`. It writes backups under `backups/` with restrictive permissions and 14-day local retention. This is not off-site backup. Copy encrypted backups to separate storage and regularly restore them into an isolated PostgreSQL instance. A backup file alone is not recovery proof.

## Operational caveats

- One VM is a single point of failure; this is not high availability.
- OCI Always Free capacity and eligibility can change. Check billing and set budget alerts.
- Configure OS security updates, SSH key-only access, restricted SSH ingress, and reboot planning.
- Use test data only. Do not put real customer or bank data in this portfolio deployment.
