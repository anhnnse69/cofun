---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
Decision: MVP security framework; admin MVP is minimal (system settings + audit log), no moderation. AuthN uses Google/GitHub OAuth + JWT access (15m) + refresh cookie rotation; admin endpoints require `super_admin`.
---

# AuthZ Matrix (MVP Framework)

## 1. Principles
- Separate 2 permission tiers:
  - **Hub/Room role** (community scope): `owner | admin | member`
  - **System role** (platform scope): `super_admin | support | user` (minimum)
- Default deny; allow by role + membership + room visibility.
- Every admin action must pass `system_role` check and be written to `admin_audit_logs`.

## 2. Roles (MVP)
### Hub/Room
- `owner`: manages hub, room, membership.
- `admin`: manages room/membership within hub (scope TBD).
- `member`: uses allowed room features.

### System
- `super_admin`: allowed `/api/admin/v1/*` (MVP: system settings + audit logs only).
- `support`: enum reserved; no moderation endpoints in MVP.
- `moderator`: enum reserved; no moderation endpoints in MVP.
- `user`: normal `/api/v1/*` access, including `/api/v1/me`; no access to `/api/admin/v1/*`.

## 3. Matrix (MVP)
| Action | user (member) | hub admin | hub owner | support | moderator | super_admin |
|---|---:|---:|---:|---:|---:|---:|
| `GET /api/v1/me` (self) | Yes | Yes | Yes | Yes | Yes | Yes |
| View/join allowed room | Yes | Yes | Yes | No (unless also a member) | No (unless also a member) | No (unless also a member) |
| Send/read messages in room they belong to | Yes | Yes | Yes | No | No | No |
| Control Pomodoro (start/pause/reset) | TBD | TBD | Yes | No | No | No |
| Invoke AI in room | Yes (with quota) | Yes | Yes | No | No | No |
| Read system settings (`/api/admin/v1/system-settings`) | No | No | No | No (MVP) | No (MVP) | Yes |
| Update system settings | No | No | No | No | No | Yes |
| View audit logs (`/api/admin/v1/audit-logs`) | No | No | No | No (MVP) | No (MVP) | Yes |
| Ban/Suspend user/hub | No (MVP) | No (MVP) | No (MVP) | No (MVP) | No (MVP) | No (MVP) |

## 4. Mandatory constraints
- Check room/hub membership before every WS event and REST room action.
- Private room: only members with a valid invite/join are allowed (invite mechanism TBD).
- Admin API separated (`/api/admin/v1/*`) + dedicated authZ middleware.
- Audit log for every mutating action from admin.

## 5. Open questions
- Who can control Pomodoro: host-only or every member? TBD.
- When (post-MVP) do `support`/`moderator` gain read-only or moderation permissions? TBD (pending confirmation).
