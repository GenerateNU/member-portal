# Member Portal

React + Vite frontend, Go API (Huma on Fiber), Postgres. Deploys to Cloudflare Workers. Sign-in uses Generate portal (portal.generatenu.com) accounts.

```
api/        Go API; worker/ fronts it as a Cloudflare Container
frontend/   Vite app; worker/ serves assets and proxies /api/* to the API Worker
scripts/    codegen and env setup
```

## Requirements

Go 1.27+, [Bun](https://bun.sh). Deploying also needs Docker with `buildx` and a Cloudflare Workers Paid plan.

## Develop

```sh
bun install
bun run dev        # API on :8080 + Vite on :5173 (or dev:api / dev:web)
```

The first run creates `.env` from `.env.example` with `TEST_MODE=true`, which skips auth (every request is `dev@generatenu.test`), seeds sample users, and runs an embedded Postgres in `api/.devdata` when `DATABASE_URL` is empty. Delete `api/.devdata` to reset it. Set `TEST_MODE=false` and a `DATABASE_URL` to test real sign-in.

In test mode, the floating **Dev** button switches between accounts with different roles and capabilities, and shows the signed-out, expired, loading and error screens. It is left out of production builds. The code lives in `frontend/src/devtools` and `api/internal/devtools`; the latter's package comment says how to remove it.

API docs: http://localhost:8080/api/docs

```sh
bun run typecheck
bun run build
cd api && go test ./...
```

## API types

`bun run gen` writes `api/openapi.json` from the Huma routes and generates the typed client and TanStack Query helpers in `frontend/src/api/gen/` ([Hey API](https://heyapi.dev)). `bun run dev` reruns it on every Go rebuild. Don't edit `gen/`; import from `frontend/src/api/client.ts`.

## Auth and access

The frontend signs in against the portal's Supabase project and sends the access token as a bearer token. The API verifies it against the project's JWKS. Wrap a route in `middleware.WithAuth(...)` and read the caller with `auth.UserFromContext(ctx)`.

Access is granted per user as capabilities (e.g. `finance_dashboard`) with optional modifiers (e.g. `manage_claims`), which only count while the capability is held. Portal roles are ignored.

- Define capabilities in `api/internal/capability/catalog.go`; grants live in `capability_grants`.
- A requirement is a capability (`capability.FinanceDashboard`) or a capability with a modifier (`capability.FinanceDashboard.WithModifier(capability.ManageClaims)`). Guard routes with `middleware.WithCapability(op, req)` / `middleware.WithAnyCapability(op, reqs...)`, check inside handlers with `h.requireCapability(ctx, req)`, or test a set with `set.Has(req)`.
- Only `access_admin` and `grant_any_capability` can grant or revoke capabilities, and either can grant or revoke any of them. Holding a capability does not let you hand it on.
- Capabilities marked `Default` in the catalog are granted to every account when it is created, and can be revoked like any other. Existing accounts are not backfilled.
- `view_members` is a default: it lists active members and opens their profiles. Anyone with a capability that edits members can do that without it, and only they see NUIDs, Supabase IDs and grant details.
- `view_all_members` shows expired accounts too. Only it and `access_admin` do: being able to edit members is not enough.
- Expired accounts (`users.expires_at`) hold no capabilities. `edit_account_expiry` sets the date, but nobody can change their own.
- Roles (`users.role`: member, lead, chief, director, executive director) grant no capabilities, except those with `GrantedFromRole` in the catalog, and that executive directors hold `access_admin` until their account expires. `edit_roles` sets them.
- `manage_branches` lets someone set branches, and `manage_teams` lets them create teams in the branches they can edit and set the team of anyone they can edit, their own included. Members are granted both, and `view_all_members`, on becoming a chief or above (`GrantedFromRole` in the catalog), and each can be granted or revoked like any other. Either also lets them see active members. Dropping below chief removes them, unless a member granted them by hand.
- Roles do rank people, in that order. Nobody can edit a member ranked above them (role, branch, team, expiry or capabilities) or give anyone a role above their own; members of equal rank can edit each other. People can also only edit members of their own branch, unless they hold `edit_all_branches`, which does nothing without a capability to edit something. `access_admin`, and so every executive director, is exempt from both. New edit endpoints must call `h.requireCanEdit(ctx, userID)`.
- Each member can have a branch (`users.branch`, from the `branches` table, which also holds each one's name and color; add or change them with a migration) and a team (from the `teams` table). A team belongs to one branch, semester and year, and its name is unique within them. Members can only be on a team of their own branch, so changing branch takes them off their team.
- `access_admin`, and so every executive director, can put anyone in any branch, and so can holders of both `manage_branches` and `edit_all_branches`, within the ranking above. Others with `manage_branches` can only add people without a branch to their own, or remove people from it, and can't change their own branch.
- `ALWAYS_ADMIN_EMAILS` (comma-separated emails, set in the environment, not the database) always hold `access_admin` and are the only accounts that never expire: they can't be given an expiry, and any stray `expires_at` on them is ignored. Members granted `access_admin` or `grant_any_capability` can expire like anyone else.

## Database

Goose migrations live in `api/internal/db/migrations`. Locally they run when the API starts. In production they run as a deploy step (`bun run migrate:production`, part of `deploy:api`) before the new image ships, so a migration must work with the code that is already live.

## Deploy

```sh
cd api/worker && bunx wrangler login && bunx wrangler secret put DATABASE_URL
# Set PRODUCTION_DATABASE_URL in .env to the same URL; deploy:api migrates it first.
bun run deploy     # or deploy:api / deploy:web
```

Production vars are in `api/worker/wrangler.jsonc`.
