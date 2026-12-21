---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Load testing is based on capacity assumptions in architecture/01; detailed target numbers will be confirmed after the first test run.
---

# Load Test Plan (MVP)

## 1. Goal
- Validate MVP load assumptions (1k-5k MAU) for realtime chat + pomodoro sync + AI guardrails.

## 2. Input assumptions (from architecture/01)
- 2k concurrent WS connections (target design).
- Peak ~10 msg/s, burst 30-50 msg/s.
- Fan-out ~20 users/room (average), higher burst TBD.
- AI ~2-5 req/s peak.

## 3. Test scenarios
### LT-01 WS Connect/Presence
- Ramp up to 2k WS connections.
- Measure connect success, handshake latency, disconnect rate.

### LT-02 Chat Fan-out
- 100 rooms x 20 users, send 10 msg/s total.
- Burst 30-50 msg/s for 1-5 minutes.
- Measure p95/p99 delivery latency, message loss/dup.

### LT-03 Reconnect/Catch-up
- Drop 10-20% of connections randomly.
- Reconnect + resume/catch-up.
- Measure missing messages, duplicate rate, recovery time.

### LT-04 Pomodoro Sync
- Many study rooms running pomodoro simultaneously.
- Start/pause/reset storm test (small burst).
- Measure client state drift.

### LT-05 AI Guardrails
- Burst AI invoke beyond quota/rate limit.
- Confirm correct blocking (`AI_QUOTA_EXCEEDED`/`RATE_LIMITED`), without taking down WS/chat.

## 4. Environment & tools
- Environment: staging close to production (1 VPS). TBD.
- Tools: k6/ws benchmark/custom Go load tool (TBD).
- Data: synthetic users/rooms/messages.

## 5. Metrics to collect
- WS connect success %, reconnect success %.
- Message send->receive latency p50/p95/p99.
- Error rate (REST/WS), dropped connections.
- CPU/RAM Go app, Postgres, Redis.
- DB query latency for history pagination.

## 6. Pass/Fail (framework, final thresholds TBD)
- No message loss under standard test conditions (except simulated crash cases not yet supported).
- p99 realtime latency within acceptable threshold TBD.
- No VPS resource threshold breach causing OOM/instability.
- Rate limit/AI kill switch works.

## 7. Output
- Result report + bottlenecks + optimization actions.
- Update `architecture/01` if assumptions are off.
