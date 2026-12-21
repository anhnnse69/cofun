---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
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
  "event_id": "01J... (ULID/Snowflake TBD)",
  "room_id": "...",
  "ts": "2026-12-21T00:00:00Z",
  "nonce": "client-generated-uuid",
  "data": {}
}
```
- `nonce`: for client to map optimistic UI.
- `event_id`: for dedupe/catch-up (TBD).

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
- Ordering within 1 room: by `message_id` (Snowflake) / `event_id` TBD.
- Delivery: at-least-once may happen on reconnect -> client must dedupe.

## 7. Error/Rate limit
- WS errors use standard codes from `./error-codes.md`.
- Rate limit for message/AI invoke/typing spam: TBD (system config).

## 8. Open questions
- Authenticate at handshake or in the first message?
- Use Redis Pub/Sub directly or an internal event bus abstraction for fan-out?
- Is presence needed by hub or only by room in MVP?
