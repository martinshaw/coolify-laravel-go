# Coolify + Laravel for Go

Monorepo for [Coolify](https://coolify.io) packaging + a demo [Laravel for Go](https://laravel.com/go/docs) app.

| Path | Purpose |
| --- | --- |
| [`coolify/`](coolify/) | **Reusable** Docker / Compose / supervisord template to host any Laravel for Go site on Coolify |
| [`example-app/`](example-app/) | Demo app used to develop and validate that template |

Coolify should usually point at **your application’s GitHub repo** (after you copy `coolify/` into it), not at this monorepo. Use this repo to try the stack and to copy the template from.

## Use `coolify/` on a separate Laravel for Go repo

Full steps: **[`coolify/README.md`](coolify/README.md#use-with-a-separate-github-repo)**.

Short version:

1. Copy this folder into the other repo and commit it:

   ```sh
   cp -R coolify /path/to/your-app/coolify
   ```

2. In that repo, set `APP_PATH` to `.` in `coolify/docker-compose.yml` (and `docker-compose.split.yml` if you use it) — a normal Laravel for Go app has `go.mod` at the repo root, not under `example-app/`.

3. Ensure the app listens on all interfaces in production (`SERVER_HOST=0.0.0.0`) and trusts Coolify/Docker proxies in `bootstrap/app.go`.

4. In Coolify, create a resource from **your** GitHub repository (not this monorepo):
   - Build strategy: **Docker Compose**
   - Base Directory: `/`
   - Compose file: `/coolify/docker-compose.yml`
   - Set `APP_KEY`, domain → service `app` port `8000`
   - Deploy

Env checklist: [`coolify/env.example`](coolify/env.example).

## Deploy *this* monorepo (template validation)

To exercise the demo against Coolify using this repository:

1. Git resource → this repo → **Docker Compose**
2. Base Directory `/`, Compose file `/coolify/docker-compose.yml` (`APP_PATH` stays `example-app`)
3. Set `APP_KEY`, domain → service `app` port `8000`
4. Deploy and hit `/up`, `/demos/*`, `/posts`

Details, Reverb/SSR toggles, Dockerfile-only and split Compose: [`coolify/README.md`](coolify/README.md).

## CI

GitHub Actions [`.github/workflows/test.yml`](.github/workflows/test.yml) runs on pushes and PRs to `master`:

- `example-app`: `go vet ./...` and `go test ./...` (Postgres service)
- `example-app`: `npm ci` + `npm run types:check`

## Local development (example-app)

```sh
cd example-app
cp .env.example .env   # if needed
go mod download
npm install
go run . migrate
npm run dev
```

See [`example-app/README.md`](example-app/README.md) for stack demos, the production process contract, and exploration notes.
