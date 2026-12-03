# coolify-laravel-go

Monorepo for Coolify + Laravel for Go.

- App work lives under `example-app/` — load skills from `example-app/.agents/skills/` and prefer `example-app/AGENTS.md`.
- Coolify packaging lives under `coolify/` (Dockerfile, Compose, supervisord, deploy docs). Treat it as a **copy-out template** for other GitHub repos; document the flow in `coolify/README.md` and the root `README.md`.
- When adapting for a standalone app repo: copy `coolify/`, set Compose/Dockerfile `APP_PATH` to `.`, connect Coolify to that app’s repo (not this monorepo).
- Do not commit secrets (`.env`); keep placeholders in `.env.example` / `coolify/env.example` only.
