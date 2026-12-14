# Coolify + Laravel Go

Monorepo for [Coolify](https://coolify.io) packaging + a demo [Laravel Go](https://laravel.com/go/docs) app.

| Path | Purpose |
| --- | --- |
| [`coolify/`](coolify/) | **Reusable** Docker / Compose / supervisord template to host any Laravel Go site on Coolify |
| [`example-app/`](example-app/) | Demo app used to develop and validate that template |

<<<<<<< Updated upstream
**Releases:** tags match the targeted Laravel for Go module version in `example-app/go.mod` (currently `v0.3.0`).
=======
**Releases:** tags match the targeted Laravel Go module version in `example-app/go.mod` (currently `v0.1.1`).
>>>>>>> Stashed changes

Coolify should usually point at **your application’s GitHub repo** (after you copy `coolify/` into it), not at this monorepo. Use this repo to try the stack and to copy the template from.

## Use `coolify/` on a separate Laravel Go repo

Full steps: **[`coolify/README.md`](coolify/README.md#use-with-a-separate-github-repo)**.

Short version:

1. Copy the `coolify/` directory into your app’s repo and commit it:

   ```sh
   cp -R coolify /path/to/your-app/coolify
   ```

2. In your app’s `bootstrap/app.go`, trust Coolify/Docker proxies ([why / what to paste](coolify/README.md#listening-and-proxies-behind-coolify)).

3. In Coolify, create a resource from **your** GitHub repository (not this monorepo):
   - Build strategy: **Docker Compose**
   - Base Directory: `/`
   - Compose file: `/coolify/docker-compose.yml`
   - Set `APP_KEY`, domain → service `app` port `8000`
   - Deploy

Env checklist: [`coolify/env.example`](coolify/env.example).

## Deploy *this* monorepo (template validation)

1. Set `APP_PATH: example-app` in `coolify/docker-compose.yml` (and `docker-compose.split.yml` if used).
2. Git resource → this repo → **Docker Compose**
3. Base Directory `/`, Compose file `/coolify/docker-compose.yml`
4. Set `APP_KEY`, domain → service `app` port `8000`
5. Deploy and hit `/up`, `/demos/*`, `/posts`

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
