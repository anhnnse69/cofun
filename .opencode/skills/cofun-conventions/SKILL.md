---
name: cofun-conventions
description: CoFun project conventions and MVP guardrails. Use when writing, reviewing, or planning code in this repo (Go modular monolith, PostgreSQL/pgx/sqlc, Redis, WebSocket realtime, React+TS+Vite frontend, auth/RBAC/BYOK security, Docker Compose, testing) to follow docs/architecture/adr and avoid out-of-MVP tech.
---

# CoFun Conventions (MVP)

Use this skill for CoFun implementation/review tasks. Follow `AGENTS.md`, `docs/architecture/adr/README.md`, `docs/architecture/04-monorepo-structure-and-rules.md`, and `docs/engineering/source-base-rules.md` as source of truth. If a spec is missing, mark `TBD (pending confirmation)` or ask; do not invent behavior.

## MVP boundaries (must keep)
- Study-first MVP. Work/Gaming later.
- Attachment/file chat = Cloudflare R2; avatar/transform = Cloudinary (optional).
- No self-hosted Voice/Video SFU/TURN in MVP. Later only POC/embed (Jitsi/LiveKit Cloud) if validated.
- Admin MVP minimal: system settings (AI quota/kill switch/feature flags) + audit log only. No moderation/ban/suspend in MVP.

## 1) Go backend & PostgreSQL
- Modular monolith in `apps/api`; keep module boundaries (`auth/hub/chat/realtime/study/ai/admin/storage`).
- No cross-imports of other modules' internals. Communicate via internal interfaces/event bus.
- SQL-first with `pgx`/`sqlc`; no heavy ORM.
- Migrations explicit and versioned. Prefer backward-compatible schema changes.
- Messages: Snowflake/UUIDv7 time-ordered IDs, cursor pagination (`id < cursor`, `ORDER BY id DESC`, `LIMIT`), **no OFFSET** for lists.
- `messages` partitioned by month (`created_at`); plan partition create/archive ops (TBD details in ops docs).
- Indexes must match query patterns (room timeline, thread, audit log time). Verify with EXPLAIN when changing hot queries.
- Errors: map domain errors to standard API error codes; never leak internal SQL/provider details.

## 2) Realtime/WebSocket
- WS is primary realtime channel (chat, presence, pomodoro sync, AI stream).
- Use consistent envelope: `op`, `event_id` (or id field per spec), `ts`, `room_id`, `nonce`, `data`.
- Event names `UPPER_SNAKE` (`MSG_SEND`, `MSG_CREATE`, `POMO_STATE`, `AI_CHUNK`, `ERROR`...).
- AuthZ every join/send/control action (hub/room membership + role). Do not trust client room claims.
- Support optimistic UI ack (`nonce` -> persisted id) and dedupe on reconnect.
- Reconnect/catch-up: resume by last event/message cursor; client must tolerate at-least-once delivery.
- Keep fan-out efficient (in-memory hub/Redis pub-sub as designed); do not fan-out by DB polling.

## 3) Frontend (React + TS + Vite)
- Feature-slice structure (`features/chat`, `features/mode-study`, `features/auth`...); shared UI in `components/ui`.
- Typed API/WS contracts (shared types where practical). No `any` for protocol payloads.
- Handle WS lifecycle: connecting/reconnecting/offline/error states; retry with backoff.
- Chat/pomodoro UI uses optimistic updates and reconciliation by `nonce`/server id.
- Forms: schema validation, explicit error states, disable duplicate submits where needed.
- Uploads: compress images client-side when appropriate; upload via presigned URL directly to storage (never proxy binary through Go API).

## 4) Security & BYOK
- AuthN: JWT/OAuth flows per docs; validate token expiry/claims; admin routes separated (`/api/admin/v1/*`).
- AuthZ: enforce hub/room roles and system roles server-side (not only UI). Default deny.
- BYOK: encrypt at rest (AES-256-GCM per architecture), decrypt in memory only at call time, never log/return plaintext key.
- Secrets: never commit/read out/log `.env`, tokens, keys; use placeholders in examples.
- Upload safety: validate file type/size limits, presigned URL scope, and ownership; store metadata in DB.
- Audit log required for admin-changing actions (system settings etc.); do not log secret values.

## 5) Docker/Compose & Testing
- Local parity: `docker compose` runs api + postgres + redis + minio (+ web as needed).
- Keep config env-driven; same code paths local/prod where possible (MinIO locally, R2 prod).
- Tests by scope: Go unit tests for logic; integration tests for DB/Redis/WS flows; contract tests for REST/WS when protocol changes.
- Before finish: run relevant tests/lint for touched scope; report what was not run.

## 6) Clean code & structure
- FE: feature-slice (`app/features/components/ui/lib`), no `any` for contracts, handle loading/empty/error/offline, no cross-feature deep imports.
- BE: `transport -> service -> repository`, no cross-module internal imports, context-first, wrap errors, no secret logs.
- Shared packages: `packages/shared-types|ui-config|i18n|utils` (small public API, no runtime-heavy logic in types).
- Work in small steps: plan -> implement minimal slice -> verify (build/lint/test/smoke) -> report. Do not do everything at once.

## 7) Code style (placeholder)
- Code comments: **English only**.
- Formatter/linter/tooling config is TBD until codebase bootstrap; follow source-base-rules now, do not invent strict tool rules.

## Phase-later (defer, not MVP)
- Deferred — not used in MVP: Kubernetes/Helm, self-hosted Voice/Video SFU, advanced AI RAG/vector memory, advanced moderation/billing.