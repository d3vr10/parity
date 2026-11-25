# Deploy runbook (snippets)

## Compose env

Copy `deploy/compose/.env.example` to `deploy/compose/.env` and set secrets there. Run Compose from the repo with `--project-directory deploy/compose` (see Makefile `dev-infra`) so `${VAR}` interpolation and `env_file: .env` resolve correctly.

`make dev-infra` starts postgres, valkey, otel-collector, otel-edge, prometheus, jaeger, grafana. Avatars need rustfs (`docker compose --project-directory deploy/compose up -d rustfs`). Coturn is `make dev-coturn`. App binaries stay on the host via `make dev-backend`.

## Host processes (`make dev-backend`)

`backend/scripts/dev-services.sh` sources `deploy/compose/.env` and starts (order matters for gateway readiness):

identity → moderation → profiles → matching → chat → calls → presence → gateway.

| Process    | HTTP (`PARITY_HTTP_ADDR`) | gRPC |
|------------|---------------------------|------|
| gateway    | `127.0.0.1:8081`          | —    |
| identity   | `127.0.0.1:8082`          | `50052` |
| calls      | `127.0.0.1:8083`          | `50053` |
| moderation | `127.0.0.1:8084`          | `50054` |
| profiles   | `127.0.0.1:8085`          | `50055` |
| matching   | `127.0.0.1:8086`          | `50051` |
| chat       | `127.0.0.1:8087`          | `50056` |
| presence   | `127.0.0.1:8088`          | `50057` |

bff is not started by this script. In-container HTTP default is `:8080` if `PARITY_HTTP_ADDR` is unset.

Logs: `.dev/logs/<service>.log`. Stop: `make dev-backend-stop`.

## Health probes

See [ADR-0002](../../docs/adr/0002-http-grpc-health-probes.md). No auth. Gateway `readyz` requires **every** peer `SERVING` (strict).

```bash
curl -sS http://127.0.0.1:8088/livez    # liveness
curl -sS http://127.0.0.1:8088/readyz   # presence: Postgres + Valkey
curl -sS http://127.0.0.1:8081/readyz   # gateway: all peer gRPC health SERVING
```

`readyz` `503` body names the first failed check. Gateway `not serving` means the peer accepted TCP but its own readiness failed (e.g. Valkey `WRONGPASS`). `connection refused` means nothing is listening.

Profiles `readyz` needs rustfs on `:9000` when S3 is configured. Presence `readyz` needs Valkey ACL user `presence` plus `VALKEY_PRESENCE_PASSWORD` (and `VALKEY_USERNAME=presence`).

## Valkey / presence

**Valkey down means everyone appears offline.** The presence service fails closed on Valkey errors; viewers see `OFFLINE_OR_HIDDEN` for all targets with no error surfaced.

`VALKEY_PRESENCE_PASSWORD` lives in `deploy/compose/.env`. The Valkey container substitutes it into `valkey/users.acl.template` at start. Host processes must send **username `presence` and that password**. `dev-services.sh` sources `.env`; presence passes `VALKEY_USERNAME` into the Redis client.

If you change the password in `.env` after Valkey first started, recreate the Valkey container or it will keep the old ACL file.

## rustfs (avatars)

Profiles talks S3 to rustfs (`PARITY_PROFILES_S3_*` in `.env`). Host default endpoint `127.0.0.1:9000`. If rustfs is down, profiles and gateway stay unready; uploads fail.

## Auth (local)

New accounts still need an invite (`parityctl`). Passkeys, device-link codes, optional Google OAuth, and email magic links are identity HTTP (`:8082`) plus Vite proxy. Without SMTP, the invite page shows a local magic-link URL. Google needs `PARITY_GOOGLE_CLIENT_ID` / `SECRET` and redirect `${PARITY_APP_ORIGIN}/v1/auth/google/callback`.
