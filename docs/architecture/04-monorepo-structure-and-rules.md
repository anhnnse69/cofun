---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Monorepo + Modular Monolith; the first MVP mode is Study; admin MVP is minimal (system settings + audit log), moderation deferred to a later phase.
---

# 04. Monorepo Structure, System Rules & Implementation Roadmap

> **Goal:** Provide a **standard folder structure (Monorepo)** and a **set of technical rules (Engineering Rules)** so you (or an AI coding assistant) can start coding immediately without confusion, keep code clean, maintainable by one person, and ready to split services onto Kubernetes later.

---

## 1. Monorepo Folder Structure (`CoFun/`)

```text
CoFun/
├── apps/
│   ├── web/                        # Frontend User: React 19 + TypeScript + Vite + Tailwind + shadcn/ui
│   │   ├── src/
│   │   │   ├── app/                # Router, Providers (Auth, WS, Query)
│   │   │   ├── features/           # Split by business domain (Vertical Slices)
│   │   │   │   ├── auth/
│   │   │   │   ├── hub/            # Sidebar Hub & Channel list
│   │   │   │   ├── chat/           # Message list (Virtual scroll), Input (Thread: later phase)
│   │   │   │   ├── mode-work/      # Later phase: Mini Kanban (not implemented in MVP)
│   │   │   │   ├── mode-study/     # MVP: synchronized Pomodoro (Micro-lessons/Lofi: later phase)
│   │   │   │   ├── mode-gaming/    # Later phase: Rich Presence, RPG/Party panel
│   │   │   │   └── ai-assistant/   # Streaming AI UI, BYOK settings
│   │   │   ├── components/ui/      # shadcn/ui components
│   │   │   └── lib/                # ws-client.ts, api-client.ts, image-compress.ts
│   │   └── package.json
│   │
│   ├── admin/                      # Frontend Admin: React 19 + Vite + Tailwind + shadcn/ui (separate site, minimal MVP)
│   │   ├── src/
│   │   │   ├── features/
│   │   │   │   ├── system-settings/# MVP: Dynamic configuration (AI Quota, Kill Switch, Feature Flags, Maintenance)
│   │   │   │   ├── audit-logs/     # MVP: Admin audit log lookup (admin_audit_logs)
│   │   │   │   ├── users-hubs/     # Later phase: Ban/Suspend, system_role management
│   │   │   │   ├── ai-governance/  # Later phase: AI token/cost, model switching
│   │   │   │   └── storage-jobs/   # Later phase: R2 GC, create new monthly partition
│   │   │   └── lib/                # admin-api-client.ts (shares schema from packages/shared)
│   │   └── package.json
│   │
│   └── api/                        # Backend: Go Modular Monolith
│       ├── cmd/
│       │   ├── server/main.go      # Monolith entrypoint: Chi HTTP + coder/websocket + shared Asynq worker
│       │   └── worker/main.go      # (Future) Entrypoint for split AI/Background Worker
│       ├── internal/
│       │   ├── config/             # Env config (12-factor app)
│       │   ├── platform/           # Shared infrastructure (pgxpool, Redis/Asynq, Logger, Snowflake, EventBus)
│       │   └── modules/            # INDEPENDENT MODULES (No cross-imports of each other's internals!)
│       │       ├── auth/           # OAuth2, JWT, BYOK encryption, SystemRole middleware
│       │       ├── hub/            # Hub, Room, Membership, RBAC
│       │       ├── chat/           # Messages, cursor pagination, Redis cache (Threads: later phase)
│       │       ├── realtime/       # WebSocket Hub, Heartbeat, Presence, Fan-out
│       │       ├── storage/        # StorageProvider interface (MinIO local / R2 / Cloudinary)
│       │       ├── work/           # Later phase: Kanban tasks API (not implemented in MVP)
│       │       ├── study/          # MVP: Pomodoro Redis sync (Micro-lessons: later phase)
│       │       ├── ai/             # LLM Router (Chi, coder/websocket), Rate Limiter, 3-memory context cap, Streaming
│       │       └── admin/          # /api/admin/v1/* MVP: System Settings + Audit Log (Moderation: later phase)
│       ├── migrations/             # SQL migrations (confirmed: goose; do not use Tomcat's migrate.bat)
│       ├── sqlc.yaml               # Generate type-safe Go code from SQL
│       └── go.mod
│
├── packages/                       # Shared code (pnpm workspace)
│   ├── shared-types/               # TypeScript DTOs, Error Codes, Role Enums
│   ├── ui-config/                  # Shared Tailwind config & shadcn tokens
│   ├── i18n/                       # Typed locale keys & translation helpers
│   └── utils/                      # Pure reusable helpers (unit test when created)
│
├── deploy/
│   ├── docker-compose.dev.yml      # Local: Postgres(pgvector) + Redis/Asynq + MinIO + API(Chi/WS) + Web
│   ├── docker-compose.prod.yml     # VPS: Caddy + API + Postgres + Redis
│   └── k8s/                        # (Reserved) Manifests/Helm when scaling to Kubernetes
│
└── docs/
    ├── README.md                   # Master index
    ├── architecture/               # 01-07 + adr/ + canvas HTML
    └── product/                    # PRD, feature inventory, non-goals
```

