# Laravel for Go example app

Public Posts CRUD demo built on [Laravel for Go](https://laravel.com/go/docs) (beta) to validate a Coolify template and explore the framework: queues, broadcasting/WebSockets, Inertia navigation, optional SSR, events, listeners, and console commands.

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

4. Open `http://localhost:8000`, then **Posts**.

### Optional realtime (Reverb)

```ini
BROADCAST_CONNECTION=reverb
REVERB_APP_ID=...
REVERB_APP_KEY=...
REVERB_APP_SECRET=...
```

```sh
go run . reverb:start
```

Keep `npm run dev` running so the queue worker can deliver broadcasts.

### Optional Inertia SSR

```ini
INERTIA_SSR=true
```

```sh
npm run build:ssr
npm run ssr   # node bootstrap/ssr/app.js
```

## What to exercise (Coolify / manual checklist)

| Capability | How to verify |
| --- | --- |
| Health | `GET /up` returns OK |
| Inertia navigation | Welcome → Posts → Create → Show → Edit without full page reloads (`<Link>` / `<Form>`) |
| CRUD + validation | Create/update/delete posts; empty create form shows field errors |
| Events + listeners | Creating a post logs `post created` (listener `LogPostCreated`) |
| Queues | New posts start with `processed_at` empty; after `queue:work`, Show/Index show **Processed by queue** |
| Broadcasting / WS | With Reverb: open Posts in two tabs; create a post in one — the other gets Echo notice and live prop refresh |
| Commands | `go run . posts:stats` prints `total` / `processed` / `pending` |
| Schedule | `posts:stats` is scheduled hourly (`commands/schedule.go`); run `go run . schedule:list` / `schedule:run` as needed |
| SSR | With `INERTIA_SSR=true` + SSR process, view source of `/posts` contains rendered markup (falls back to CSR if SSR is down) |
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

Coverage includes Posts CRUD, validation, queue dispatch + `ProcessPost` job, `PostCreated` / `PostProcessed` events, the listener, and `posts:stats`.

## Agent / Cursor helpers

- [`AGENTS.md`](AGENTS.md) — project layout and conventions
- [`.agents/skills/`](.agents/skills/) — task-specific skills (prefer these over guessing APIs)
- [`.cursor/rules/`](.cursor/rules/) — lean always-on + glob rules
- [`.cursorignore`](.cursorignore) / [`.cursorindexingignore`](.cursorindexingignore) — keep indexing cheap
- [`PROMPT.md`](PROMPT.md) — original request that produced this demo

## License

MIT — see [LICENSE.md](LICENSE.md).
