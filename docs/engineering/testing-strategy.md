---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Minimum MVP test strategy for monolith + realtime + AI guardrails.
---

# Testing Strategy (MVP)

## 1. Goal
- Ensure MVP flows (auth, realtime chat, pomodoro sync, AI invoke, admin settings/audit) work stably.

## 2. Test levels
### Unit (Go/FE)
- Business logic: authz checks, pomodoro state transitions, quota/rate-limit helpers, validators.
- Goal: run fast on PR.

### Integration (Go + Postgres + Redis)
- Repository/SQL (cursor pagination, partition-aware queries).
- WS hub + Redis pub/sub (if used).
- Admin settings + audit log written correctly.
- Upload presign metadata (mock R2/MinIO).

### Contract tests
- REST contract (status code, error envelope).
- WS contract (event schema, ordering, ack/resume).

### E2E (Web)
- Login -> create/join hub+room -> 2-client realtime chat.
- Pomodoro start/pause/reset sync across 2 clients.
- AI request -> streaming response -> message persisted.
- Admin changes setting -> audit log exists.

## 3. Required tests before MVP release
- Deploy smoke test checklist (ops runbook).
- Migration up on clean DB + DB with sample data.
- WS reconnect + catch-up does not lose messages (per design).
- AI rate limit/quota works.

## 4. Tooling (suggested, TBD to confirm)
- Go: `go test`, integration tags, testcontainers (TBD).
- FE: unit + e2e (Playwright/Cypress TBD).
- CI: lint + unit + minimum integration.

## 5. Minimum quality gates
- No failing tests.
- Migration applies cleanly.
- No contract errors for confirmed WS/REST.
- TBD: coverage target.
