# coolify-laravel-go

Monorepo for Coolify + [Laravel for Go](https://laravel.com/go/docs) tooling.

| Path | Purpose |
| --- | --- |
| [`example-app/`](example-app/) | Demo Laravel for Go application used to validate Coolify templates |
| [`coolify/`](coolify/) | Placeholder for the Coolify template / package |

## Working on the example app

```sh
cd example-app
cp .env.example .env   # if needed
go mod download
npm install
go run . migrate
npm run dev
```

See [`example-app/README.md`](example-app/README.md) for stack demos, production process contract, and exploration notes.
