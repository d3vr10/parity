# Staging

App images: this repo. Cloud + Helm operators: **parity-infra**. Manifests: **parity-k8s**.

Budget: one `s-4vcpu-8gb` DOKS node. No Prometheus. Public HTTPS via Cloudflare Tunnel (Always Use HTTPS). Traefik is ClusterIP; IngressRoutes are `websecure` only.

## Apply order

1. `parity-infra/stacks/staging/cloud` (DOKS, Spaces, Cloudflare tunnel + DNS). Placeholder Cloudflare vars until you set real tokens.
2. Push images from this repo (`registry.digitalocean.com/parity-staging`).
3. `parity-infra/stacks/staging/k8s` with `TF_VAR_k8s_repo_path` pointing at a `parity-k8s` checkout.

See `parity-infra/README.md` and `parity-k8s/README.md`.
