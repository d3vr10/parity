# ADR-0002: HTTP and gRPC liveness/readiness probes

Status: accepted  
Date: 2026-11-23

## Context

Kubernetes (and local compose later) need a process-up signal that does not touch Postgres/Valkey/S3, and a traffic-ready signal that does. Each replica should only report on dependencies **it owns**. The gateway is the exception: it is not ready until peers it calls for product traffic are serving.

## Decision

Shared package `backend/pkg/service/health`.

HTTP on `PARITY_HTTP_ADDR` (host scripts bind `127.0.0.1:8081`–`8088`; in-container default `:8080`):

| Path | Meaning |
|------|---------|
| `GET /healthz`, `GET /livez` | Liveness. Always `200` `ok`. No dependency I/O. |
| `GET /readyz` | Readiness. `200` `ok` or `503` with the first failing check name. |

gRPC: `grpc.health.v1.Health/Check` uses the **same** readiness function (so kube HTTP and gRPC probes agree). Health RPCs stay unauthenticated (already bypass grpcauth). `Watch` is unimplemented.

Readiness checks (this replica):

| Service | Ready when |
|---------|------------|
| identity, chat, calls, moderation | Postgres ping |
| matching | Postgres; Valkey if the queue client is enabled |
| presence | Postgres and Valkey (ACL user `presence`) |
| profiles | Postgres; S3 `HeadBucket` if an object store is configured |
| gateway | gRPC health `SERVING` from identity, matching, profiles, calls, chat, moderation, presence |
| bff | process only |

Gateway dials peers with `health.DialGRPCHealth` (insecure, 1s timeout). A peer that is up but not ready reports `NOT_SERVING` (HTTP `503` body like `presence: 127.0.0.1:50057 not serving`), distinct from `connection refused`.

**Gateway readiness is strict:** every listed peer must be `SERVING`. Local `make dev-backend` starts **presence** (`:8088` / `:50057`) before gateway; rustfs must be up for profiles S3 or gateway stays unready.

## Consequences

- Killing Valkey or rustfs makes presence/profiles (and then gateway) unready without crashing the process.
- Operators should probe `/livez` for restarts and `/readyz` for load-balancer membership.

## Deferred

- Compose `healthcheck` on app containers (apps are not in compose yet).
- Kubernetes probe YAML in-repo.
