---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Modular Monolith (Go) + PostgreSQL + Redis; storage confirmed as attachment=R2, avatar/transform=Cloudinary (optional); voice/video is POC/embed only (Jitsi/LiveKit Cloud) in a later phase.
---

# 02. System Architecture & Cost / Staffing Optimization

> **Design principle:** **Modular Monolith (a monolith with strictly separated modules)** + **Monorepo**. Absolutely suitable for **1–2 developers** to build fast, debug centrally, and keep operating cost under **$20/month**, while **leaving clear boundaries (interfaces & event bus)** to split services onto Kubernetes (K8s) from ~15,000 MAU (**deferred in MVP**). Canonical stack: [`05-tech-canonical.md`](./05-tech-canonical.md).

---

## 1. Standardized Tech Stack (Production-Ready)

| Layer | Selected technology | Why it optimizes cost & staffing (Solo / Small Team) |
| :--- | :--- | :--- |
| **Frontend** | **React 19 + TypeScript + Vite + Tailwind CSS + shadcn/ui** *(single standard)* | `shadcn/ui` gives Slack/Discord-quality UI immediately without spending time writing components from scratch. Static build hosted **100% free** on **Cloudflare Pages** (unlimited bandwidth). |
| **Backend API & WS** | **Go 1.23+ — Router `Chi` + `coder/websocket`** *(canonical; do not use Fiber/Gorilla in main docs)* | Go uses very little RAM (**~30–60 MB for 2,000 WebSocket connections**), compiles into **a single binary**, and has no heavy GC pauses like the JVM (avoiding Cassandra's pitfall at Discord). |
| **Primary database** | **PostgreSQL 16+** + **`pgvector`** extension | Stores User, Hub, Room, Message (Partitioned), Study Lesson, and `ai_memories` in **the same DB**. Uses at most 3 context segments for AI (cap); **advanced RAG is deferred** (see `07-backend-design.md`). |
| **Cache, Pub/Sub & Queue** | **Redis 7 / Valkey** + **Asynq** (Redis-backed) for background jobs | 4 MVP jobs: (1) Presence TTL, (2) Cache 50 latest messages/room, (3) Pub/Sub real-time & Pomodoro sync, (4) AI Rate Limit + job queue. `Redis Streams/NATS/RabbitMQ` are only considered when splitting services (see `05-tech-canonical.md`). |
| **File & Media Storage** | **Local:** MinIO (S3-compatible)<br>**Prod:** **Cloudflare R2** (primary attachments) + **Cloudinary (optional, avatar/transform)** | **MVP decision:** chat/file attachments/study materials are stored on **Cloudflare R2** (0 egress, S3-compatible). **Cloudinary is optional only** for avatar/transform/thumbnail; if transforms are not needed, use R2 for avatars to keep it simple. |
| **AI Gateway** | **Gemini 2.5 Flash-Lite** (default) + **GPT-5 nano** (BYOK/alternate) | Google AI Studio Free tier (15 RPM, 1M tokens/day) for the testing stage. Supports **BYOK (Bring Your Own Key)** encrypted with AES-256-GCM; specific provider fallback/timeout: `TBD`. |
| **Infra & Deploy** | **Docker + Docker Compose** (local + prod VPS) + **Caddy** reverse proxy<br>**K8s/Helm: deferred** (from ~15k MAU) | Local and VPS run identically via `docker-compose.yml`. Cloudflare Free proxy is the outer layer; **Cloudflare Tunnel** is an optional alternative (Caddy is chosen as canonical). |

---

## 2. Modular Monolith Architecture & Service-Split Roadmap (Scale Path)

Instead of writing tangled code (spaghetti monolith) or splitting into 10 microservices from day one, the Go Backend is divided into **independent Modules** communicating through **Go Interfaces & an Internal Event Bus**:

```text
[Client: React + Vite (Cloudflare Pages)]
        │
        ├── HTTPS (REST API) ──────────────────────┐
        └── WSS (WebSocket)  ──────────────────────┤
                                                   ▼
                                      [Cloudflare Free Proxy / WAF]
                                                   │
                                                   ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                     SINGLE VPS (Docker Compose)                         │
│                                                                         │
│  ┌───────────────────────────────────────────────────────────────────┐  │
│  │               COFUN GO MODULAR MONOLITH (1 Binary)                │  │
│  │                                                                   │  │
│  │  [Auth Module]    [Hub & Room]    [Chat & Thread]   [Storage]     │  │
│  │        │                │                │              │         │  │
│  │        └────────────────┴───────┬────────┴──────────────┘         │  │
│  │                                 ▼                                 │  │
│  │                    [Internal Event Bus / Interface]               │  │
│  │                         │                 │                       │  │
│  │                         ▼                 ▼                       │  │
│  │              [Realtime WS Hub]      [AI & Study Workers]          │  │
│  │              (Fan-out, Presence)    (Pomodoro, LLM stream)        │  │
│  └─────────────────────────┬─────────────────┬───────────────────────┘  │
│                            │                 │                          │
│                            ▼                 ▼                          │
│                   [Redis / Valkey]     [PostgreSQL 16 + pgvector]       │
└────────────────────────────┴─────────────────┴──────────────────────────┘
                             │                 │
                             ▼                 ▼
                [Cloudflare R2 / Cloudinary]  [LLM APIs (Gemini / BYOK)]
```

### Exit path to scale onto Kubernetes (15,000+ MAU — deferred in MVP)
Thanks to communication through an **Event Bus Interface** and **Stateless JWT/Redis Session**:
1. **Step 1 (5,000–15,000 MAU):** Upgrade the VPS (Vertical Scale to 8 vCPU, 16GB RAM) or move PostgreSQL to a Managed DB / separate VPS.
2. **Step 2 (15,000–50,000 MAU):** Split **`Realtime WS Hub`** into a separate pod on K8s (`cmd/ws-gateway`) running multiple replicas, using **Redis Pub/Sub** (or NATS) to synchronize messages between WS pods.
3. **Step 3 (50,000+ MAU):** Split **`AI & Background Worker`** (`cmd/worker`); use an appropriate queue (currently **Asynq**; consider RabbitMQ/NATS after pod split) to auto-scale by AI queue depth; add a PostgreSQL Read Replica for chat history.

---

## 3. Practical Cost Model (Cost BOM)

### Stage 0: Local development (`$0 / month`)
* Run everything with `docker-compose.dev.yml`: Go API (Air hot-reload) + PostgreSQL (`pgvector`) + Redis + MinIO (S3/R2 simulation) + Frontend Vite.
* No cloud dependency while coding.

### Stage 1: MVP & Production 1,000–5,000 MAU (`~$10 – $25 / month`)

| Item | Recommended provider | Configuration | Cost / month |
| :--- | :--- | :--- | :--- |
| **Primary VPS** | **Hetzner CX22 / CX32** or **Contabo Cloud VPS** | 2–4 vCPU, 4–8 GB RAM, 80–100 GB NVMe SSD | **$6.00 – $8.50** |
| **Frontend Hosting** | **Cloudflare Pages** | Static SPA + Global CDN + Auto SSL | **$0** (Free) |
| **Proxy & DDoS** | **Cloudflare Free** | DNS + SSL + Basic WAF + Rate Limit | **$0** (Free) |
| **Object Storage** | **Cloudflare R2** (+ Cloudinary Free for Avatar) | 10 GB Free, $0 Egress | **$0 – $1.00** |
| **AI API Budget** | **Google AI Studio (Gemini Flash-Lite)** + BYOK | Hard Cap budget $10/month | **$0 – $10.00** |
| **Domain** | `.com` / `.vn` | Annual renewal (~300k–750k VND/year) | **~$1.00 – $2.50** |
| **TOTAL** | | | **~$7 – $22 / month** (~180k – 550k VND) |

> [!TIP]
> **Strategy to keep staffing cost = 1 person:**
> - Use **SQLC** (generate type-safe Go code from raw SQL) or `pgx` instead of a heavy ORM that is hard to optimize.
> - Use **OpenAPI / TypeScript codegen** (or share a standard schema) so Frontend and Backend never drift in types.
> - Do not build a complex Auth system yourself: support **OAuth2 (Google, GitHub, Discord)** + Magic Link / standard Email-Password with short-lived JWT + Refresh Token.
