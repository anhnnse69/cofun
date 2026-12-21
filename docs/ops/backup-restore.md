---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Backup/restore is mandatory before public MVP; detailed RPO/RTO and schedule pending confirmation.
---

# Backup & Restore (MVP Framework)

## 1. Goal
- Protect PostgreSQL data and important configuration for recovery when incidents happen.

## 2. Backup scope
- PostgreSQL (required): users, hubs, rooms, messages, study states/tasks, settings, audit logs.
- Redis: not a primary source of truth (cache/presence loss acceptable), no default backup. TBD.
- R2 attachments: object storage durability per provider; lifecycle/GC policy needed.
- Secrets/env: back up separately and securely (not in the same channel as DB dump). TBD.

## 3. Proposed policy (TBD to confirm)
- Full DB backup: daily (TBD time).
- Retention: TBD (e.g. 7/30 days).
- Backup encryption: TBD.
- Store offsite copy (R2/S3-compatible different region) TBD.

## 4. Backup process (framework)
1. Run scheduled `pg_dump`/snapshot.
2. Compress + encrypt backup file.
3. Upload to backup storage.
4. Log result + alert on failure.
5. Verify checksum/file size.

## 5. Restore process (framework)
1. Select a valid backup point.
2. Provision a clean Postgres environment.
3. Restore dump/snapshot.
4. Run missing migrations (if version compatibility requires).
5. Verify integrity (user/login, room/message, audit logs).
6. Switch traffic after smoke test.

## 6. RPO/RTO (TBD)
- Target RPO: TBD.
- Target RTO: TBD.
- Requirement: perform periodic restore drills (TBD frequency).

## 7. Restore drill checklist
- [ ] Latest backup restores successfully
- [ ] App connects to restored DB OK
- [ ] Chat/study/admin settings data is readable
- [ ] Audit log remains intact
- [ ] Record actual restore time
