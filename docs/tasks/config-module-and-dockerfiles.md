# Task: YAML+env config loader and per-service Dockerfiles

**As-built (2026-11):** loader, Dockerfiles/bake, and sample YAML exist. Compose still has **infra only** (postgres, valkey, rustfs, coturn, otel, prometheus, jaeger, grafana) — no app services. Host stack: `make dev-backend`. Presence HTTP is `127.0.0.1:8088`. Health probes: [ADR-0002](../adr/0002-http-grpc-health-probes.md). Auth: [ADR-0001](../adr/0001-invite-passkey-oauth-auth.md). Avatars: [ADR-0003](../adr/0003-avatars-privacy-s3.md). Keep this file as the original brief; do not treat unchecked boxes as remaining work without checking git.

Hand this to an implementer. Do **not** add admin gRPC, change `parityctl` to call services, or wire new compose app services. This task is config plumbing plus images so compose/k8s can start soon.

## Goal

1. Replace ad-hoc `os.Getenv` in service `main` packages with a shared **config module**: YAML file + environment overlay, **env wins**.
2. Keep every **existing `PARITY_*` / `VALKEY_*` env name** working. Host scripts (`backend/scripts/run-week*.sh`, `dev-services.sh`) must still start the stack with no YAML file.
3. Add a **Dockerfile per binary** (Go services, `parityctl`, frontend). Do not expand `deploy/compose/docker-compose.yml` with app services in this PR unless a one-line comment is needed.

## Current code (read first)

- Shared env-only config: `backend/pkg/service/config.go` (`LoadConfig`, `DurationEnv`, `IntEnv`). Already used by every service `main`.
- Extra `os.Getenv` still lives in each `backend/services/*/cmd/*/main.go` (`PARITY_DATABASE_URL`, peer gRPC addrs, JWT, CORS, TURN, Valkey).
- Valkey: `backend/pkg/queuevalkey.LoadFromEnv` (`VALKEY_ADDR`, `VALKEY_USERNAME`, `VALKEY_PRESENCE_PASSWORD`, `PARITY_QUEUE_VALKEY_DISABLED`).
- `parityctl`: `backend/cmd/parityctl/main.go` talks **Postgres DSNs** (`PARITY_MATCHING_DATABASE_URL`, `PARITY_IDENTITY_DATABASE_URL`). Leave that behavior; only teach it the new loader.
- Compose today: **infra only** — postgres, valkey, rustfs, coturn, otel-collector, otel-edge, prometheus, jaeger, grafana (`deploy/compose/docker-compose.yml`). No app containers yet.
- Go version: **1.26.0** (`backend/go.work`). Modules use `replace` to sibling dirs under `backend/`. **Docker build context must be `backend/`** (or repo root with matching paths), not a single service folder.
- Frontend: Vite, `VITE_API_BASE` in `frontend/src/api/client.ts`.

### Default ports (keep)

| Process    | gRPC                         | HTTP                         |
|------------|------------------------------|------------------------------|
| matching   | `:50051` / `127.0.0.1:50051` | `:8086` host / `:8080` in-container default |
| identity   | `50052`                      | `8082`                       |
| calls      | `50053`                      | `8083`                       |
| moderation | `50054`                      | `8084`                       |
| profiles   | `50055`                      | `8085`                       |
| chat       | `50056`                      | `8087`                       |
| presence   | `50057`                      | `8088` host / `:8080` in-container default |
| gateway    | none                         | `8081`                       |

In containers bind `0.0.0.0` (`:50051`, `:8080`). Host scripts may keep `127.0.0.1`. Sample YAML for compose should use **compose DNS** (`identity:50052`, `postgres:5432`), not `127.0.0.1`.

## Config module

### Location

Extend `backend/pkg/service` (already depends on `gopkg.in/yaml.v3`). Do not create a new module unless replace-path churn is worse than adding files.

Suggested files:

- `backend/pkg/service/config.go` — shared `Base` struct + `Load[T]()`
- `backend/pkg/service/env.go` — `Env` interface
- `backend/pkg/service/file.go` — YAML read + merge
- `backend/pkg/service/config_test.go`

