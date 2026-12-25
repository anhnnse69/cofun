---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
Decision: BYOK and sensitive secrets must have a key-management process; this is an MVP framework, specific KMS not confirmed. Auth and BYOK env contracts are confirmed for Step 4; actual AI provider calls remain Step 7.
---

# Secrets & Key Management (MVP Framework)

## 1. Scope
- BYOK API keys (Gemini/OpenAI/...)
- JWT signing secrets / refresh token secrets
- DB/Redis/R2 credentials
- OAuth client secrets

## 2. Principles
- Do not log plaintext secrets/keys.
- Do not return BYOK key to client after saving (only "configured" status).
- Decrypt BYOK key in RAM right before calling provider; do not persist plaintext.
- Keep runtime secrets separate from source code (env/secret manager).
- Auth/AI secrets are env-only; config loading fails fast and logs only redacted presence.

## 3. Confirmed env contract (Step 4)
| Name | Purpose | Note |
|---|---|---|
| `JWT_SIGNING_KEY` | HS256 access-token signing key | secret; rotate with dual-verify window TBD |
| `GOOGLE_CLIENT_ID` / `GOOGLE_CLIENT_SECRET` | Google OAuth | secret values only in env |
| `GITHUB_CLIENT_ID` / `GITHUB_CLIENT_SECRET` | GitHub OAuth | secret values only in env |
| `OAUTH_REDIRECT_BASE_URL` | OAuth callback base URL | non-secret |
| `CORS_ALLOWED_ORIGINS` | CORS allowlist (comma-separated) | non-secret |
| `BYOK_MASTER_KEY` | 32-byte base64 AES-256-GCM master key | secret; never log |
| `BYOK_KEY_VERSION` | active key version prefix (default `v1`) | stored with ciphertext for rotation |

## 4. BYOK (confirmed MVP contract)
- Algorithm: AES-256-GCM.
- Master key: `BYOK_MASTER_KEY` is a 32-byte key encoded as base64; `BYOK_KEY_VERSION` defaults to `v1`.
- Ciphertext format: `<version>:<base64_nonce>:<base64_ciphertext>` (ciphertext includes the GCM tag). This allows future key rotation without schema migration.
- Data stored in DB: ciphertext string in `users.byok_api_key_enc` plus provider metadata; plaintext exists only in memory during encrypt/decrypt.
- Step 4 delivers helper + tests only; no AI provider call path.

## 5. Rotation (framework)
- Master key rotation: add a new `BYOK_KEY_VERSION` key, decrypt with old key, re-encrypt with new key; dual-key decrypt window TBD.
- JWT secret rotation: TBD (needs key id / dual-verify window support).
- OAuth/infra secrets rotation: TBD periodic schedule.

## 6. Logging/Telemetry
- Mask all sensitive fields (`api_key`, `authorization`, `token`, `secret`, `cookie`, `byok`).
- Admin audit log must not store old/new secret values; store only change metadata.

## 7. Backup/Restore related to secrets
- DB backup contains BYOK ciphertext -> backup access must be controlled.
- Restore process must ensure master key compatibility. TBD.

## 8. Open questions
- Where is the master key stored in production MVP (Docker secret/env file/vault)? TBD.
- Support "test key" before saving? TBD.
- Support delete key / rotate key per user? TBD.
