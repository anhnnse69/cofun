---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Feature inventory follows MVP Study-first; unconfirmed items are marked TBD; later-phase items are clearly separated.
---

# Feature Inventory (Detailed Features)

Decision sources: `../architecture/adr/README.md`, `PRD.md`, `../architecture/05-06-07 design`. All features below follow the canonical stack (`../architecture/05-tech-canonical.md`).

## 1. Core (required for MVP)

| ID | Feature | FE (`apps/web`) | BE (`apps/api`) | Status |
|---|---|---|---|---|
| C-01 | OAuth login Google/GitHub + callback | `/login`, AuthProvider | `auth` module, JWT | MVP (final provider TBD) |
| C-02 | Basic session/profile | Header menu, `/me` | `GET /api/v1/me` | MVP (refresh TBD) |
| C-03 | Create Hub, list Hubs | Hub sidebar | `hub` module | MVP |
| C-04 | Create Room, list Rooms in Hub | Room list | `hub` module (`mode_type='study'`) | MVP |
| C-05 | Join/invite Hub/Room | TBD UI | TBD endpoint | TBD |
| C-06 | Check membership on join/send | Hidden from user | `hub`/`realtime` authZ | MVP |

## 2. Realtime chat

| ID | Feature | FE | BE | Status |
|---|---|---|---|---|
| CH-01 | Send/receive realtime messages | MessageInput/List | `MSG_SEND/ACK/CREATE`, WS Hub | MVP |
| CH-02 | Optimistic UI with `client_nonce` | Local queue | Ack map nonce->id | MVP |
| CH-03 | Message history cursor pagination | Scroll up infinite load | `GET .../messages?cursor=` | MVP |
| CH-04 | Reconnect + catch-up | `RESUME` + dedupe | Resume/history fallback | MVP |
| CH-05 | Upload image/file attachment | Image compress + presign URL | `storage` + R2, `media_assets` | MVP |
| CH-06 | Thread reply | Thread panel | `thread_root_id` | TBD (Work niche, later) |
| CH-07 | Edit/delete message | TBD | TBD | TBD |

## 3. Study mode (first MVP mode)

| ID | Feature | FE | BE | Status |
|---|---|---|---|---|
| ST-01 | Study room + widget next to chat | `PomodoroPanel` | `study` module | MVP |
| ST-02 | Two-way synchronized Pomodoro | Client countdown based on `server_time_offset` | Redis `pomo:{room_id}`, broadcast `POMO_STATE` | MVP |
| ST-03 | Start/Pause/Reset timer | 3 buttons | WS control events | MVP (permission TBD) |
| ST-04 | Online/Studying presence | Badge in room | Redis `presence:{user_id}` TTL 60 | MVP |
| ST-05 | End-of-session AI summary | Button/summary card | Trigger from study or AI | TBD |
| ST-06 | Micro-lessons | Lesson list | `study_lessons` | Later phase |
| ST-07 | Lightweight to-do in study room | Task list | Task API | TBD (whether to include in MVP) |
| ST-08 | Lofi/Ambient background music | Player | — | Later phase |

## 4. AI assistant

| ID | Feature | FE | BE | Status |
|---|---|---|---|---|
| AI-01 | Invoke AI in room (summary/Q&A) | AI invoke button | `ai` module + Gemini Flash-Lite | MVP |
| AI-02 | Streaming response | `AI_CHUNK` append | `stream=true` -> WS | MVP |
| AI-03 | Context limit (20 msg + 3 memories) | — | Context cap | MVP |
| AI-04 | Rate limit/quota/kill switch | Show quota error | Redis token bucket + settings | MVP |
| AI-05 | BYOK settings UI | Key form | AES-256-GCM | TBD (whether enabled in MVP) |
| AI-06 | Usage/cost history | TBD | TBD | TBD |

## 5. Admin portal (minimal per ADR-008)

| ID | Feature | FE (`apps/admin`) | BE | Status |
|---|---|---|---|---|
| AD-01 | View/edit system settings | SystemSettings form | `GET/PATCH /api/admin/v1/system-settings` | MVP |
| AD-02 | AI quota/kill switch/feature flag | Inside AD-01 | `system_settings` + Redis cache | MVP |
| AD-03 | View audit log | Audit table | `GET /api/admin/v1/audit-logs` | MVP |
| AD-04 | User/hub management + ban/suspend | — | — | Later phase (not in MVP) |
| AD-05 | AI governance dashboard | — | — | Later phase |
| AD-06 | R2 GC/partition UI | — | — | Later phase |

## 6. Infrastructure/ops (not UI features but required for MVP)

| ID | Item | Status |
|---|---|---|
| OP-01 | Docker Compose local (api+pg+redis+minio) | MVP |
| OP-02 | DB migration + messages partition | MVP (automatic partition TBD) |
| OP-03 | Deploy VPS + Caddy + Cloudflare Proxy | MVP |
| OP-04 | Backup Postgres to R2 | Phase 3 hardening |
| OP-05 | K8s/Helm, Voice/Video SFU, advanced RAG | Deferred |

## 7. Quick priority matrix
- **Ship MVP:** C-01..C-04, C-06, CH-01..CH-05, ST-01..ST-04, AI-01..AI-04, AD-01..AD-03, OP-01..OP-03.
- **Confirm before coding:** C-05, CH-06/07, ST-03 permission, ST-05/07, AI-05/06, OP-04 schedule.
- **Later phase:** Work mode, Gaming mode, Micro-lessons/Lofi, moderation, K8s, Voice, advanced RAG.