Optional: `backend/pkg/service/configdoc.md` is **not** required; this spec is enough.

### Env interface

```go
type Env interface {
	Get(key string) string          // missing → ""
	Lookup(key string) (string, bool)
}

type OSEnv struct{} // wraps os.LookupEnv

type MapEnv map[string]string // tests
```

Do not call `os.Getenv` from overlay logic except inside `OSEnv`. `queuevalkey` should take addresses from config passed by `main`, not keep a second env reader as the source of truth (it may keep `LoadFromEnv` as a thin wrapper for tests).

### Load order (required)

1. **Struct defaults** (Go zero values + `env:"...,default=..."` or explicit defaults in code).
2. **YAML file** if present.
3. **Environment** — non-empty env **overrides** YAML and defaults.
4. **Required fields** validated last (`PARITY_SERVICE_NAME` still required for services).

Unset env must **not** clobber YAML. Empty string in env **does** override (operator explicitly cleared it).

### File discovery

`PARITY_CONFIG` / `PARITY_CONFIG_FILE` (support both; same meaning).

If unset, try in order, first existing file wins:

1. `/etc/parity/config.yaml`
2. `./config.yaml` (process cwd)
3. no file → env+defaults only (today’s behavior)

Missing file is not an error unless the path was **explicitly** set.

### YAML shape

Use nested maps. **Do not** invent a parallel env vocabulary. Each YAML leaf maps to an **existing** env key (table below). Name outbound gRPC **`peers`**, not `clients` (clients confused people).

Shared base (every service):

```yaml
service: matching          # PARITY_SERVICE_NAME
log_level: info            # PARITY_LOG_LEVEL
listen:
  grpc: ":50051"           # PARITY_GRPC_ADDR
  http: ":8080"            # PARITY_HTTP_ADDR
otel_endpoint: ""          # OTEL_EXPORTER_OTLP_ENDPOINT
auth:
  private_key: /keys/matching.key.pem   # PARITY_SERVICE_PRIVATE_KEY
  registry: /keys/registry.yaml         # PARITY_SERVICE_REGISTRY
  allowlist: /keys/allowlist.yaml       # PARITY_GRPC_ALLOWLIST
database:
  url: postgres://matching:matching@postgres:5432/matching_db?sslmode=disable
  # PARITY_DATABASE_URL
peers:
  identity: identity:50052      # PARITY_IDENTITY_GRPC_ADDR
  profiles: profiles:50055      # PARITY_PROFILES_GRPC_ADDR
  moderation: moderation:50054  # PARITY_MODERATION_GRPC_ADDR
  matching: matching:50051      # PARITY_MATCHING_GRPC_ADDR
  calls: calls:50053            # PARITY_CALLS_GRPC_ADDR
  chat: chat:50056              # PARITY_CHAT_GRPC_ADDR
  presence: presence:50057      # PARITY_PRESENCE_GRPC_ADDR
valkey:
  addr: valkey:6379             # VALKEY_ADDR
  username: presence            # VALKEY_USERNAME
  password: ""                  # VALKEY_PRESENCE_PASSWORD  (prefer env in real deploys)
  disabled: false               # PARITY_QUEUE_VALKEY_DISABLED=1
```

Service-specific keys stay in the same file; unknown YAML keys must **error** (typos). Extra env keys are ignored.

Identity extras (already used):

- `PARITY_USER_JWT_PRIVATE_KEY`
- `PARITY_CORS_ORIGINS`
- `PARITY_WEBAUTHN_RP_ID`
- `PARITY_WEBAUTHN_ORIGIN`
- `PARITY_APP_ORIGIN`
- `PARITY_GOOGLE_CLIENT_ID` / `PARITY_GOOGLE_CLIENT_SECRET`
- `PARITY_SMTP_HOST` / `PARITY_SMTP_PORT` / `PARITY_SMTP_USER` / `PARITY_SMTP_PASS` / `PARITY_SMTP_FROM`

