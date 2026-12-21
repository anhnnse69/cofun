---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: MVP operations document at framework level; where real infrastructure numbers do not exist, mark TBD.
---

# Deployment Runbook (MVP)

## 1. Goal
- Deploy CoFun MVP to 1 VPS (Docker Compose) safely and repeatably.

## 2. Preconditions
- Domain/DNS pointed (TBD).
- VPS + Docker + Docker Compose installed.
- Secrets prepared (DB/Redis/JWT/OAuth/R2). Do not commit secrets.
- Deploy image/tag identified (SemVer).

## 3. First deploy (framework)
1. Clone repo / pull release tag.
2. Create production env file from template (TBD: `deploy/.env.example`).
3. Start infrastructure: Postgres + Redis (+ MinIO local only for dev).
4. Run DB migrations.
5. Start API/Web/Proxy.
6. Smoke test:
   - login
   - create hub/study room
   - send/receive realtime message
   - start/pause Pomodoro sync
   - invoke AI (if enabled)

## 4. Update deploy
1. Back up DB before deploy (see `./backup-restore.md`).
2. Pull new image/tag.
3. Run migrations (if any) in a backward-compatible direction.
4. Restart in a sequence appropriate for monolith.
5. Smoke test + monitor logs/metrics.

## 5. Rollback (framework)
- Roll back app to previous tag.
- DB migration rollback only when there is a clear plan; prefer forward-fix.
- Record incident + root cause.

## 6. Configuration to confirm (TBD)
- Reverse proxy: Caddy/Traefik/Nginx.
- TLS/SSL termination.
- Ports, firewall, SSH hardening.
- Secret provisioning process on VPS.

## 7. Post-deploy checklist
- [ ] API healthcheck OK
- [ ] WS connect OK
- [ ] Migration version correct
- [ ] 5xx errors not abnormally increasing
- [ ] Admin audit log working
