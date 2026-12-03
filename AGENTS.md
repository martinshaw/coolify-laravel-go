# coolify-laravel-go

Monorepo for Coolify + Laravel for Go.

- App work lives under `example-app/` — load skills from `example-app/.agents/skills/` and prefer `example-app/AGENTS.md`.
- Coolify packaging lives under `coolify/` (Dockerfile, Compose, supervisord, deploy docs). Treat it as a **copy-out template** for other GitHub repos; document the flow in `coolify/README.md` and the root `README.md`.
- Standalone app: copy `coolify/`, connect Coolify to that repo. Monorepo demo: set `APP_PATH` to `example-app`.
- **Release tags** must match the `go.laravel.com` version in `example-app/go.mod` (currently `v0.1.1`). Bump the module, then tag the same version.
- Do not commit secrets (`.env`); keep placeholders in `.env.example` / `coolify/env.example` only.