Calls/gateway TURN (already used in run scripts):

- `PARITY_TURN_SECRET`
- `PARITY_TURN_URLS`

`parityctl` YAML (DSN only; no admin RPC in this task):

```yaml
database:
  matching: postgres://matching:matching@postgres:5432/matching_db?sslmode=disable
  identity: postgres://identity:identity@postgres:5432/identity_db?sslmode=disable
```

Env: `PARITY_MATCHING_DATABASE_URL`, `PARITY_IDENTITY_DATABASE_URL`. Keep fallback `PARITY_DATABASE_URL` if it contains `matching` (current ctl behavior).

### Mapping implementation

Prefer **struct tags** so the table lives in code:

```go
type Base struct {
	ServiceName    string `yaml:"service"     env:"PARITY_SERVICE_NAME"`
	LogLevel       string `yaml:"log_level"   env:"PARITY_LOG_LEVEL" envDefault:"info"`
	GRPCAddr       string `yaml:"listen.grpc"` // see note
	...
}
```

Nested YAML vs flat env: either

- nested structs with `yaml:"listen"` / `env:"PARITY_GRPC_ADDR"` on the leaf, or
- a small explicit `envBindings` list in tests.

Do **not** auto-flatten `LISTEN_GRPC` into a new name. The env interface is the **legacy names**.

Suggested API:

```go
func Load[T any](e Env) (T, error)
```

`T` is the service struct embedding `service.Base`. Each service defines its struct next to `main` **or** in `internal/config` of that service.

Keep `LoadConfig() (Config, error)` as a wrapper around `Load[Base](OSEnv{})` so existing mains compile during the migration, then migrate mains in the same PR.

### Service mains

Replace remaining `os.Getenv` / local `envOr` in:

- `services/matching/cmd/matching`
- `services/identity/cmd/identity`
- `services/profiles/cmd/profiles`
- `services/chat/cmd/chat`
- `services/calls/cmd/calls`
- `services/moderation/cmd/moderation`
- `services/presence/cmd/presence`
- `services/gateway/cmd/gateway`
- `services/bff/cmd/bff` (stub; still load Base)
- `cmd/parityctl`

Admin helpers live in `cmd/parityctl` (`invite create`, `queue ls`, `penalties clear`, `suppressions clear`).

### Sample files

Add **checked-in samples** (no secrets):

- `deploy/config/matching.yaml`
- `deploy/config/gateway.yaml`
- one more (identity) is enough; others can wait or copy the same pattern.

Compose-oriented peer hostnames (`identity:50052`). Comment at top: copy and set `PARITY_CONFIG`. Passwords via env, not committed YAML.

### Tests (required)

- YAML only
- env overrides YAML
- unset env does not wipe YAML
- explicit empty env wipes YAML leaf
- missing optional file OK
- explicit missing `PARITY_CONFIG` path is error
- unknown YAML key is error
- `PARITY_SERVICE_NAME` required for `Base` when used by services

## Dockerfiles

### Layout (DRY, still one file per binary)

Canonical Go builder: `deploy/docker/go-service.Dockerfile`  
Bake file: `deploy/docker/docker-bake.hcl`  
Frontend: `frontend/Dockerfile` (its own Node+nginx stages)

Each Go binary **also** has a Dockerfile in its tree so `docker build -f <that file>` works. Those files are **symlinks** to `deploy/docker/go-service.Dockerfile` (Linux git symlinks). Default `SERVICE_PKG`/`BINARY` are passed by bake or `--build-arg`, not by duplicating stages.

