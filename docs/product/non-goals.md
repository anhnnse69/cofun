---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: MVP non-goals to keep scope small; aligned with decisions 1A/2A/3B/4B.
---

# Non-goals (MVP)

## Not in MVP
- **Self-hosted Voice/Video** (self-operated SFU/TURN).
- **Voice/Video integrated by default**; only consider POC/embed (Jitsi/LiveKit Cloud) in a later phase when demand is validated.
- **Gaming mode** (rich presence, RPG state) beyond the core architecture already prepared.
- **Full Work mode** (advanced threads + full kanban) — it is only a mode after Study.
- **Full admin moderation** (ban/suspend user/hub, complaint workflow) — deferred to a later phase.
- **Mobile native app** (iOS/Android).
- **End-to-end encryption** for chat.
- **Advanced search / large-scale full-text** (beyond minimum needs TBD).
- **Multi-region / geo-replication**.
- **Complex self-serve billing**.

## Only minimal if needed
- Admin: system settings + audit log (enough to operate MVP).
- AI: core features + cost guardrails; no complex agent automation.
- Storage: R2 for attachments; Cloudinary only optional for avatar/transform.

## Reasons
- Reduce operational complexity for a small team (1-2 people).
- Keep infrastructure/development cost low.
- Focus on validating the core value of Study mode first.
