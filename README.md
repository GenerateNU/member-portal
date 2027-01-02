# Member Portal

React + Vite frontend, Go API (Huma on Fiber, GORM), Postgres (local in development, [Neon](https://neon.com) in production). Deploys to Cloudflare Workers. Sign-in uses Generate portal (portal.generatenu.com) accounts.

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

The first run creates `.env` from `.env.example` with `TEST_MODE=true`, which skips auth (every request is `dev@generatenu.test`), and seeds sample users. While `DATABASE_URL` is empty, the API runs an embedded Postgres in `api/.devdata`; delete that folder to reset it. No Neon or Supabase account is needed. Set `TEST_MODE=false` to test real sign-in, which needs the portal values from `.env.example`.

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

Accounts belong to the Generate portal, which uses Supabase for sign-in; none of our data is stored there. The frontend signs in against that project and sends the access token as a bearer token. The API verifies it against the project's JWKS. Wrap a route in `middleware.WithAuth(...)` and read the caller with `auth.UserFromContext(ctx)`.

Access is granted per user as capabilities (e.g. `finance_dashboard`) with optional modifiers (e.g. `manage_claims`), which only count while the capability is held. Portal roles are ignored.

- Define capabilities in `api/internal/capability/catalog.go`; grants live in `capability_grants`.
- A requirement is a capability (`capability.FinanceDashboard`) or a capability with a modifier (`capability.FinanceDashboard.WithModifier(capability.ManageClaims)`). Guard routes with `middleware.WithCapability(op, req)` / `middleware.WithAnyCapability(op, reqs...)`, check inside handlers with `h.requireCapability(ctx, req)`, or test a set with `set.Has(req)`.
- Only `access_admin` and `grant_any_capability` can grant or revoke capabilities, and either can grant or revoke any of them. Holding a capability does not let you hand it on.
- Any account that hasn't expired can list members, expired ones included, and open their profiles. Only those with a capability that edits members see NUIDs, Supabase IDs and grant details.
- Expired accounts (`users.expires_at`) hold no capabilities. `edit_account_expiry` sets the date, but nobody can change their own.
- Roles (`users.role`: member, lead, chief, director, executive director) grant no capabilities, except those with `GrantedFromRole` in the catalog, and that executive directors hold `access_admin` until their account expires. `edit_roles` sets them.
- `manage_branches` lets someone set branches, and `manage_teams` lets them create teams in the branches they can edit and set the team of anyone they can edit, their own included. Members are granted both on becoming a chief or above (`GrantedFromRole` in the catalog), and each can be granted or revoked like any other. Dropping below chief removes them, unless a member granted them by hand.
- Roles do rank people, in that order. Nobody can edit a member ranked above them (role, branch, team, expiry or capabilities) or give anyone a role above their own; members of equal rank can edit each other. People can also only edit members of their own branch, unless they hold `edit_all_branches`, which does nothing without a capability to edit something. `access_admin`, and so every executive director, is exempt from both. New edit endpoints must call `h.requireCanEdit(ctx, userID)`.
- Each member can have a branch (`users.branch`, from the `branches` table, which also holds each one's name and color; add or change them with a migration) and a team (from the `teams` table). A team belongs to one branch, semester and year, and its name is unique within them. Members can only be on a team of their own branch, so changing branch takes them off their team.
- `access_admin`, and so every executive director, can put anyone in any branch, and so can holders of both `manage_branches` and `edit_all_branches`, within the ranking above. Others with `manage_branches` can only add people without a branch to their own, or remove people from it, and can't change their own branch.
- `ALWAYS_ADMIN_EMAILS` (comma-separated emails, set in the environment, not the database) always hold `access_admin` and are the only accounts that never expire: they can't be given an expiry, and any stray `expires_at` on them is ignored. Members granted `access_admin` or `grant_any_capability` can expire like anyone else.

## Finance

Members request orders and reimbursements at `/requests` (labelled FinOps in the app); finance reviews them at `/finance` and manages budgets at `/finance/budgets`.

- Everyone holds `request_funds`. Its modifier is `view_all_orders`.
- A budget has an optional branch, an optional team name and a lowest role. Members and leads can charge budgets of their own team, chiefs and directors those of every team in their branch. A budget without a team is open to its whole branch, and one without a branch to every branch, always from the lowest role up. `finance_dashboard` and `access_admin` can charge any active budget.
- A budget's team matches by name, ignoring case, in any semester. Renaming a team means renaming it on its budgets too.
- `finance_dashboard` sees every request and budget. Add `manage_claims` to change statuses and `manage_budgets` to edit budgets and settings. Nobody can review their own request.
- Orders and reimbursements share `finance_requests`; every status change and edit is kept in `finance_request_events`. Requesters can edit or cancel until finance decides. Money is stored in cents.
- Orders and reimbursements are never deleted; a database trigger refuses it. Finance archives finished ones, which hides them from lists but keeps them in budget totals.
- Receipts are stored in Google Drive, up to 5 MB each after the browser compresses them. Postgres (`finance_receipts`) keeps only their Drive IDs. Image and PDF receipts print with the voucher.
- A budget's spent amount counts approved, ordered, arrived and paid requests.
- CSV exports link each request to the member portal at `MEMBER_PORTAL_URL`; the link is blank while that is unset.
- Orders show a preview of their product page. The API fetches it, refusing addresses that aren't public. Some stores block this, and their orders show only the link.
- Slack is optional. Set `SLACK_BOT_TOKEN` and `SLACK_FINANCE_CHANNEL_ID` (required with the token), and `MEMBER_PORTAL_URL` for links, to notify finance of requests ready for review and requesters of status changes.

### Google Drive

Each reimbursement gets its own folder, created with its first receipt. Anyone with a folder's link can view and edit it. Files added directly in Drive don't appear in the app.

Set `GOOGLE_DRIVE_RECEIPTS_FOLDER_ID` to the parent folder's ID (the end of its URL) and `GOOGLE_DRIVE_CREDENTIALS_JSON` to one of:

- **A service account key**, when the parent folder is in a Workspace shared drive. Add the service account to the shared drive as a content manager. It can't upload to a regular folder, because service accounts have no storage.
- **An `authorized_user` file**, for a regular Google account that owns the parent folder. Create a desktop OAuth client, publish its consent screen (in testing mode, access expires after 7 days), sign in as that account with `gcloud auth application-default login --client-id-file=client.json --scopes=https://www.googleapis.com/auth/drive,https://www.googleapis.com/auth/cloud-platform`, then use the file it writes.

Sharing outside the organization must be allowed, or creating folders fails. Without credentials, development stores receipts in `api/.devdata/receipts` and production refuses uploads.

## Database

Goose migrations live in `api/internal/db/migrations`. Locally they run when the API starts. Production is a Neon database; use its direct connection string, not the `-pooler` one. There they run as a deploy step (`bun run migrate:production`, part of `deploy:api`) before the new image ships, so a migration must work with the code that is already live.

## Deploy

```sh
cd api/worker && bunx wrangler login && bunx wrangler secret put DATABASE_URL
# Set PRODUCTION_DATABASE_URL in .env to the same URL; deploy:api migrates it first.
bun run deploy     # or deploy:api / deploy:web
```

Production vars are in `api/worker/wrangler.jsonc`. Set `MEMBER_PORTAL_URL` there to the address members open. For Slack, set `SLACK_FINANCE_CHANNEL_ID` there and run `bunx wrangler secret put SLACK_BOT_TOKEN` in `api/worker`. For receipts, set `GOOGLE_DRIVE_RECEIPTS_FOLDER_ID` there and run `bunx wrangler secret put GOOGLE_DRIVE_CREDENTIALS_JSON`.
