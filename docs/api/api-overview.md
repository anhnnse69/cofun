---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-23
Decision: Centralize API documentation with interactive Swagger UI (dev) + OpenAPI 3.0.3 spec + Markdown protocol specs.
---

# CoFun API Overview

CoFun API documentation is organized into **4 clear layers** for quick lookup, live testing, and modular expansion:

| Component | Location | Purpose |
| :--- | :--- | :--- |
| **Interactive Swagger UI (Dev)** | `GET http://localhost:8080/docs` | Visual UI to inspect schemas, test requests/responses, and authorize with Bearer JWT (`APP_ENV=dev`). |
| **OpenAPI 3.0.3 Spec (Machine-readable)** | [apps/api/internal/app/openapi.yaml](../../apps/api/internal/app/openapi.yaml) (`GET /openapi.yaml`) | Canonical REST contract for implemented endpoints; ready to import into Postman, Insomnia, or Scalar. |
| **REST Contract & Conventions** | [rest-api.md](./rest-api.md) | Shared conventions: Auth, Refresh Cookie, `Idempotency-Key` (24h), Rate Limit headers, Cursor Pagination, and MVP endpoint roadmap. |
| **WebSocket Protocol** | [ws-protocol.md](./ws-protocol.md) | Envelope spec (`op / event_id / ts / room_id / nonce / data`), connection lifecycle, chat, presence, Pomodoro, and AI streaming. |
| **Error Codes** | [error-codes.md](./error-codes.md) | Standard error envelope `{ error: { code, message, request_id, details? } }` and HTTP status mapping. |

---

## Quick Auth Testing in Swagger UI

1. Start local infrastructure and the API server:
   ```bash
   pnpm infra:up
   pnpm dev:api
   ```
2. Open `http://localhost:8080/docs` in your browser.
3. Call `POST /api/v1/auth/oauth/{provider}/callback` with `provider = google` and body `code = "mock-google-user"` (or `"mock-google-admin"` to test `super_admin` permissions).
4. Copy the returned `access_token`, click **Authorize** in Swagger UI, and paste the token under `BearerAuth` to call `/api/v1/me` and `/api/admin/v1/*`.

---

## Updating Docs for New Modules

When implementing a new module (`hub`, `study`, `chat`, `ai`, `admin`), update in lockstep:

1. Add the tag, paths, and schemas to `apps/api/internal/app/openapi.yaml` (Swagger UI picks up changes automatically via `//go:embed`).
2. Promote endpoints from `TBD` to confirmed contracts in [rest-api.md](./rest-api.md) and `packages/shared-types`.
