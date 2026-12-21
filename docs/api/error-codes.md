---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Standardize REST/WS error codes as a framework; the final list will be confirmed during implementation.
---

# Error Codes (Framework)

## 1. Proposed format
### REST
```json
{
  "error": {
    "code": "AUTH_UNAUTHORIZED",
    "message": "Unauthorized",
    "details": {},
    "request_id": "..."
  }
}
```

### WebSocket
```json
{
  "op": "ERROR",
  "data": {
    "code": "RATE_LIMITED",
    "message": "...",
    "nonce": "..."
  }
}
```

## 2. Code groups (MVP)
### Auth/AuthZ
- `AUTH_UNAUTHORIZED`
- `AUTH_FORBIDDEN`
- `AUTH_TOKEN_EXPIRED`
- `AUTH_SESSION_REVOKED` (TBD)

### Validation / Resource
- `VALIDATION_FAILED`
- `RESOURCE_NOT_FOUND`
- `CONFLICT`
- `ROOM_ACCESS_DENIED`

### Realtime / Chat
- `WS_BAD_MESSAGE`
- `WS_RESUME_INVALID`
- `MESSAGE_DUPLICATE_NONCE` (idempotent ack case, TBD)

### Rate limit / Cost
- `RATE_LIMITED`
- `AI_QUOTA_EXCEEDED`
- `AI_DISABLED_BY_ADMIN`

### Storage
- `UPLOAD_TYPE_NOT_ALLOWED`
- `UPLOAD_SIZE_EXCEEDED`
- `UPLOAD_PRESIGN_FAILED`

### Internal
- `INTERNAL_ERROR`
- `DEPENDENCY_UNAVAILABLE` (DB/Redis/R2/LLM)

## 3. HTTP mapping (suggested)
- 400: `VALIDATION_FAILED`, `WS_BAD_MESSAGE`
- 401: `AUTH_UNAUTHORIZED`, `AUTH_TOKEN_EXPIRED`
- 403: `AUTH_FORBIDDEN`, `ROOM_ACCESS_DENIED`
- 404: `RESOURCE_NOT_FOUND`
- 409: `CONFLICT`
- 429: `RATE_LIMITED`, `AI_QUOTA_EXCEEDED`
- 500/503: `INTERNAL_ERROR`, `DEPENDENCY_UNAVAILABLE`

## 4. Open questions
- Is an internal numeric `error_code` needed? TBD.
- Should `request_id`/`trace_id` be standardized as mandatory? TBD.