---

## 2. System Rules (Engineering & Architecture Rules)

Below are **9 non-negotiable rules** to keep the project from bloating or breaking architecture when working solo:

1. **Rule 1 — No Cross-Imports Between Backend Modules:**
   * `internal/modules/chat` **must not** directly call repositories of `internal/modules/work` or `ai`.
   * Cross-module communication goes only through the **Domain Event Bus** (`platform/eventbus`) or a minimal **Public Service Interface**. This way, splitting `realtime` or `ai` out of the monolith later takes only 1–2 days.
2. **Rule 2 — Database-First & Cursor Pagination:**
   * All complex queries are written in raw SQL + `sqlc`, no heavy ORM.
   * All lists (messages, notifications, tasks) **must use Cursor Pagination** (`id < cursor`), `OFFSET` is forbidden.
3. **Rule 3 — Client-Side Image Compression Before Upload:**
   * Chat images must be compressed in the browser (`maxWidth: 1600px`, `WebP/JPEG 80%`) before requesting a **Presigned URL** to upload directly from Client → MinIO/R2/Cloudinary. The Go Backend **must never** act as a proxy receiving heavy binary files.
4. **Rule 4 — Storage Abstraction (`StorageProvider` Interface):**
   * Business code only calls `storage.GetPresignedUploadURL(...)`. Local points to **MinIO**; production **attachment/chat file = Cloudflare R2** (default), **avatar/transform = Cloudinary (optional)**. No binary proxying through the backend.
5. **Rule 5 — WebSocket (`coder/websocket`) Optimistic UI & Reconnect Catch-up:**
   * Sent messages appear immediately in the UI with a `client_nonce`. When the network drops and reconnects, the client sends `last_message_id` to fetch missed messages via REST API.
6. **Rule 6 — AI Cost Guardrails (Mandatory):**
   * Every endpoint/command calling AI must go through `ai.RateLimiter` (Redis).
   * Never log or return `byok_api_key` in plaintext; decrypt in RAM only at the moment of calling the LLM.
7. **Rule 7 — Small Features, Ship Incrementally (Vertical Slicing):**
   * Do not build all 3 modes at the same time. Complete **Core Chat + the first Mode** running stably before expanding to the next Mode.
8. **Rule 8 — Local Parity (Local Runs Like Production):**
   * All dependent services (PostgreSQL, Redis, MinIO) must start with **1 command `docker compose up -d`**.
9. **Rule 9 — Separate Admin Portal & Mandatory Audit Trail:**
   * `apps/admin` is built and deployed as a separate site (`admin.cofun.app`), **not bundled** into the `apps/web` user app to avoid leaking admin code/endpoints.
   * All system configuration (AI quota, Feature flags, Maintenance mode) is read from **`system_settings` (Redis cache)** so it can be changed live in the Admin UI without redeploying the Go server.
   * Every mutating action from `/api/admin/v1/*` must be written to `admin_audit_logs`.

---

## 3. Phased Rollout

| Phase | Estimated time | Delivery scope (Deliverables) | Completion criteria (Done) |
| :--- | :--- | :--- | :--- |
| **Phase 1: Core Chat & Auth** | Week 1 – 2 | Monorepo, Docker Compose local, Auth (Google/GitHub), Hub/Room, WebSocket Chat + Cursor Pagination + Image Upload (MinIO/R2). | 20 test users chat in real-time smoothly, no dropped messages, images load fast. |
| **Phase 2: Mode Study + AI MVP** | Week 3 – 4 | **Study confirmed**: synchronized Pomodoro + AI Bot streaming + Redis Rate Limit; BYOK TBD. Work (Thread/Kanban) deferred to a later phase. | AI responds streaming < 1.5s, Pomodoro syncs in real-time across tabs. |
| **Phase 3: Hardening & VPS Deploy** | Week 5 – 6 | Automatic partitioning for `messages`, daily Postgres backup to R2, Docker Compose deploy to VPS + Cloudflare Pages/Proxy. | System runs 24/7 on a real domain with cost < $15/month. |
| **Phase 4: Expand remaining Modes** | Month 2 – 3 | Add **Micro-lessons** (advanced Study), **Work/Kanban+Thread** or **Gaming** based on feedback. **Voice/Video:** POC/embed only (Jitsi/LiveKit Cloud) when demand is validated, **no self-hosted SFU** at this stage. | Reach 1,000+ stable MAU; make a go/no-go decision for voice based on real demand. |
