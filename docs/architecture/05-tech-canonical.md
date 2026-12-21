---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Canonical stack for all docs + HTML report: Chi + coder/websocket + Asynq + Caddy + Gemini Flash-Lite; K8s/Helm deferred; any old choices remain reference only.
---

# 05. Canonical Stack (Single Source of Technology Truth)

> This file is the **only** place that decides technology names used in docs, the HTML canvas, AGENTS.md, and skills. If another file still mentions an old variant, treat it as a documentation error that must be fixed according to the table below. Research notes (`docs/research/`) are kept as-is for historical cross-reference.

## 1. Standardization table

| Component | **Canonical (use everywhere)** | Old variant (no longer used as standard) | Note |
|---|---|---|---|
| Frontend | **React 19 + TypeScript + Vite + Tailwind + shadcn/ui** | React (no version stated), Vercel | Host: **Cloudflare Pages** |
| API router | **Go `Chi`** | `Fiber` | Chosen to stay close to standard `net/http`, easy middleware/admin |
| WebSocket | **`coder/websocket`** | `Gorilla WebSocket` | Used together for `apps/api` WS Hub |
| DB | **PostgreSQL 16+** (`pgxpool` + `sqlc`) | MongoDB/Cassandra/Scylla in Phase 1 | `pgvector` is ready, advanced RAG deferred |
| ID | **Snowflake BIGINT** | `UUIDv7` (fallback option) | Time-ordered, cursor pagination |
| Cache/PubSub | **Redis 7 / Valkey** | — | Presence, recent cache, fan-out, rate limit |
| Background job | **Asynq** (Redis-backed) | Redis Streams / Asynq "or" | Streams/NATS/RabbitMQ only considered when splitting services (later phase) |
| Storage | **R2 = attachment/materials**; **Cloudinary = avatar/transform (optional)**; **MinIO = local** | "R2 or Cloudinary" loosely stated | No binary proxying through Go |
| AI default | **Gemini 2.5 Flash-Lite** | "OpenAI nano", "GPT nano" (shorthand) | BYOK provider: **GPT-5 nano**; specific timeout/fallback: `TBD` |
| Proxy/TLS | **Cloudflare Free + Caddy** | Cloudflare Tunnel (optional) | `admin.cofun.app` + Zero Trust |
| Local/Prod run | **Docker Compose** (dev + prod VPS) | — | K8s/Helm: **deferred, not installed in MVP** |
| Versioning | **SemVer `v0.x.y`** | — | See `../release/pipeline-gihub.md` |

## 2. Scale thresholds (consistent across docs + canvas)

| MAU milestone | Action | Status |
|---|---|---|
| 1k – 5k (MVP target) | 1 VPS, Docker Compose, shared Postgres + Redis | Currently applied |
| 5k – 15k | Vertical scale VPS; split DB if needed | Roadmap |
| ~15k – 50k | Split WS Gateway + worker to K8s; Redis Pub/Sub between pods; PG read replica | **Deferred** (canvas: Future Scale) |
| 100k+ | Archive partitions to R2; consider ScyllaDB | Research only |

> The HTML canvas uses the label `>15k MAU` for K8s; older docs that said `20.000+` were corrected to `~15.000` to match.

## 3. Rules when touching new technology
- Do not add packages/frameworks outside the table above while working on MVP (per `AGENTS.md`).
- Want to change the canonical choice -> create a new ADR in `./adr/` + update this file + the HTML canvas + AGENTS/skills in the same commit.
- The `research/` section is kept verbatim; when citing it, clearly say "historical material".
