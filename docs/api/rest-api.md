---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
Decision: REST contract framework for MVP (Study-first). Step 4 confirms OAuth callback, refresh/logout cookie flow, `/me` response, and admin RBAC guard.
---

# REST API (MVP Framework)

## 1. Principles
- Base URL: `/api/v1` (public/app), `/api/admin/v1` (admin).
- JSON UTF-8; time ISO-8601 UTC.
- Auth: Bearer JWT access token (HS256, 15m) in `Authorization: Bearer <token>`.
- Refresh token is an opaque random token in an `HttpOnly` cookie (`SameSite=Lax`, `Path=/api/v1/auth`; `Secure` enabled outside dev). Server stores only SHA-256 hash in Redis.
- Pagination: **cursor-based** (`cursor`, `limit`), do not use offset for message list.
- Idempotency for sensitive create operations: `Idempotency-Key: <uuid-v4>` is required (for example `POST /hubs`, `POST /hubs/{hubId}/rooms`, `POST /rooms/{roomId}/messages`, `POST /rooms/{roomId}/ai/invoke`). Replays with the same key return the original result. Retention window: **24h in Redis** (confirmed 2026-12-22).

## 2. Auth
- `POST /api/v1/auth/oauth/{provider}/callback` — provider `google|github`; body `{ "code": "...", "state": "..." }`. Exchanges code via OAuth provider, upserts user, returns access token and sets refresh cookie.
- `POST /api/v1/auth/refresh` — reads refresh cookie, rotates token, returns new access token and rotated cookie. Reuse of an old token revokes the family and returns `401 AUTH_SESSION_REVOKED`.
- `POST /api/v1/auth/logout` — revokes refresh family (idempotent) and clears cookie.
- `GET /api/v1/me` — current profile; requires Bearer access token.

### `/api/v1/me` 200 response
```json
{
  "id": "<snowflake_string>",
  "email": "user@example.com",
  "display_name": "User",
  "avatar_url": null,
  "system_role": "user",
  "created_at": "2026-12-22T00:00:00Z"
}
```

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
- AuthZ: `super_admin` only in MVP. `support`/`moderator` are reserved enums with no admin endpoints yet.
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
