---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: BYOK and sensitive secrets must have a key-management process; this is an MVP framework, specific KMS not confirmed.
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

## 3. BYOK (proposed)
- Algorithm: AES-256-GCM (already stated in architecture).
- Data stored in DB: ciphertext + nonce/iv + tag/required metadata (detailed schema TBD).
- Master key:
  - MVP: env/secret file on VPS (specific mechanism TBD)
  - Later: KMS/secret manager (TBD)

## 4. Rotation (framework)
- Master key rotation: TBD (needs re-encrypt process).
- JWT secret rotation: TBD (needs key id / dual-verify window support).
- OAuth/infra secrets rotation: TBD periodic schedule.

## 5. Logging/Telemetry
- Mask all sensitive fields (`api_key`, `authorization`, `token`, `secret`).
- Admin audit log must not store old/new secret values; store only change metadata.

## 6. Backup/Restore related to secrets
- DB backup contains BYOK ciphertext -> backup access must be controlled.
- Restore process must ensure master key compatibility. TBD.

## 7. Open questions
- Where is the master key stored in MVP (Docker secret/env file/vault)? TBD.
- Support "test key" before saving? TBD.
- Support delete key / rotate key per user? TBD.
