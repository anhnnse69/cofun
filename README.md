# CoFun

Study-first MVP monorepo. Source of truth is [`docs/`](./docs/README.md); current step: **Step 2 — Contracts & shared types (done 2026-12-22)**.

## Structure

- `apps/web` — user app (React 19 + TS + Vite + Tailwind + shadcn/ui tokens).
- `apps/admin` — admin portal (settings + audit log in MVP).
- `apps/api` — Go modular monolith; layering `transport -> service -> repository`.
- `packages/shared-types`, `packages/ui-config`, `packages/i18n`, `packages/utils` — reusable workspace packages.
- `deploy/` — Docker Compose and `.env.example` (placeholders only).
- `.opencode/skills`, `.agents/skills` — synced internal agent rules.

## Quick start

```bash
pnpm install
pnpm verify
```

`pnpm verify` runs ESLint, Prettier check, workspace typecheck/unit tests/build, `gofmt`, `go vet`, `go test`, and `docker compose config`. `golangci-lint` is optional; the config is at `apps/api/.golangci.yml` and the script falls back to `gofmt` + `go vet` when the binary is missing.

## Local dependencies

```bash
docker compose -f deploy/docker-compose.dev.yml config
cp deploy/.env.example deploy/.env
docker compose -f deploy/docker-compose.dev.yml up -d
```

Never put real secrets in `.env.example`; use placeholders only.

## Status

No business logic, auth, migration, or UI feature is implemented yet. See `docs/engineering/step-by-step-plan.md`.
