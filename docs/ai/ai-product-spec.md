---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: AI MVP serves Study mode first; it must have cost guardrails and must not exceed user permissions.
---

# AI Product Spec (MVP)

## 1. Product goal
- Support study groups in a Study room: summarize, explain, suggest next learning steps.
- Respond quickly with streaming for realtime UX.

## 2. MVP use cases (Study-first)
- Summarize recent chat messages in the room.
- Q&A based on study room context (latest messages + allowed context).
- End-of-Pomodoro support: short progress summary (TBD automatic or manual trigger).

## 3. Not in MVP
- Agent automatically performs actions outside the scope of an authorized room.
- Access data outside hub/room that the user is not allowed to access.
- Voice/video AI.
- Automatic moderation enforcement.

## 4. UX/Flow (framework)
1. User invokes AI in room (`/ai ...` or button).
2. Server checks authz + quota/rate limit + kill switch.
3. Server creates request, streams chunks to client.
4. Save AI message (and minimum metadata) per policy.

## 5. Context & Data Inputs (framework)
- Recent messages in the room (cursor window TBD).
- Minimum room/hub metadata needed for prompt.
- Do not put secrets/BYOK key into prompt/log.
- Long-term RAG/memory: use at most 3 `ai_memories` segments (pgvector) for context cap; embedding/advanced RAG pipeline **deferred — not used in MVP** (see `../architecture/05-tech-canonical.md`).

## 6. Required guardrails
- Rate limit by user/room/global (Redis).
- Daily quota (system config).
- Admin kill switch.
- Timeout + limited retry (TBD).
- Provider fallback (TBD).

## 7. BYOK
- Architecture decision: support BYOK (already confirmed in architecture).
- MVP delivery: TBD (may be later but keep design ready).
- If enabled: minimal UX for test/save/delete key TBD.

## 8. Measurement
- AI requests/day/user.
- Provider/timeout/rate-limit error rate.
- First token latency / total response time.
- Estimated cost/day (calculation method TBD).

## 9. Open questions
- AI only responds when invoked or has a proactive mode? (MVP default: only when invoked).
- Standard prompt template for Study mode? TBD.
- Save thumbs up/down feedback in MVP? TBD.
