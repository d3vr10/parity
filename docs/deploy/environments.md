# Environments and branches

Parity uses **local Docker-backed dev** for day-to-day work and **one public cluster** for production. Infra repos still use the directory name `staging` (historical); that stack is what serves real users once you set `APP_HOST` and Cloudflare credentials.

## Git branches (`d3vr10/parity`)

| Branch | Role | Deploy |
|--------|------|--------|
| **`develop`** | Integration; feature work merges here. | **None** — CI only (tests, buf, frontend build, Atlas validate). |
| **`main`** | Production. Promote here after you verify on `develop` locally. | Push builds images to DOCR and (when wired) triggers **parity-infra** apply. |

Flow: work on `develop` → verify with Docker dev (below) → merge `develop` → `main` → cluster picks up new images.

Sibling repos (**parity-infra**, **parity-k8s**) stay on **`main`**; only the app repo uses `develop`.

## Local development (Docker + host processes)

Production ingress and DNS are **not** used in dev.

1. Copy `deploy/compose/.env.example` → `deploy/compose/.env` and set secrets.
2. `make dev-infra` — Postgres, Valkey, OTel stack (see `deploy/docs/runbook.md`).
3. Optional: `docker compose --project-directory deploy/compose up -d rustfs`, `make dev-coturn`.
4. `make dev-backend` — Go services on `127.0.0.1:8081–8088`.
5. `make frontend-dev` — Vite on `http://localhost:5173` (proxies API to gateway).

App containers are **not** required in Compose; infra-only Compose is intentional so laptops stay light.

## Public DNS (single source of truth: Terraform)

There is **no** real hostname in git until you set it in **parity-infra** (`app_host` / `APP_HOST` secret). Repos use the placeholder `staging.parity.example` only so kustomize and IngressRoute templates validate offline.

For production, pick one FQDN under your Cloudflare zone, e.g. `app.example.com`. The **same** name must flow through:

| Layer | What happens |
|-------|----------------|
| **Cloud stack** (`stacks/staging/cloud`) | `app_host` → tunnel ingress hostname, proxied **CNAME** to `{tunnel-id}.cfargotunnel.com`, SSL **full**, Always Use HTTPS. |
| **Cloud output** | `app_host`, `tunnel_token` → consumed by k8s stack (no token in git). |
| **K8s apply** | `render-staging.sh` patches Traefik `IngressRoute` `Host(\`…\`)` rules from `APP_HOST`. |
| **Vault bootstrap** | `APP_HOST` sets CORS / WebAuthn origins to `https://<app_host>`. |
| **ConfigMap `parity-edge`** | `app_host` in namespace `parity` for glue/config. |

After cloud apply, confirm in Cloudflare: **DNS** shows the proxied CNAME for your label (e.g. `app` → tunnel), and **Zero Trust → Tunnels** shows the connector (once k8s runs `cloudflared`).

**CI secrets (parity-infra):** `APP_HOST`, `CLOUDFLARE_*`, DO token, Spaces, kubeconfig — see `parity-infra/README.md`.

## Production deploy (from `main`)

1. Merge verified work to **`main`**.
2. **parity** workflow `staging` (name is legacy) builds and pushes `registry.digitalocean.com/parity-staging/parity-*`.
3. **parity-infra** cloud then k8s stacks apply with `IMAGE_TAG` / `APP_HOST` as configured.

See [staging.md](./staging.md) for repo layout and apply order.