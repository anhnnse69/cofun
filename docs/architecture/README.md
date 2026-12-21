---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Consolidate architecture from the initial research notes; the confirmed MVP mode is Study (see `adr/README.md`).
---

# CoFun — Practical Production System Design

> **Goal:** Design the architecture, database, Monorepo structure, and capacity model for **CoFun** — a 3-in-1 group platform (**Gaming** like Discord, **Work** compact like Zalo + professional like Slack, **Study** with Pomodoro & Micro-lessons) integrated with a **shared-context AI Bot**, optimized for **1–2 developers** with an operating cost of **~$7–$22/month** for **1,000–5,000 MAU**.

---

## Document index

| Document | Main content |
| :--- | :--- |
| **[01. Product Direction & Capacity Math](./01-product-and-capacity-math.md)** | Unifies 3 modes (Gaming/Work/Study) into 1 core data model; analyzes Discord numbers (MongoDB → Cassandra → ScyllaDB) to calculate Read/Write QPS, WebSocket fan-out, storage, and AI for a scale of thousands of users. |
| **[02. System Architecture & Cost Optimization](./02-architecture-and-tech-stack.md)** | **Go Modular Monolith** + React/Vite/shadcn + PostgreSQL (`pgvector`) + Redis + Cloudflare R2/Cloudinary architecture; BOM cost estimate ($0 local, ~$7–$22/mo prod) and the pod-splitting roadmap to **Kubernetes (K8s)**. |
| **[03. Database & Real-time Protocol Design](./03-database-and-realtime-design.md)** | Production-ready PostgreSQL schema (Snowflake ID, Cursor Pagination, monthly `messages` partitioning, `pgvector` RAG); WebSocket fan-out flow, Pomodoro sync via Redis, and AI cost-control mechanism (Rate Limit + BYOK). |
| **[04. Monorepo Structure, Rules & Roadmap](./04-monorepo-structure-and-rules.md)** | Monorepo tree (`apps/web`, `apps/admin`, `apps/api`, `deploy/`), **9 mandatory Engineering Rules** to avoid architecture breakage when working solo, and a 6-week MVP roadmap. |
| **[05. Canonical Stack](./05-tech-canonical.md)** | Single source of truth for technology: Chi + coder/websocket + Asynq + Caddy + Gemini Flash-Lite; consistent scale thresholds across docs and canvas. |
| **[06. Frontend Design Detail](./06-frontend-design.md)** | Detailed design for `apps/web` (routes, state, WS/optimistic UI, Pomodoro, upload) and minimal `apps/admin` (settings + audit log). |
| **[07. Backend Design Detail](./07-backend-design.md)** | Detailed design for `apps/api`: module boundaries, transport/service/repo layers, REST/WS, DB queries, AI lifecycle, storage, jobs, error handling. |
| **[🎨 Interactive HTML5 Canvas Studio](./architecture-canvas.html)** | **Open directly in a browser** to view the architecture diagram with technology logos, data-flow effects, drag-and-drop customization, load simulation (drag MAU/DAU/Message sliders to auto-calculate QPS & cost), and export PNG / Config JSON. |

---

## Original reference materials (Research)

* [sample-discord.txt](../research/discord/sample-discord.txt) & [0174-discord-store-messages.png](../research/discord/0174-discord-store-messages.png) — Reference material on Discord's message-storage evolution.
* Initial notes (kept as-is for cross-reference): [hint-ai-01.md](../research/hint-ai-01.md), [hint-ai-02.md](../research/hint-ai-02.md), [hint-ai-03.md](../research/hint-ai-03.md), [prompt.txt](../research/prompt.txt), [pipeline-gihub.md](../release/pipeline-gihub.md).
