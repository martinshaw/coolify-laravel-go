# Coolify + Laravel for Go

Deploy packaging for [Laravel for Go](https://laravel.com/go/docs) on [Coolify](https://coolify.io), inspired by Coolify’s [Laravel (PHP) guide](https://coolify.io/docs/applications/framework-examples/php/laravel).

This directory is a **reusable template**. Copy it into any Laravel for Go GitHub repo and point Coolify at **that** repo. The demo that validates the template lives in [`../example-app`](../example-app) inside this monorepo.

| You want to… | Do this |
| --- | --- |
| Host your own Laravel for Go site | [Use with a separate GitHub repo](#use-with-a-separate-github-repo) |
| Validate packaging via `example-app` | [Deploy this monorepo](#deploy-this-monorepo-example-app) |

## What you get

| Piece | Role |
| --- | --- |
| [`Dockerfile`](Dockerfile) | Multi-stage build: Vite assets → Go binary → runtime with supervisord + Node (SSR) |
| [`docker-compose.yml`](docker-compose.yml) | **Recommended** all-in-one app container + Postgres + Redis |
| [`docker-compose.split.yml`](docker-compose.split.yml) | Optional: web / queue / scheduler / reverb / ssr as separate services |
| [`supervisor/`](supervisor/) | Process definitions for web, queue, scheduler, Reverb, Inertia SSR |
| [`scripts/start.sh`](scripts/start.sh) | Migrations + enable optional workers from env flags |
| [`env.example`](env.example) | Coolify environment variable checklist |

### Processes (all-in-one)

| Process | Command | Default |
| --- | --- | --- |
| Web | `./app serve` (`SERVER_HOST=0.0.0.0`, port `8000`) | always on |
| Queue | `./app queue:work` | `ENABLE_QUEUE=true` |
| Scheduler | `./app schedule:work` | `ENABLE_SCHEDULER=true` |
| Reverb | `./app reverb:start` (port `8080`) | `ENABLE_REVERB=false` |
| Inertia SSR | `node bootstrap/ssr/app.js` | `INERTIA_SSR=false` (build with `BUILD_SSR=true`) |
| Migrate | `./app migrate --force` on boot | `RUN_MIGRATIONS=true` |

Health check: `GET /up`.

---

## Use with a separate GitHub repo

Coolify builds from the Git repository you connect. It does **not** pull `coolify/` from this monorepo automatically. Vend the template into your application repo, then create the Coolify resource from that repo’s URL.

### 1. Copy the template

```sh
# from a clone of coolify-laravel-go
cp -R coolify /path/to/your-laravel-go-repo/coolify
cd /path/to/your-laravel-go-repo
git add coolify
git commit -m "Add Coolify Laravel for Go deploy packaging"
git push
```

Your app repo should look roughly like:

```text
your-app/                 # Laravel for Go app at repo root
  go.mod
  package.json
  main.go
  bootstrap/
  ...
  coolify/                # copied from this monorepo
    Dockerfile
    docker-compose.yml
    ...
```

### 2. Point the build at the repo root

This monorepo sets `APP_PATH: example-app` because the demo is nested. A typical site has the app at `.`.

In `coolify/docker-compose.yml` (and `docker-compose.split.yml` if you use it), change:

```yaml
build:
  context: ..
  dockerfile: coolify/Dockerfile
  args:
    APP_PATH: .          # was example-app
```

Optional: change the Dockerfile default as well:

```dockerfile
ARG APP_PATH=.
```

Keep `context: ..` while Compose lives under `coolify/` — Coolify Base Directory `/` resolves the Compose file at `/coolify/docker-compose.yml`, and `context: ..` is the repository root.

### 3. Prepare the application

| Requirement | Why |
| --- | --- |
| `SERVER_HOST=0.0.0.0` in production | Container must accept proxy traffic (default bind is loopback) |
| Trust proxy CIDRs in `bootstrap/app.go` (`m.Proxies`) | Correct HTTPS URLs and client IPs behind Coolify |
| Health route `/up` | Coolify / Compose health checks (Laravel for Go default) |
| Secrets only in Coolify | Use [`env.example`](env.example); never commit `.env` |

Example proxy trust (Docker / Coolify networks):

```go
m.Proxies = []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}
```

Generate an app key locally and paste it into Coolify:

```sh
go run . key:generate --show
# or, after a local build: ./app key:generate --show
```

### 4. Create the Coolify application from *your* repo

1. Coolify → **New Resource → Resource from a Git repository**.
2. Select **your** application’s GitHub repo (not `coolify-laravel-go`).
3. Build strategy: **Docker Compose**.
4. **Base Directory**: `/`
5. **Docker Compose Location**: `/coolify/docker-compose.yml`
6. Environment Variables — start from [`env.example`](env.example); set at least `APP_KEY` and `APP_URL` (or rely on `SERVICE_URL_APP_8000`).
7. **Domains**: service **`app`**, internal port **`8000`**. For Reverb, a second domain on port **`8080`**.
8. Deploy.

You do not need this monorepo connected in Coolify for production sites.

### 5. Optional layout: flat files at repo root

If you prefer no `coolify/` subdirectory, move `Dockerfile`, Compose files, `supervisor/`, and `scripts/` to the repo root, set Compose `context: .` and `dockerfile: Dockerfile`, and point Coolify’s Dockerfile/Compose paths at `/`. Behavior is the same.

---

## Deploy this monorepo (`example-app`)

Use this path only to validate the template against the bundled demo.

1. Coolify → Git resource → **this** `coolify-laravel-go` repository.
2. Build strategy: **Docker Compose**.
3. **Base Directory**: `/`
4. **Docker Compose Location**: `/coolify/docker-compose.yml` (leave `APP_PATH: example-app`).
5. Set `APP_KEY`, domain → service **`app`** port **`8000`**.
6. Deploy and use the [verification checklist](#verification-checklist-example-app).

---

## Deploy with Docker Compose (details)

Mirrors Coolify’s “all-in-one container” Laravel PHP approach, with Compose supplying database and Redis.

Coolify generates `SERVICE_USER_POSTGRES` / `SERVICE_PASSWORD_POSTGRES` from the Compose file. The app’s `DATABASE_URL` points at the bundled `postgres` service by default.

### Optional: Reverb

```ini
ENABLE_REVERB=true
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=...
REVERB_APP_KEY=...
REVERB_APP_SECRET=...
REVERB_HOST=<reverb public hostname>
REVERB_PORT=443
REVERB_SCHEME=https
```

Set matching **build args** so Echo is compiled correctly (Vite inlines `VITE_*` at build time):

```ini
VITE_REVERB_APP_KEY=<same as REVERB_APP_KEY>
VITE_REVERB_HOST=<same as REVERB_HOST>
VITE_REVERB_PORT=443
VITE_REVERB_SCHEME=https
BUILD_SSR=false
```

Redeploy after changing `VITE_*` so the frontend rebuilds.

### Optional: Inertia SSR

```ini
BUILD_SSR=true
INERTIA_SSR=true
INERTIA_SSR_URL=http://127.0.0.1:13714
```

`BUILD_SSR` must be `true` at image build time so `bootstrap/ssr/` is produced. At runtime, supervisord starts `node bootstrap/ssr/app.js` when `INERTIA_SSR=true`.

### Cache / queue / database knobs

| Concern | Default in Compose | How to change |
| --- | --- | --- |
| Database | Bundled Postgres 17 via `DATABASE_URL` | Edit Compose to `${DATABASE_URL}` and point at a Coolify Postgres/MySQL resource |
| Cache | `CACHE_STORE=redis` → bundled Redis | Set `CACHE_STORE=database` (or another supported store) |
| Queue | `QUEUE_CONNECTION=redis` | Set `QUEUE_CONNECTION=database` or external Redis `REDIS_URL` |
| Session | `SESSION_DRIVER=database` | Or `redis` when sharing Redis |

Redis URL defaults to `redis://redis:6379`. Override with `REDIS_URL` for an external Coolify Redis/KeyDB resource.

## Deploy with Dockerfile only

Use this when Postgres and Redis are **separate Coolify resources** (same pattern as the PHP Laravel env section).

1. New Git resource → **your** app repo → Build strategy **Dockerfile**.
2. **Base Directory**: `/`
3. **Dockerfile Location**: `/coolify/Dockerfile`
4. **Ports Exposes**: `8000` (add `8080` when Reverb is enabled)
5. Build args: `APP_PATH=.` (or `example-app` in this monorepo), plus `BUILD_SSR` / `VITE_REVERB_*` as needed
6. Environment (minimum):

```bash
APP_ENV=production
APP_DEBUG=false
APP_KEY=
APP_URL=https://your-domain
SERVER_HOST=0.0.0.0
SERVER_PORT=8000

DATABASE_URL=postgres://user:pass@host:5432/laravel
REDIS_URL=redis://host:6379

CACHE_STORE=redis
QUEUE_CONNECTION=redis
SESSION_DRIVER=database

RUN_MIGRATIONS=true
ENABLE_QUEUE=true
ENABLE_SCHEDULER=true
ENABLE_REVERB=false
INERTIA_SSR=false
```

Create the database and Redis resources in Coolify first, then paste their connection strings.

## Split process Compose

[`docker-compose.split.yml`](docker-compose.split.yml) runs web, queue, scheduler, reverb, and SSR as separate services from the same image. Use it when you want to scale workers independently. Point Coolify’s Compose location at `/coolify/docker-compose.split.yml`, domain → service **`web`** port `8000`, and Reverb domain → service **`reverb`** port `8080`.

When SSR is a separate service, set:

```ini
INERTIA_SSR=true
INERTIA_SSR_URL=http://ssr:13714
BUILD_SSR=true
```

Remember to set `APP_PATH: .` in the split file when using a standalone app repo.

## Local image smoke test

From the **monorepo** root:

```sh
docker build -f coolify/Dockerfile \
  --build-arg APP_PATH=example-app \
  --build-arg BUILD_SSR=false \
  -t coolify-laravel-go:local .

docker compose -f coolify/docker-compose.yml up --build
```

From a **standalone app** repo (after copying `coolify/` and setting `APP_PATH=.`):

```sh
docker build -f coolify/Dockerfile \
  --build-arg APP_PATH=. \
  --build-arg BUILD_SSR=false \
  -t my-laravel-go:local .

docker compose -f coolify/docker-compose.yml up --build
```

Generate an `APP_KEY` before the app container will boot cleanly:

```sh
go run . key:generate --show
```

## Verification checklist (`example-app`)

| Check | Expect |
| --- | --- |
| `GET /up` | 200 |
| `/demos/queue` | Job completes while queue worker runs |
| `/demos/reverb` | Live ping when Reverb + `BROADCAST_CONNECTION=reverb` |
| `/demos/ssr` | SSR marker in View Source when SSR enabled |
| `/posts` | CRUD + queued `ProcessPost` |
| Logs | `posts:stats` hourly via `schedule:work` |

For your own site, replace demo URLs with your health check, queue, and realtime smoke tests.
