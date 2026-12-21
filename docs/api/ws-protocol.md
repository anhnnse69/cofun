---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
Decision: WebSocket is the primary realtime channel for chat/presence/study; MVP framework contract, final schema not confirmed yet.
---

# WebSocket Protocol (MVP Framework)

## 1. Goal
- Realtime for chat, presence, pomodoro sync, AI streaming.
- Support reconnect/catch-up via cursor/last message id.

## 2. Connection
- Endpoint: `wss://<host>/ws` (TBD).
- Auth: JWT at handshake (query/header/subprotocol) — TBD (confirm in `./auth.md`).
- Heartbeat: client ping/heartbeat every 25s (per architecture) — TBD details.

## 3. Common envelope (proposed)
```json
{
  "op": "MSG_SEND",
  "event_id": "<snowflake-bigint-as-decimal-string>",
  "room_id": "...",
  "ts": "2026-12-21T00:00:00Z",
  "nonce": "client-generated-uuid",
  "data": {}
}
```
- `nonce`: for client to map optimistic UI.
- `event_id`: canonical **Snowflake BIGINT**. On the JSON wire it is a **decimal string** (for example `"1900000000000000000"`), never a JSON number, so JS/TS does not lose precision.
- `event_id`: dedupe/catch-up key; unique per event and time-ordered.

### Confirmed payload contracts
Canonical TypeScript types live in `packages/shared-types/src/contracts.ts`; apps must import them instead of redefining payloads.

| Event | `data` fields |
|---|---|
| `MSG_SEND` | `room_id`, `nonce`, `content`, `attachments?` |
| `MSG_ACK` | `nonce`, `message_id`, `event_id`, `status: "sent"` |
| `MSG_CREATE` | `message_id`, `nonce`, `content`, `attachments?` |
| `POMO_STATE` | `status: "idle" \| "running" \| "paused"`, `phase: "focus" \| "break"`, `started_at`, `duration_sec`, `server_time_offset` |
| `AI_CHUNK` | `nonce`, `delta`, `index` |

All `event_id` and `message_id` values are Snowflake BIGINT serialized as decimal strings. `attachment` entries carry `url`, `name`, `size`, and `mime` only; no binary passes through the API.

## 4. MVP events (framework)
### Client -> Server
- `AUTH_HELLO` (if not authenticated at handshake) — TBD
- `ROOM_JOIN` / `ROOM_LEAVE`
- `MSG_SEND` `{ room_id, nonce, content, attachments? }`
- `TYPING_START` / `TYPING_STOP` (optional MVP)
- `POMO_START` / `POMO_PAUSE` / `POMO_RESET` `{ room_id }`
- `AI_INVOKE` `{ room_id, nonce, prompt, mode }`
- `HEARTBEAT`

### Server -> Client
- `READY`
- `MSG_CREATE` (echo + broadcast)
- `MSG_ACK` (send success ack, includes nonce -> message_id mapping)
- `POMO_STATE` (state snapshot/update)
- `PRESENCE_UPDATE`
- `AI_CHUNK` / `AI_DONE` / `AI_ERROR`
- `ERROR`

## 5. Reconnect & Catch-up
- Client stores `last_event_id` or `last_message_id` per room.
- On reconnect: send `RESUME` with the last cursor; server returns missed events or asks the client to call REST history.
- Dedupe rule by `event_id`/`message_id`.

## 6. Ordering / Delivery
- Ordering within 1 room: by `message_id` / `event_id`, both canonical Snowflake BIGINT and serialized as decimal strings.
- Delivery: at-least-once may happen on reconnect -> client must dedupe.

## 7. Error/Rate limit
- WS errors use `op: "ERROR"` with the standard `ApiError` fields (`code`, `message`, `request_id`, `details?`) from `./error-codes.md`; the original client `nonce` may be echoed in `data`.
- Rate limit for message/AI invoke/typing spam: TBD (system config).

## 8. Open questions
- Authenticate at handshake or in the first message?
- Use Redis Pub/Sub directly or an internal event bus abstraction for fan-out?
- Is presence needed by hub or only by room in MVP?
