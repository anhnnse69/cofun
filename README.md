# CoFun

Study-first MVP monorepo. Source of truth is [`docs/`](./docs/README.md).

**Foundation milestone: `v0.1.0-foundation`** (skeleton only — no business logic, auth, or feature UI yet).

## Structure

- `apps/web` — user app (React 19 + TS + Vite + Tailwind + shadcn/ui tokens).
- `apps/admin` — admin portal (settings + audit log in MVP).
- `apps/api` — Go modular monolith; layering `transport -> service -> repository`.
- `packages/shared-types`, `packages/ui-config`, `packages/i18n`, `packages/utils` — reusable workspace packages.
- `deploy/` — Docker Compose and `.env.example` (placeholders only).
- `.opencode/skills`, `.agents/skills` — synced internal agent rules.

## Toolchain

| Tool           | Version                                                               |
| -------------- | --------------------------------------------------------------------- |
| Node.js        | 22 (`.nvmrc`)                                                         |
| pnpm           | `12.18.0` (root `packageManager`)                                     |
| Go             | `1.24` (module) / toolchain `go1.27.5` (`apps/api/go.mod`)            |
| goose          | `v3.30.2` (`go install github.com/pressly/goose/v3/cmd/goose@latest`) |
| Docker Compose | required for local Postgres/Redis/MinIO                               |

## Quick start

```bash
pnpm install              # also enables .githooks via prepare
cp deploy/.env.example deploy/.env
docker compose -f deploy/docker-compose.dev.yml up -d
goose -dir apps/api/migrations postgres "$DATABASE_URL" up
# optional dev-only seed (never run in production):
# psql "$DATABASE_URL" -f apps/api/seeds/dev.sql
pnpm dev:api
pnpm dev:web
pnpm dev:admin
```

Windows (PowerShell) equivalent for migration/seed:

```powershell
$env:DATABASE_URL='postgres://cofun:change-me@127.0.0.1:5432/cofun?sslmode=disable'
goose -dir apps/api/migrations postgres $env:DATABASE_URL up
Get-Content apps/api/seeds/dev.sql | docker compose -f deploy/docker-compose.dev.yml exec -T postgres psql -U cofun -d cofun -v ON_ERROR_STOP=1
```

## Scripts

- `pnpm verify` — ESLint, Prettier check, workspace typecheck/unit tests/build, `gofmt`, `go vet`, `go test`, `docker compose config` (golangci-lint is optional).
- `pnpm dev:web` / `pnpm dev:admin` / `pnpm dev:api` — local app servers.
- `pnpm infra:up` / `pnpm infra:down` — local Docker services.
- `pnpm format:check` / `pnpm format:write` — Prettier.

## Pre-commit format hook

The repo uses a lightweight pre-commit hook at `.githooks/pre-commit` (enabled by `pnpm install` via `prepare`, or manually with `git config core.hooksPath .githooks`).
It blocks commits only when staged files fail format checks:

- Frontend/config/docs files: `prettier --check` (fix with `pnpm exec prettier --write <file>`).
- `apps/api/**/*.go`: `gofmt -l` (fix with `gofmt -w <file>`).

The hook does not auto-format or auto-stage. Full lint/typecheck/test/build stays in `pnpm verify` and CI.

## Local dependencies

```bash
docker compose -f deploy/docker-compose.dev.yml config
docker compose -f deploy/docker-compose.dev.yml up -d
```

Never put real secrets in `.env.example`; use placeholders only. `deploy/.env` is git-ignored.

## Status

Step 1–3 complete (bootstrap, contracts, local infra/DB/platform skeleton). Next: Step 4 — Auth & RBAC (pending confirmation of 6 TBDs). See `docs/engineering/step-by-step-plan.md`.
