---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: MVP security framework; admin MVP is minimal (system settings + audit log), no moderation.
---

# AuthZ Matrix (MVP Framework)

## 1. Principles
- Separate 2 permission tiers:
  - **Hub/Room role** (community scope): `owner | admin | member`
  - **System role** (platform scope): `super_admin | support | user` (minimum)
- Default deny; allow by role + membership + room visibility.
- Every admin action must pass `system_role` check and be written to `admin_audit_logs`.

## 2. Roles (MVP proposal)
### Hub/Room
- `owner`: manages hub, room, membership.
- `admin`: manages room/membership within hub (scope TBD).
- `member`: uses allowed room features.

### System
- `super_admin`: full MVP admin permissions.
- `support`: read-only admin (TBD).
- `user`: no access to `/api/admin/v1/*`.

## 3. Matrix (MVP)
| Action | member | hub admin | hub owner | support | super_admin |
|---|---:|---:|---:|---:|---:|
| View/join allowed room | Yes | Yes | Yes | No (unless also a member) | No (unless also a member) |
| Send/read messages in room they belong to | Yes | Yes | Yes | No | No |
| Control Pomodoro (start/pause/reset) | TBD | TBD | Yes | No | No |
| Invoke AI in room | Yes (with quota) | Yes | Yes | No | No |
| Read system settings | No | No | No | TBD | Yes |
| Update system settings | No | No | No | No | Yes |
| View audit logs | No | No | No | TBD | Yes |
| Ban/Suspend user/hub | No (MVP) | No (MVP) | No (MVP) | No | No (MVP) |

## 4. Mandatory constraints
- Check room/hub membership before every WS event and REST room action.
- Private room: only members with a valid invite/join are allowed (invite mechanism TBD).
- Admin API separated (`/api/admin/v1/*`) + dedicated authZ middleware.
- Audit log for every mutating action from admin.

## 5. Open questions
- Does support have read-only settings/audit permission? TBD.
- Who can control Pomodoro: host-only or every member? TBD.
- Is a `moderator` role needed in MVP? (not used by default).
