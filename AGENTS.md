# CoFun — AGENTS.md (Project Rules)

## Source of truth (read before working)
- Confirmed decisions: `docs/architecture/adr/README.md`
- Architecture rules: `docs/architecture/04-monorepo-structure-and-rules.md`
- Source base rules (clean code + organization + workflow): `docs/engineering/source-base-rules.md`
- Go backend standard (required for `apps/api/` work): `docs/engineering/go-backend-principles.md`
- System context: `docs/architecture/01-07*.md`, `docs/product/PRD.md`, `docs/product/feature-inventory.md`, `docs/api/*.md`, `docs/security/*.md`, `docs/ai/ai-product-spec.md`
- When documentation is unclear: **stop and ask** or mark `TBD (pending confirmation)` in docs; **do not invent** specs, numbers, or policies.

## Confirmed MVP decisions (do not change unilaterally)
- **First mode: Study-first** (Work/Gaming deferred to later phases).
- **Storage:** file/chat attachments = **Cloudflare R2**; avatar/transform = **Cloudinary (optional)**.
- **Voice/Video:** **do not self-host** SFU/TURN in MVP. Later phases only allow **POC/embed** (Jitsi/LiveKit Cloud) when demand is validated.
- **Minimal admin MVP:** only `system settings` (AI quota/kill switch/minimal feature flags) + `audit log`. **No moderation** (ban/suspend) in MVP.
- Doc metadata: `Status: Draft|Approved`, `Owner`, `Last updated`, `Decision`.

## Stack & architecture (current direction)
- **Backend:** Go modular monolith (`apps/api`) with clear module boundaries; cross-module communication goes through internal interfaces/event bus (no cross-imports of internal modules).
- **DB:** PostgreSQL + `pgx`/`sqlc` (SQL-first), cursor pagination (OFFSET forbidden for lists), Snowflake/UUIDv7 for message IDs, monthly partitioning of `messages`.
- **Realtime/Cache:** Redis (presence, cache, pub/sub, rate limit/quota, jobs). WebSocket is the primary realtime channel.
- **Frontend:** React + TypeScript + Vite + Tailwind + shadcn/ui (`apps/web`; `apps/admin` is a separate site when built).
- **Local dev:** Docker Compose (api + postgres + redis + minio); local must run equivalent to production.

## Agent working rules
- **Before coding:** read the relevant docs in `docs/product`, `docs/api`, `docs/security`, `docs/architecture` (and `docs/ai` when touching AI). Follow ADR/04 + `source-base-rules.md`.
- **Work in small steps, never all at once:** each step = small scope + plan + implementation + verification + report. Move on only when the current step meets the bar.
- **Do not install/add heavy packages or technology outside MVP on your own:** K8s/Helm, Voice SFU/TURN, new RAG/vector DB, new queue system, major replacement frameworks — unless explicitly requested.
- **Security/secrets:** do not read, write, print, or log secrets, `.env`, API keys, BYOK keys, or tokens; do not hardcode them. Use placeholders for examples.
- **Small, module-scoped changes:** prefer an MVP vertical slice; no sprawling refactors, no architecture changes against ADR.
- **If a spec is missing:** ask again or mark `TBD`; do not infer API/WS/auth behavior.
- **Code style:** comments in code use **English only** (no emojis). Follow FE/BE clean code in `source-base-rules.md`; Go backend work must follow `docs/engineering/go-backend-principles.md` (mandatory Javadoc-style `/**\n * ...\n */` doc blocks on every exported and unexported `type`, `interface`, `func`, `method`; `//` why-comments strictly above the line; **no trailing inline comments**; minimal files: `service.go`/`service_test.go`; `handlers.go`/`middleware.go`/`handlers_test.go`; **no `doc.go`**), enforced automatically by `apps/api/internal/archtest` and `pnpm verify` (`gofmt`, `go vet`, `go test ./...`).

## Quick conventions (MVP)
- **REST:** `/api/v1/...` (app), `/api/admin/v1/...` (admin). JSON, ISO-8601 UTC time. Pagination: `cursor` + `limit`.
- **WS:** envelope has `op`, `event_id`/`ts` (per spec), `room_id`, `nonce`, `data`; event names use `UPPER_SNAKE` (e.g. `MSG_SEND`, `MSG_CREATE`, `POMO_STATE`, `AI_CHUNK`, `ERROR`).
- **Error codes:** `UPPER_SNAKE` with group prefixes (`AUTH_*`, `AI_*`, `UPLOAD_*`, `WS_*`, `RATE_LIMITED`, ...); REST returns the standard error envelope; WS uses `op:"ERROR"`.
- **DB/Code:** clear SQL migrations; no heavy ORM; do not proxy binary uploads through the backend (use presigned URLs).
- **Commit/Test:** Conventional Commits (`feat|fix|docs|chore|refactor|test:`). Run/write tests appropriate to the scope (Go unit/integration, REST/WS contract tests when touching a protocol) before finishing a task.
