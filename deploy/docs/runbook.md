# Deploy runbook (snippets)

## Compose env

Copy `deploy/compose/.env.example` to `deploy/compose/.env` and set secrets there. Run Compose from the repo with `--project-directory deploy/compose` (see Makefile `dev-infra`) so `${VAR}` interpolation and `env_file: .env` resolve correctly.

## Valkey / presence

**Valkey down means everyone appears offline.** The presence service fails closed on Valkey errors; viewers see `OFFLINE_OR_HIDDEN` for all targets with no error surfaced.

`VALKEY_PRESENCE_PASSWORD` lives in `deploy/compose/.env`. The Valkey container substitutes it into `valkey/users.acl.template` at start. Export the same file when running the presence service on the host (e.g. `backend/scripts/dev-services.sh` sources it).
