---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
Decision: This is a separate FE design for apps/web (user, Study-first) and apps/admin (minimal: settings + audit log). Router = `react-router-dom` v7; server state = `@tanstack/react-query` v5; local state = React 19 built-ins; form = `zod` schema + `useActionState`. Remaining details not confirmed are marked TBD.
---

# 06. Frontend Design Detail

Goal: specify screens, components, state, and data flows for the 2 React apps. Do not redefine the stack (see `05-tech-canonical.md`).

## 1. App structure

### 1.1 `apps/web` (User app — Study-first MVP)

```text
apps/web/src/
├── app/                    # Router + Providers: Auth, WS, Query, Toast
│   ├── routes/             # /login, /hubs, /hubs/:hubId/rooms/:roomId
│   └── providers/          # AuthProvider, WSProvider, QueryProvider
├── features/
│   ├── auth/               # Login, callback, profile menu
│   ├── hub/                # Hub sidebar, room list, invite/join (TBD)
│   ├── chat/               # MessageList, MessageInput, Thread (TBD), upload
│   ├── mode-study/         # PomodoroPanel, SessionSummary, LessonList (later), Lofi (later)
│   ├── ai-assistant/       # AI invoke button, streaming panel, BYOK settings (TBD)
│   └── presence/           # online/Studying indicator
├── components/ui/          # shadcn/ui generated
└── lib/                    # api-client.ts, ws-client.ts, image-compress.ts
```

**Minimum routes (MVP):**
| Route | Screen | Main function |
|---|---|---|
| `/login` | Login | OAuth Google/GitHub, handle callback, store token |
| `/hubs` | Hub list | Create Hub, select Hub to enter room |
| `/hubs/:hubId/rooms/:roomId` | Study room | Chat + Pomodoro + Presence + AI panel |

> TBD (pending confirmation): invite/join route, thread view, settings page for BYOK.

### 1.2 `apps/admin` (Admin portal — minimal per ADR-008)

```text
apps/admin/src/
├── app/
│   ├── routes/             # /settings, /audit-logs
│   └── providers/          # QueryProvider, AuthProvider
├── features/
│   ├── system-settings/    # AI quota, kill switch, feature flags, maintenance
│   └── audit-logs/         # Look up admin_audit_logs (read-only)
└── lib/admin-api-client.ts
```

**Minimum routes (MVP):**
| Route | Screen | Main function |
|---|---|---|
| `/` | Redirect | Send user to `/settings` |
| `/settings` | System settings | AI quota, kill switch, feature flags |
| `/audit-logs` | Audit log lookup | Read-only `admin_audit_logs` |

**Not in MVP:** `users-hubs` (ban/suspend), `ai-governance`, `storage-jobs` (R2 GC/partition UI). These features are kept as placeholders in comments in `04-monorepo...md` but **not built**.

### 1.3 Shared layout (web)
- 3 columns: `Hub/Room sidebar` (left) — `Chat` (middle) — `Study widget` (right).
- Responsive: < 1024px collapses widget into tab/drawer (TBD detailed breakpoint).
- Theme: Tailwind tokens from `packages/ui-config`, dark mode by default (per canvas).

## 2. State & Data fetching

| State type | Handling | Note |
|---|---|---|
| Routing | `react-router-dom` v7 (confirmed) | Shared by `apps/web` and `apps/admin`; nested routes under `app/routes/` |
| Auth/session | `AuthProvider` (JWT access + refresh) | Do not read secrets; refresh flow `TBD` |
| Server data (REST) | `@tanstack/react-query` v5 (confirmed) | Cursor pagination for message list |
| Realtime | `WSProvider` — 1 connection/app, subscribe by room | Reconnect + resume |
| UI local | React 19 `useState`/`useReducer` + context (confirmed) | Optimistic message queue; no global store in MVP |
| Form | `zod` schema + `useActionState` (confirmed) | Clear error state; no `react-hook-form` in MVP |

## 3. FE flow details (MVP)

### 3.1 Chat message
1. User types -> create `client_nonce` (uuid) -> push message to UI immediately (status = `sending`).
2. Send WS `MSG_SEND` (`room_id`, `nonce`, `content`, attachments).
3. Receive `MSG_ACK` -> change status to `sent`, map `nonce -> message_id`.
4. Receive `MSG_CREATE` from broadcast -> dedupe by `event_id`/`message_id`.
5. Network lost -> WSProvider reconnects -> sends `RESUME` with `last_message_id` -> re-render from REST history if needed.

### 3.2 Pomodoro (Study mode)
- No per-second DB ticks. Receive `POMO_STATE` (`status`, `started_at`, `duration_sec`, `server_time_offset`).
- Client computes countdown = `started_at + duration_sec - (now + offset)`; display by focus/break phase.
- Start/Pause/Reset buttons send WS events; control permission: `TBD (pending confirmation)`.
- When time is up: either server triggers AI summary (TBD) or only highlights "Session ended".

### 3.3 AI panel
- Trigger: "Summarize room" button / command box in room.
- Send `AI_INVOKE` -> receive `AI_CHUNK` (append text) -> `AI_DONE`/`AI_ERROR`.
- Show quota/rate-limit state from `AI_QUOTA_EXCEEDED` / `RATE_LIMITED`.
- BYOK settings: **TBD** whether to include in MVP or just keep a placeholder.

### 3.4 Upload attachment
- Client compresses images (`maxWidth 1600`, WebP/JPEG 80%) in `image-compress.ts`.
- Call `POST /api/v1/rooms/{roomId}/attachments/presign` -> receive URL -> PUT directly to R2 (local: MinIO).
- Only send metadata (`url`, `name`, `size`, `mime`) in `MSG_SEND`; Go does not receive binary.

## 4. Required special states (UI must have)
- `connecting` / `connected` / `reconnecting` / `offline`: show a light badge in room header.
- Failed optimistic message: retry icon + keep `nonce`.
- Empty states: no room yet, no message yet, no AI response yet.
- Errors: `AUTH_*`, `ROOM_ACCESS_DENIED`, `UPLOAD_*` -> toast + inline message.

## 5. Validation & quality (framework)
- Do not use `any` for WS/REST payloads; use types from `packages/shared-types`.
- WS/REST contract tests when changing events (see `../engineering/testing-strategy.md`).
- Minimum E2E: login -> room -> 2-client chat -> Pomodoro sync.

## 6. TBD to confirm
- Whether invite/join route & thread view are in MVP.
- Pomodoro control permission (host-only or every member).
- Whether BYOK settings are shown in MVP.
- Detailed responsive breakpoints.
