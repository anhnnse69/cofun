---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: The first MVP mode is Study; this document is an MVP-ready framework (do not invent numbers/policies).
---

# PRD — CoFun MVP (Study-first)

## 1. Summary
- **Problem:** TBD (pending confirmation) — small groups need to chat and study together with shared context.
- **MVP solution:** Real-time text chat + Hub/Room + Study mode (synchronized Pomodoro) + basic AI assistant with guardrails.
- **Initial audience:** TBD (pending confirmation) (suggestion: study groups of 3-10 people / co-study).

## 2. MVP goals (Outcomes)
- User authentication works (OAuth/Email per technical decision).
- Create/join Hub & Room, stable real-time chat.
- Study room has basic synchronized Pomodoro.
- AI can assist in room context (summary/study assistant) with cost limits.
- Minimal admin can operate system configuration + view audit log.

## 3. MVP scope (In Scope)
### 3.1 Core
- Auth + basic profile.
- Hub/Room/Membership (basic role in hub).
- Realtime text chat (WS) + history (cursor pagination).
- Upload attachments (R2) via presigned URL; avatar optional.

### 3.2 Study Mode (first MVP mode)
- Create study room (room mode `study`).
- Synchronized room Pomodoro state (start/pause/reset, focus/break phase) via realtime.
- Show basic participants/presence in room.
- TBD (pending confirmation): lightweight task list/to-do in study room (include in MVP or not).

### 3.3 AI (MVP)
- Command/chat with AI in room (streaming response).
- Rate limit + quota by system configuration.
- BYOK (if ready for MVP) or feature flag enabled later. TBD (pending confirmation).

### 3.4 Admin (very minimal)
- System settings (minimum AI quota/kill switch/feature flags).
- Audit log view/lookup.
- Does not include ban/suspend moderation in MVP (deferred to later phase).

## 4. Out of MVP scope (Non-goals)
- Self-hosted Voice/Video.
- Gaming mode, full Work mode.
- Advanced moderation (full ban/suspend flow) — deferred to later phase.
- Native mobile app.
- E2E encryption.

## 5. Main user flows (summary)
1. Log in -> create/join hub -> enter study room -> chat.
2. Host/member starts Pomodoro -> clients sync timer.
3. User invokes AI -> receives streaming -> result message is saved.
4. Admin changes system setting -> backend applies via cache/config -> audit log is written.

## 6. Functional requirements (framework)
- FR-001 Auth: TBD (pending confirmation of detailed provider).
- FR-002 Hub/Room: create/list/join/invite TBD.
- FR-003 Chat: send/receive message, pagination, reconnect catch-up TBD.
- FR-004 Study Pomodoro: state machine + control permission TBD.
- FR-005 AI: invoke/stream/cancel/rate-limit TBD.
- FR-006 Admin: read/write system settings, read audit log.

## 7. Non-functional requirements (framework)
- NFR-001 Realtime: target p95/p99 TBD (pending confirmation); reference capacity `architecture/01`.
- NFR-002 Availability/Recovery: TBD (pending confirmation).
- NFR-003 Security: JWT/RBAC/BYOK encryption per security docs.
- NFR-004 Cost guardrails: AI hard limit/rate limit required.

## 8. MVP metrics
- Activation: TBD (pending confirmation).
- Retention D1/D7: TBD (pending confirmation).
- Realtime health: WS connect success, msg send latency. TBD thresholds.
- AI: requests/day, cost/day, error rate. TBD thresholds.

## 9. Risks & open questions
- Which OAuth provider first? TBD.
- Is BYOK in MVP or later phase? TBD.
- Pomodoro control permission (host-only or multi-user)? TBD.
- Need to store Pomodoro session history in MVP? TBD.

## 10. Related documents
- `../architecture/01-product-and-capacity-math.md`
- `../architecture/03-database-and-realtime-design.md`
- `../architecture/05-tech-canonical.md`
- `../architecture/06-frontend-design.md`
- `../architecture/07-backend-design.md`
- `feature-inventory.md`
- `../api/ws-protocol.md`
- `../ai/ai-product-spec.md`
