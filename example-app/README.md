# example-app

Laravel for Go demo app inside the `coolify-laravel-go` monorepo. Public Posts/Stack demos built on [Laravel for Go](https://laravel.com/go/docs) (beta) to validate a Coolify template and explore the framework: queues, broadcasting/WebSockets, Inertia navigation, optional SSR, events, listeners, and console commands.

Docs used while building: https://laravel.com/go/docs#meet-laravel

## Quick start (local)

1. Copy env and set secrets locally (never commit `.env`):

   ```sh
   cp .env.example .env
   # set APP_KEY (laravel key:generate), DATABASE_URL, and optional Reverb values
   ```

2. Install and migrate:

   ```sh
   go mod download
   npm install
   go run . migrate
   ```

3. Run the app (HTTP + queue worker + Vite):

   ```sh
   npm run dev
   ```

4. Open `http://localhost:8000`, then **Stack demos**.

### Dedicated stack demos

| Demo | URL | What it proves |
| --- | --- | --- |
| CRUD app | `/posts` | Inertia CRUD, validation, events/listeners, queued `ProcessPost` |
| SSR | `/demos/ssr` | `INERTIA_SSR` flag, SSR URL, unique marker for View Source checks |
| Reverb | `/demos/reverb` | Broadcast ping on public `demo` channel; Echo receives `.demo.ping` |
| Queue | `/demos/queue` | Dispatches `CompleteQueueRun`; status pending → running → completed (~2s) |

Hub page: `/demos`.

### Optional realtime (Reverb)

```ini
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=...
REVERB_APP_KEY=...
REVERB_APP_SECRET=...
```

```sh
go run . reverb:start
# or: laravel reverb:start
```

Keep `laravel dev` / `npm run dev` running so the **queue worker** can deliver broadcasts. Then open `/demos/reverb` (two tabs) and click **Broadcast ping**.

### Optional Inertia SSR

```ini
INERTIA_SSR=true
```

```sh
npm run build:ssr
npm run ssr   # node bootstrap/ssr/app.js
```

Open `/demos/ssr`, hard-refresh, and View Source for the `ssr-marker-…` string in the HTML.

## What to exercise (Coolify / manual checklist)

| Capability | How to verify |
| --- | --- |
| Health | `GET /up` returns OK |
| Dedicated SSR demo | `/demos/ssr` — enable SSR process; marker present in View Source |
| Dedicated Reverb demo | `/demos/reverb` — `laravel reverb:start` + broadcast ping appears live |
| Dedicated queue demo | `/demos/queue` — dispatch run; status completes while worker is up |
| Inertia navigation | Welcome → Stack demos → CRUD / SSR / Reverb / Queue without full page reloads |
| CRUD + validation | Stack demos → CRUD app; create/update/delete posts; empty create form shows field errors |
| Events + listeners | Creating a post logs `post created` (listener `LogPostCreated`) |
| Queues (Posts) | New posts start with `processed_at` empty; after worker runs, Show/Index show **Processed by queue** |
| Broadcasting (Posts) | With Reverb: two Posts tabs; create a post — live Echo notice + prop refresh |
| Commands | `go run . posts:stats` prints `total` / `processed` / `pending` |
| Schedule | `posts:stats` is scheduled hourly (`commands/schedule.go`); run `go run . schedule:list` / `schedule:run` as needed |
| API smoke | `GET /api/version` returns JSON with the framework version |

## Coolify process contract

This repo does **not** ship a Coolify template (that lives in your other project). The template should provision roughly:

| Process | Command / notes |
| --- | --- |
| Web | built `app` binary or `go run . serve` (health path `/up`) |
| Queue worker | `app queue:work` (broadcasts are queued by default) |
| Reverb (optional) | `app reverb:start` when `BROADCAST_CONNECTION=reverb` |
| SSR (optional) | `node bootstrap/ssr/app.js` after `npm run build:ssr` |
| Release | `app migrate` (and `npm run build` / `build:ssr`) |

Required env names are listed in [`.env.example`](.env.example). Inject secrets in Coolify; do not bake them into the image or git.

## Tests

```sh
go test ./...
# or
go test ./tests/feature -run Posts
```

Coverage includes Posts CRUD, validation, queue dispatch + `ProcessPost` / `CompleteQueueRun` jobs, demo Reverb pings, `PostCreated` / `PostProcessed` events, the listener, `posts:stats`, and the `/demos/*` pages.

## Agent / Cursor helpers

- [`AGENTS.md`](AGENTS.md) — project layout and conventions
- [`.agents/skills/`](.agents/skills/) — task-specific skills (prefer these over guessing APIs)
- [`.cursor/rules/`](.cursor/rules/) — lean always-on + glob rules
- [`.cursorignore`](.cursorignore) / [`.cursorindexingignore`](.cursorindexingignore) — keep indexing cheap
- [`PROMPT.md`](PROMPT.md) — original request that produced this demo

## License

MIT — see [LICENSE.md](LICENSE.md).
