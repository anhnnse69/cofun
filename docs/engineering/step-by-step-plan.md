---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Execute in small steps. Each step must have a goal, output, verification, and completion criteria before moving to the next step.
---

# Step-by-Step Execution Plan (MVP)

## Principles
- Do not do everything at once. Only 1 small step is `in_progress`.
- Each step ends with: appropriate build/test/smoke + pass/fail report + TBD/risks.
- If verification fails: fix within the same step, do not expand scope.

## Step 0 — Foundation (docs/rules) ✅
- **Goal:** Approved docs, confirmed ADRs, canonical stack, source-base rules, skills.
- **Verify:** all docs have `Status: Approved` header; `AGENTS.md` + OpenCode/Antigravity skills in sync.
- **Done:** achieved.

## Step 1 — Repo bootstrap (no feature code yet) — `done` (2026-12-21)
- **Scope:** create monorepo skeleton (`apps/web`, `apps/admin`, `apps/api`, `packages/*`, `deploy/`), basic config.
- **Output:** folder tree matches `04-monorepo-structure-and-rules.md`; dev README; `deploy/.env.example` (no secrets).
- **Verify:** `tree`/files exist correctly; lint/format config parses; `docker compose config` pass; `pnpm install`; `pnpm verify`.
- **Done when:** minimal local skeleton runs, no business logic yet.

### Confirmed bootstrap (2026-12-21)
- PM/workspaces: `pnpm` + `pnpm-workspace.yaml`.
- Go: `go 1.23` + `toolchain go1.27.5`.
- Lint/format/verify: ESLint + Prettier + `apps/api/.golangci.yml`; `pnpm verify` script uses `gofmt`/`go vet` as baseline when `golangci-lint` is missing.
- Packages: `shared-types`, `ui-config`, `i18n`, `utils` (`api-client` not created yet).
- Env: `deploy/.env.example` includes `PORT`, `DATABASE_URL`, `REDIS_URL`, `JWT_SIGNING_KEY`, `MINIO_*`, `R2_*`, `CADDY_DOMAIN` (placeholders).
- Migration: `goose` (noted in Step 1; migrations/seed are executed in Step 3).

### Step 1 Verify (2026-12-21)
- [x] `pnpm install` — PASS (after `pnpm approve-builds esbuild` to allow the existing dependency build).
- [x] `pnpm verify` — PASS: eslint, prettier --check, typecheck, build, gofmt, go vet, go test, docker compose config.
- [x] `golangci-lint` — SKIP (binary not available; `apps/api/.golangci.yml` config is valid; baseline uses gofmt/go vet).
- [x] No commit/push; no business logic/auth/migration/UI feature.

## Step 2 — Minimal shared packages
- **Scope:** `packages/shared-types`, `packages/ui-config`, `packages/i18n`, `packages/utils`.
- **Output:** basic type/error/event contracts; theme tokens; i18n key map + typed helper; pure utility functions.
- **Verify:** package typecheck/build pass; unit tests for `utils`/`i18n` helpers.
- **Done when:** app can import packages, no duplicate types/utils.

## Step 3 — Backend platform + DB foundation
- **Scope:** `apps/api` Chi server, config, logger, pgxpool, redis, migrate, sqlc scaffold.
- **Output:** health endpoint, first migration, sample repo pattern.
- **Verify:** `go test ./...` (scope), migrate up/down local, server starts, health OK.
- **Done when:** API + Postgres + Redis run locally via Compose.

## Step 4 — Auth slice (MVP)
- **Scope:** OAuth callback + JWT + `/me` + auth middleware.
- **Verify:** unit tests for token/authz; integration test for login flow; no token/secret logging.
- **Done when:** user can log in and call `/me` successfully.

## Step 5 — Hub/Room + Chat realtime slice
- **Scope:** hub/room/membership, WS hub, `MSG_SEND/ACK/CREATE`, cursor history.
- **Verify:** WS/REST contract tests; 2-client realtime chat; reconnect/catch-up smoke.
- **Done when:** Study room chat runs stably locally.

## Step 6 — Study Pomodoro slice
- **Scope:** `POMO_*` state machine, Redis state, WS sync.
- **Verify:** unit tests for state transitions; 2-client timer sync; reconnect keeps correct state.
- **Done when:** start/pause/reset syncs in real-time.

## Step 7 — Storage + AI slice (MVP guardrails)
- **Scope:** presigned upload R2/MinIO, AI invoke/stream, rate limit/kill switch.
- **Verify:** upload integration; AI mock/provider contract test; quota/rate-limit tests.
- **Done when:** upload and AI streaming work with guardrails.

## Step 8 — Minimal admin
- **Scope:** system settings + audit log (ADR-008).
- **Verify:** authz tests for `/api/admin/v1/*`; audit log is written correctly on setting change.
- **Done when:** admin can change settings + view audit log.

## Step 9 — Hardening & release
- **Scope:** observability, backup/restore drill, load smoke, VPS deploy.
- **Verify:** checklists in `deployment-runbook`, `backup-restore`, `load-test-plan`.
- **Done when:** runs 24/7 with smoke pass.

## Verify template for every step
- [ ] Scope is correct (no over-step)
- [ ] Build/compile pass
- [ ] Lint/format pass
- [ ] Related tests pass
- [ ] Smoke/manual flow pass
- [ ] Docs/types updated if contract changed
- [ ] No secrets, no tech outside MVP
