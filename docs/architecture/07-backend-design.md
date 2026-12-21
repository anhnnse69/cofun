---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Detailed backend design following the Go modular monolith; uses the canonical stack in 05. Unconfirmed items are marked TBD.
---

# 07. Backend Design Detail

Scope: `apps/api` (Go 1.23+, Chi, coder/websocket, pgx + sqlc, Redis/Asynq, R2/Cloudinary adapter, AI Gateway). Do not redefine the stack (see `05-tech-canonical.md`).

## 1. Module structure & boundaries

```text
apps/api/
├── cmd/server/main.go          # HTTP + WS + shared worker (MVP)
├── cmd/worker/main.go          # Split later (15k+ phase)
├── internal/
│   ├── config/                 # 12-factor env (DO NOT read/write real .env in agent)
│   ├── platform/               # pgxpool, redis, logger, snowflake, eventbus, errors
│   └── modules/
│       ├── auth/               # OAuth callback, JWT, BYOK crypto, SystemRole middleware
│       ├── hub/                # Hub/Room/Membership, internal RBAC
│       ├── chat/               # Message repository, cursor pagination, recent cache
│       ├── realtime/           # WS Hub: connection registry, fan-out, presence, heartbeat
│       ├── study/              # Pomodoro state (Redis), lessons (later)
│       ├── storage/            # StorageProvider: MinIO local / R2 prod / Cloudinary optional
│       ├── ai/                 # LLM router, rate limiter, context cap, streaming
│       └── admin/              # /api/admin/v1: settings + audit log (ADR-008)
├── migrations/                 # SQL (goose/golang-migrate)
└── sqlc.yaml
```

**Hard rule:** modules do not import other modules' internals. Communication goes through `platform/eventbus` or a minimal Public Service Interface. `work`/`gaming` are only placeholders in the diagram, **not implemented in MVP**.

## 2. Layers inside a module (standard)
| Layer | Responsibility | Must not do |
|---|---|---|
| `transport` | HTTP/WS handler, bind request, map error code | No direct DB query |
| `service` | Use-case, authz check, orchestration | No HTTP knowledge |
| `repository` | SQL via `sqlc`, Redis key | No business rules |
| `events` | Publish/subscribe domain event | No calling other modules' repositories |

## 3. API surface (matches `../api/*.md`)

### 3.1 REST (Chi)
- Prefix: `/api/v1` (user), `/api/admin/v1` (admin).
- Middleware chain: `Recover -> RequestID -> Logger(redact) -> Auth -> AuthZ -> Handler`.
- Pagination: `cursor` + `limit`; `OFFSET` forbidden for message list.
- Error envelope: `../api/error-codes.md` (`UPPER_SNAKE`, request_id).
- MVP admin endpoints: `GET/PATCH /system-settings`, `GET /audit-logs`. **No** ban/suspend.

### 3.2 WebSocket (coder/websocket)
- 1 connection/user/app; registry by `room_id` in RAM + Redis `chan:room:{id}` for multi-pod later.
- Envelope: `op`, `event_id`, `room_id`, `ts`, `nonce`, `data`.
- Auth: JWT at handshake (query/header) — **TBD** choose final form.
- MVP events: `MSG_SEND/ACK/CREATE`, `POMO_STATE`, `PRESENCE_UPDATE`, `AI_INVOKE/CHUNK/DONE/ERROR`, `ERROR`, `RESUME`.
- Reconnect: client sends `last_message_id`, server returns missed events or instructs client to call REST history.

## 4. Database & query design
- Migration: create new monthly partition for `messages` (job or manual; automatic: `TBD`).
- Hot queries:
  - Timeline: `WHERE room_id=$1 AND id<$2 ORDER BY id DESC LIMIT 50` (index `idx_messages_room_id_desc`).
  - Thread: partial index `thread_root_id IS NOT NULL`.
  - Audit: `idx_audit_created_at`.
- Cache: Redis `room_recent:{room_id}` (LTrim 50), `room_members:{room_id}` TTL 5m, `presence:{user_id}` EX 60, `pomo:{room_id}`, `ai_quota:{user_id}:{date}`.
- No plaintext secrets; BYOK -> ciphertext + master key (see `../security/secrets-key-management.md`).

## 5. AI request lifecycle
1. Handler/service receives `AI_INVOKE` -> check room authz.
2. `ai.RateLimiter` (Redis token bucket) -> if fail: `AI_QUOTA_EXCEEDED`/`RATE_LIMITED`.
3. Build context: 20 latest messages + max 3 `ai_memories` (pgvector, if present) + `system_settings` (model, max tokens).
4. Call default provider `Gemini 2.5 Flash-Lite` (BYOK: `GPT-5 nano` or another provider, full list **TBD**).
5. Stream: call provider with `stream=true` -> push `AI_CHUNK` via WS -> `AI_DONE` + save message as `sender_type='ai_bot'` with metadata `{ai_model, tokens}`.
6. Hard budget cap at provider dashboard (see `../architecture/03...md` §4).

> Advanced RAG (automatic embedding pipeline, rerank, long-term memory UI) **deferred — not used in MVP**.

## 6. Storage flow
- `StorageProvider` interface: `GetPresignedUploadURL(ctx, key, mime, size)` + `Delete`.
- Local: MinIO; Prod: R2 (attachments), Cloudinary optional for avatar/transform.
- `media_assets` status `pending -> active -> deleted`; Asynq jobs `OrphanMediaReaper` / `DeletedMediaGC` on schedule (see `03...md` §5B).

## 7. Error handling
- Domain error -> code map in `platform/errors`.
- Do not log detailed SQL containing user data; redact token/api key/R2 key.
- WS error uses `op:"ERROR"` with `code`, `nonce`.

## 8. Background jobs (Asynq)
| Job | Trigger | MVP? |
|---|---|---|
| AI stream cleanup/timeout | When stream is interrupted | Yes (details TBD) |
| Media orphan/GC | Hourly/daily | Yes (minimum) |
| Partition month create | Before each month | TBD |
| Pomodoro session summary | When timer ends | TBD (may be triggered from study service) |

## 9. Testing seams
- Unit: service logic (authz, quota, pomodoro state machine).
- Integration: pgx + Redis + MinIO with Compose; WS hub 2 clients; REST/WS contract.
- Load test: `../engineering/load-test-plan.md`.

## 10. TBD to confirm
- Final auth provider list & JWT refresh rotation.
- Full BYOK provider list & whether enabled in MVP.
- Specific WS auth handshake.
- Pomodoro control permission.
- Automatic partition creation & detailed job schedule.
