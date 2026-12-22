---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
Decision: REST contract framework for MVP (Study-first). Endpoint/payload details will be confirmed during implementation.
---

# REST API (MVP Framework)

## 1. Principles
- Base URL: `/api/v1` (public/app), `/api/admin/v1` (admin).
- JSON UTF-8; time ISO-8601 UTC.
- Auth: Bearer JWT (details in `./auth.md` / TBD).
- Pagination: **cursor-based** (`cursor`, `limit`), do not use offset for message list.
- Idempotency for sensitive create operations: `Idempotency-Key: <uuid-v4>` is required (for example `POST /hubs`, `POST /hubs/{hubId}/rooms`, `POST /rooms/{roomId}/messages`, `POST /rooms/{roomId}/ai/invoke`). Replays with the same key return the original result. Retention window: **24h in Redis** (confirmed 2026-12-22).

## 2. Auth
- `POST /api/v1/auth/oauth/{provider}/callback` — TBD
- `POST /api/v1/auth/refresh` — TBD
- `POST /api/v1/auth/logout` — TBD
- `GET /api/v1/me` — current profile

## 3. Hubs / Rooms / Membership
- `POST /api/v1/hubs` — create hub
- `GET /api/v1/hubs` — list user's hubs
- `POST /api/v1/hubs/{hubId}/rooms` — create room (`mode=study` for MVP)
- `GET /api/v1/hubs/{hubId}/rooms` — list rooms
- `POST /api/v1/rooms/{roomId}/join` — join/invite accept (TBD)

## 4. Messages
- `GET /api/v1/rooms/{roomId}/messages?cursor=&limit=` — message history (cursor)
- `POST /api/v1/rooms/{roomId}/messages` — fallback send message (if not using WS) TBD
- `POST /api/v1/rooms/{roomId}/attachments/presign` — request presigned upload URL (R2)

## 5. Study Mode (MVP)
- `GET /api/v1/rooms/{roomId}/study/state` — get current pomodoro state
- `POST /api/v1/rooms/{roomId}/study/pomodoro/start` — TBD permission
- `POST /api/v1/rooms/{roomId}/study/pomodoro/pause`
- `POST /api/v1/rooms/{roomId}/study/pomodoro/reset`
- `GET/POST /api/v1/rooms/{roomId}/study/tasks` — TBD (if lightweight tasks are included in MVP)

## 6. AI
- `POST /api/v1/rooms/{roomId}/ai/invoke` — create AI request (or trigger via WS)
- `GET /api/v1/ai/usage` — view user quota/usage (TBD)

## 7. Admin (very minimal)
- `GET /api/admin/v1/system-settings`
- `PATCH /api/admin/v1/system-settings/{key}`
- `GET /api/admin/v1/audit-logs`
- Note: moderation endpoints (ban/suspend) **do not exist in MVP**.

## 8. Response/Error conventions (summary)
- Success: `200/201/204`
- Error envelope: `{ "error": { "code", "message", "request_id", "details?" } }`; `request_id` is server-generated and mandatory. See `./error-codes.md`.
- `details` is optional structured context; never put secrets or raw tokens in it.
- Shared TypeScript contracts live in `packages/shared-types`; do not redefine REST/WS payloads in apps.
- Rate limit headers (confirmed 2026-12-22): `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` (epoch seconds), and `Retry-After` (seconds, on `429`).

## 9. Open questions
- Use OpenAPI generator? TBD.
- Support REST fallback for realtime events? TBD.