| Image | Dockerfile | Context | `SERVICE_PKG` | `BINARY` |
|-------|------------|---------|---------------|----------|
| `parity-matching` | `backend/services/matching/Dockerfile` | `backend/` | `./services/matching/cmd/matching` | `matching` |
| `parity-identity` | `backend/services/identity/Dockerfile` | `backend/` | `./services/identity/cmd/identity` | `identity` |
| `parity-profiles` | `backend/services/profiles/Dockerfile` | `backend/` | `./services/profiles/cmd/profiles` | `profiles` |
| `parity-chat` | `backend/services/chat/Dockerfile` | `backend/` | `./services/chat/cmd/chat` | `chat` |
| `parity-calls` | `backend/services/calls/Dockerfile` | `backend/` | `./services/calls/cmd/calls` | `calls` |
| `parity-moderation` | `backend/services/moderation/Dockerfile` | `backend/` | `./services/moderation/cmd/moderation` | `moderation` |
| `parity-presence` | `backend/services/presence/Dockerfile` | `backend/` | `./services/presence/cmd/presence` | `presence` |
| `parity-gateway` | `backend/services/gateway/Dockerfile` | `backend/` | `./services/gateway/cmd/gateway` | `gateway` |
| `parity-bff` | `backend/services/bff/Dockerfile` | `backend/` | `./services/bff/cmd/bff` | `bff` |
| `parityctl` | `backend/cmd/parityctl/Dockerfile` | `backend/` | `./cmd/parityctl` | `parityctl` |
| `parity-web` | `frontend/Dockerfile` | `frontend/` | n/a | n/a |

Frontend `src/gen` is already in tree; context `frontend/` is enough.

### Shared Go Dockerfile

`deploy/docker/go-service.Dockerfile`:

```dockerfile
# syntax=docker/dockerfile:1
ARG GO_VERSION=1.26
FROM golang:${GO_VERSION}-bookworm AS build
WORKDIR /src
COPY go.work go.work.sum ./
COPY gen/go ./gen/go
COPY pkg ./pkg
COPY services ./services
COPY cmd ./cmd
ARG SERVICE_PKG
ARG BINARY
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/${BINARY} ${SERVICE_PKG}

FROM gcr.io/distroless/static-debian12:nonroot
ARG BINARY
COPY --from=build /out/${BINARY} /app
USER nonroot:nonroot
EXPOSE 8080 50051
ENTRYPOINT ["/app"]
```

Do **not** COPY `service-keys`, `.env`, or YAML with secrets.

Example one-off build:

```bash
docker build -f backend/services/matching/Dockerfile \
  --build-arg SERVICE_PKG=./services/matching/cmd/matching \
  --build-arg BINARY=matching \
  -t parity-matching:dev \
  backend
```

Bake targets for all Go images + `parityctl`. `make docker-build` runs `docker buildx bake -f deploy/docker/docker-bake.hcl`.

### Frontend Dockerfile

Multi-stage: Node 22 (match the lockfile if it pins otherwise) `npm ci && npm run build`, then `nginx:1.27-alpine`:

- serve `dist/`
- SPA fallback: `try_files $uri /index.html`
- no API proxy (gateway is a sibling service later)
- `ARG VITE_API_BASE` at build time, default empty (same-origin)
- `EXPOSE 80`

### Makefile

Add `docker-build` → bake. Optional per-service aliases are fine; do not paste eleven full `docker build` recipes.

### Verify

- `go test ./pkg/service/...` for merge rules.
- `go test` for each touched service module (existing tests).
- `docker build` at least **matching**, **gateway**, **parityctl**, **frontend** successfully.
- `matching` image: `docker run --rm parity-matching:dev` without `PARITY_SERVICE_NAME` exits non-zero (config required).
- Host: `make dev-backend` still works **without** YAML.

## Out of scope

- Admin RPCs; `parityctl` still uses SQL.
- Routing `parityctl` through gateway.
- Adding matching/gateway/etc. to `docker-compose.yml` (next task).
- Kubernetes manifests.
- Changing gRPC allowlist / keys layout.
- Secret management beyond “passwords stay in env”.

## Done when

- [ ] `pkg/service` loads YAML+env with tests.
- [ ] Service mains (and parityctl) use it; no stray `os.Getenv` for listed keys in those mains.
- [ ] Sample YAML under `deploy/config/`.
- [ ] Dockerfiles + bake; matching/gateway/parityctl/web images build.
- [ ] Existing env-only local scripts still boot.
