---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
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

## Step 2 — Contracts & `packages/shared-types` — `done` (2026-12-22)
- **Scope:** `event_id` canonical, REST/WS error envelope + `Idempotency-Key`, payload contracts, FE conventions/admin routes, i18n, utils tests.
- **Output:** shared type/error/event contracts; FE library decisions; i18n typed helper; pure utility helpers with unit tests.
- **Verify:** package typecheck/build pass; `utils`/`i18n` unit tests pass; `pnpm verify` pass.
- **Done when:** apps can import packages, no duplicate types/utils.

### Confirmed Step 2 (2026-12-22)
- `event_id` and `message_id`: canonical Snowflake BIGINT, serialized in JSON as decimal strings.
- Error envelope: `code`, `message`, `request_id`, `details?`; `Idempotency-Key: <uuid-v4>` on sensitive create operations. Retention window remains TBD.
- Payload contracts: `MSG_SEND`, `MSG_ACK`, `MSG_CREATE`, `POMO_STATE`, `AI_CHUNK` in `packages/shared-types/src/contracts.ts`.
- FE libs: `react-router-dom` v7, `@tanstack/react-query` v5, React 19 built-in local state, `zod` + `useActionState` for forms.
- Admin routes: `/settings`, `/audit-logs`.
- i18n: `en` default, `vi` skeleton, typed namespaced keys, `t()` with fallback to `en`.

### Step 2 Verify (2026-12-22)
- [x] Micro-step 1 — `ULID`/`event_id TBD` removed; decimal-string rule documented.
- [x] Micro-step 2 — `errors.ts` typechecks; `request_id` and `Idempotency-Key` documented.
- [x] Micro-step 3 — 5 payload contracts exported; docs/api synced.
- [x] Micro-step 4 — 3 FE packages installed; route/convention docs updated; workspace import works.
- [x] Micro-step 5 — i18n unit tests 5/5 pass.
- [x] Micro-step 6 — utils unit tests pass; `pnpm verify` pass.

## Step 3 — Backend platform + DB foundation — `done` (2026-12-22)
- **Scope:** `apps/api` Chi server, config, pgxpool, Redis, goose migrations, dev-only seed, sqlc scaffold.
- **Output:** health endpoint, first migration, platform clients, graceful shutdown.
- **Verify:** `go test ./...`, `go vet`, `gofmt`, `goose up/down/up`, `/health` smoke, `pnpm verify`.
- **Done when:** API + Postgres + Redis run locally via Compose.

### Confirmed Step 3 (2026-12-22)
- Compose dev stack: `postgres:16-alpine`, `redis:7-alpine`, `bitnamilegacy/minio:latest` (official MinIO images were unavailable from the registries in this environment). All three containers report healthy.
- Migration tool: `goose` v3.30.2. `apps/api/migrations/00001_core_schema.sql` covers `users`, `hubs`, `hub_members`, `rooms`, `messages` (Snowflake `BIGINT`, monthly partitions for 2026-12 and 2027-01) and `system_settings`.
- Dev seed: `apps/api/seeds/dev.sql` is separate from migrations and idempotent; 1 dev user, 1 hub, 1 hub member, 1 room, 3 system settings. Never run in production.
- Platform layer: env config with fail-fast and redacted logging, `pgxpool`, Redis client (bounded ping + close), Chi `GET /health`, signal-driven graceful shutdown, minimal `sqlc.yaml`.
- Go dependencies are pinned to `pgx v5.7.5` and `go-redis v9.7.3` so the module keeps the documented `go 1.24` baseline.
- Carry-over from Step 2: `Idempotency-Key` replay TTL is **24h in Redis**; rate-limit headers are `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`, `Retry-After`.

### Step 3 Verify (2026-12-22)
- [x] `docker compose -f deploy/docker-compose.dev.yml up -d`: postgres, redis, minio healthy.
- [x] `goose status → up → down → up`: version 1 at the end.
- [x] Dev seed ran twice: counts remained users=1, hubs=1, hub_members=1, rooms=1, system_settings=3.
- [x] `deploy/.env` created from the example; git-ignored and not tracked.
- [x] `gofmt -l`, `go vet ./...`, `go test ./...` pass (config and health unit tests included).
- [x] `/health` smoke test: HTTP 200, `{"status":"ok","app":"api","postgres":"ok","redis":"ok"}`.
- [x] `pnpm verify` pass.

## Step 4 — Auth slice (MVP) — `in progress` (2026-12-22)
- **Scope:** OAuth callback (Google/GitHub + mock provider for tests), JWT access + refresh rotation, `/me`, authz middleware, admin RBAC guard.
- **Verify:** unit tests for config/token/BYOK; integration/handler tests for unauth/login/me/refresh-reuse/RBAC; `pnpm verify`.
- **Done when:** user can log in and call `/me` successfully.

### Confirmed Step 4 (2026-12-22)
- OAuth: Google + GitHub env contract; mock provider enabled for dev/test (`mock-google-user`, `mock-google-admin`, etc.) so flow is testable without real credentials.
- Access token: HS256, 15m, `Authorization: Bearer`.
- Refresh token: opaque random, SHA-256 hash in Redis (`auth:refresh:{hash}` + `auth:family:{family}`), TTL 7d, rotation + family revoke on reuse.
- Refresh cookie: `HttpOnly`, `SameSite=Lax`, `Path=/api/v1/auth`, `Secure` outside dev (`APP_ENV`).
- CORS allowlist: `CORS_ALLOWED_ORIGINS` (default local web/admin origins), credentials enabled.
- `/api/v1/me` returns snowflake-string `id`, profile, `system_role`, `created_at`; auth failures return standard error envelope.
- BYOK helper: `BYOK_MASTER_KEY` base64 32-byte + `BYOK_KEY_VERSION`, ciphertext `<version>:<base64_nonce>:<base64_ciphertext>` (AES-256-GCM). Helper only; no AI flow.
- RBAC: `super_admin` for `/api/admin/v1/*` (`/settings`, `/audit-logs` stubs). `support`/`moderator` reserved.
- Migration: `00002_auth_identities.sql` adds OAuth identity mapping.

### Step 4 Verify (2026-12-22)
- [x] `goose up/down/up` to version 2.
- [x] `go test -v ./...` in `apps/api` (config, BYOK, token, auth handler integration).
- [x] `pnpm verify` full workspace.
- [x] Go backend principles refactor: thin `cmd/server/main.go`, wiring in `internal/app/`, flow-split auth service/transport, no file >250 lines, GoDoc on all exported symbols, no global mutable ID state.
- [x] Skill mirror byte-for-byte synced (`.opencode` ↔ `.agents`) and 0 broken doc links.
- [ ] Manual local smoke with mock OAuth code (optional).
- [ ] Commit/push Step 4 after review (not done in this step).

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
