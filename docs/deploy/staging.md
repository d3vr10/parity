# Production cluster (infra path: `staging`)

App images: **`main`** branch on this repo. Cloud + Helm operators: **parity-infra**. Manifests: **parity-k8s**.

Local verification happens on **`develop`** with Docker Compose + `make dev-*` — see [environments.md](./environments.md).

Budget: one `s-4vcpu-8gb` DOKS node. No Prometheus. Public HTTPS via Cloudflare Tunnel (Always Use HTTPS). Traefik is ClusterIP; IngressRoutes are `websecure` only.

## Public hostname

Set **`app_host`** in `parity-infra/stacks/staging/cloud/terraform.tfvars` (and **`APP_HOST`** in GitHub Actions secrets for infra). That value drives Cloudflare DNS, tunnel ingress, Traefik `Host()` rules, and Vault app origins. Placeholder in git: `staging.parity.example` until you configure your zone.

## Apply order

1. `parity-infra/stacks/staging/cloud` (DOKS, Spaces, Cloudflare tunnel + DNS).
2. Push images from **`main`** (`registry.digitalocean.com/parity-staging`).
3. `parity-infra/stacks/staging/k8s` with `TF_VAR_k8s_repo_path` pointing at a `parity-k8s` checkout.

See `parity-infra/README.md` and `parity-k8s/README.md`.
