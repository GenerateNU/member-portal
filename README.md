# Member Portal

Go API (Huma on Fiber) and Postgres.

```
api/        Go API
scripts/    env setup
```

## Requirements

Go 1.27+, [Bun](https://bun.sh).

## Develop

```sh
bun run dev:api    # API on :8080
```

The first run creates `.env` from `.env.example` with `TEST_MODE=true`, which runs an embedded Postgres in `api/.devdata` when `DATABASE_URL` is empty. Delete `api/.devdata` to reset it. Set `TEST_MODE=false` and a `DATABASE_URL` to use your own Postgres.

API docs: http://localhost:8080/api/docs. Every rebuild writes the spec to `api/openapi.json`.

```sh
cd api && go test ./...
```

## Database

Goose migrations live in `api/internal/db/migrations`. Locally they run when the API starts. In production run them before starting the new version (`go run ./cmd/api migrate` with `DATABASE_URL` set), so a migration must work with the code that is already live.

