---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
Decision: ADRs are stored in docs/architecture/adr/ (do not create a duplicate docs/adr/). The decisions below were confirmed on 2026-12-21.
---

# ADR Index

## Confirmed decisions (2026-12-21)
- **ADR-001 (confirmed): First MVP mode = Study.** Work/Gaming remain in the later roadmap.
- **ADR-002 (confirmed): Storage.** `file/chat attachment = Cloudflare R2`; `avatar/transform = Cloudinary (optional)`.
- **ADR-003 (confirmed): Voice/Video.** Not self-built in MVP; v0.4.0 is POC/embed only (Jitsi/LiveKit Cloud) when demand is validated, no self-hosted SFU.
- **ADR-004 (confirmed): Very minimal admin MVP.** Only `system settings` + `audit log`; moderation (ban/suspend user/hub) is deferred to a later phase.
- **ADR-005 (confirmed): The MVP-ready document set for this round = 6 minimum groups** (product/api/security/ops/engineering/ai) + ADR index.
- **ADR-006 (confirmed): Document metadata.** Language: Vietnamese. Default header: `Status: Draft`, `Owner: Nguyễn Nhật Anh`, `Last updated: 2026-12-21`.
  - **Amendment (2026-12-22): Documentation language is English.** The 2026-12-21 "Language: Vietnamese" line above is kept only as history; all other document metadata stays unchanged.
- **ADR-007 (confirmed): Canonical stack.** Go router = `Chi`; WS = `coder/websocket`; job = `Asynq` (Redis); proxy = `Caddy`; default AI = `Gemini 2.5 Flash-Lite` (+ `GPT-5 nano` for BYOK); K8s/Helm deferred. Details: `../05-tech-canonical.md`.
- **ADR-008 (confirmed): Admin MVP scope.** Only system settings (quota/kill switch/feature flags) + audit log. No users-hubs moderation, AI governance, R2 GC/partition UI in MVP (see `../06-frontend-design.md`).

## How to use
- When there is a new decision: create `ADR-00X-<slug>.md` in this directory.
- ADR status: `Proposed` -> `Accepted` -> `Superseded`.
- If a decision changes, create a new ADR and mark the old ADR as `Superseded` (do not delete history).
