---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Snowflake ID + cursor pagination + monthly `messages` partitioning; Redis for presence/pomodoro/cache; BYOK encrypted with AES-256-GCM.
---

# 03. Database (PostgreSQL) & Real-time Protocol Design

> **Goal:** Ensure the system reads/writes messages smoothly at **p99 < 20ms**, without index bloat or slow pagination when reaching tens of millions of messages, while serving all 3 modes (Gaming, Work, Study).

---

## 1. ID & Partitioning strategy (lessons from Discord)

1. **Use Snowflake ID (`BIGINT` 64-bit) or `UUIDv7` for `messages.id`:**
   * It is **time-ordered** → B-Tree indexes append at the end only, avoiding page-split fragmentation like random UUIDv4.
   * **Never use `OFFSET` for chat pagination.** Always use **Cursor Pagination**:
     ```sql
     SELECT id, sender_id, content, attachments, created_at
     FROM messages
     WHERE room_id = $1 AND id < $2 -- $2 is last_seen_message_id
     ORDER BY id DESC
     LIMIT 50;
     ```
2. **Partition the `messages` table by month (`PARTITION BY RANGE (created_at)`):**
   * Each month ~2.5 million messages (~2 GB) sit neatly in a separate partition.
   * The current month's index always **fits in RAM** (avoiding Discord's 2015 MongoDB issue).
   * Easily `DETACH PARTITION` and archive data older than 2 years to Cloudflare R2 without table locks (zero-downtime).

---

## 2. Core Database Schema (PostgreSQL 16+ & pgvector)

```sql
-- Enable the vector extension for AI Bot RAG
CREATE EXTENSION IF NOT EXISTS vector;

-- 1. Users & AI settings (BYOK)
CREATE TABLE users (
    id              BIGINT PRIMARY KEY, -- Snowflake ID
    username        VARCHAR(32) UNIQUE NOT NULL,
    display_name    VARCHAR(64) NOT NULL,
    email           VARCHAR(255) UNIQUE NOT NULL,
    avatar_url      TEXT,
    password_hash   TEXT,               -- Nullable if only OAuth is used
    byok_provider   VARCHAR(20),        -- 'gemini' | 'openai' | 'anthropic' | NULL
    byok_api_key_enc BYTEA,             -- AES-256-GCM encrypted with the server Master Key
    system_role     VARCHAR(16) NOT NULL DEFAULT 'user', -- 'user' | 'support' | 'moderator' | 'super_admin'
    is_banned       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 2. Hub (Server / Workspace / Class)
CREATE TABLE hubs (
    id              BIGINT PRIMARY KEY,
    name            VARCHAR(100) NOT NULL,
    slug            VARCHAR(100) UNIQUE NOT NULL,
    primary_mode    VARCHAR(16) NOT NULL DEFAULT 'work', -- 'gaming' | 'work' | 'study'
    owner_id        BIGINT NOT NULL REFERENCES users(id),
    icon_url        TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE hub_members (
    hub_id          BIGINT NOT NULL REFERENCES hubs(id) ON DELETE CASCADE,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role            VARCHAR(16) NOT NULL DEFAULT 'member', -- 'owner' | 'admin' | 'member'
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (hub_id, user_id)
);

-- 3. Room (Channel in a Hub)
CREATE TABLE rooms (
    id              BIGINT PRIMARY KEY,
    hub_id          BIGINT NOT NULL REFERENCES hubs(id) ON DELETE CASCADE,
    name            VARCHAR(80) NOT NULL,
    mode_type       VARCHAR(16) NOT NULL DEFAULT 'chat', -- 'chat' | 'kanban' | 'study' | 'rpg'
    topic           TEXT,
    is_private      BOOLEAN NOT NULL DEFAULT FALSE,
    position        INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 4. Messages (Partitioned by month to keep indexes RAM-friendly)
CREATE TABLE messages (
    id              BIGINT NOT NULL,
    room_id         BIGINT NOT NULL,
    thread_root_id  BIGINT,             -- NULL = main message; NOT NULL = reply in a Thread
    sender_id       BIGINT,             -- NULL if System/AI Bot
    sender_type     VARCHAR(12) NOT NULL DEFAULT 'user', -- 'user' | 'ai_bot' | 'system'
    content         TEXT NOT NULL,
    attachments     JSONB NOT NULL DEFAULT '[]'::jsonb, -- [{url, name, size, mime}]
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb, -- {ai_model, tokens, dice_roll...}
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    edited_at       TIMESTAMPTZ,
    PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE INDEX idx_messages_room_id_desc ON messages (room_id, id DESC);
CREATE INDEX idx_messages_thread ON messages (thread_root_id, id ASC) WHERE thread_root_id IS NOT NULL;

-- 5. Work module: Mini Kanban Board attached to a Room
CREATE TABLE kanban_tasks (
    id              BIGINT PRIMARY KEY,
    room_id         BIGINT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    source_msg_id   BIGINT,             -- Link to original message if AI extracted it from chat
    title           VARCHAR(200) NOT NULL,
    description     TEXT,
    status          VARCHAR(16) NOT NULL DEFAULT 'todo', -- 'todo' | 'doing' | 'done'
    assignee_id     BIGINT REFERENCES users(id),
    due_at          TIMESTAMPTZ,
    position        INT NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 6. Study module: Micro-lessons & Pomodoro History
CREATE TABLE study_lessons (
    id              BIGINT PRIMARY KEY,
    room_id         BIGINT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    title           VARCHAR(160) NOT NULL,
    content_md      TEXT NOT NULL,
    order_index     INT NOT NULL DEFAULT 0,
    created_by      BIGINT NOT NULL REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 7. Context memory for AI Bot (pgvector ready; MVP uses max 3 segments, advanced RAG deferred)
CREATE TABLE ai_memories (
    id              BIGINT PRIMARY KEY,
    room_id         BIGINT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    summary_text    TEXT NOT NULL,
    embedding       VECTOR(768),        -- Matches Gemini text-embedding-004 (768 dimensions)
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_ai_memories_hnsw ON ai_memories USING hnsw (embedding vector_cosine_ops);
-- MVP note: table/index are prepared, but the embedding/advanced RAG pipeline is not enabled yet (see 05-tech-canonical.md).

-- 8. Dynamic system settings (Redis cache TTL 60s, change from Admin Portal without restarting server)
CREATE TABLE system_settings (
    key             VARCHAR(64) PRIMARY KEY, -- e.g. 'ai.free_daily_limit', 'ai.kill_switch', 'feature.study_mode'
    value           JSONB NOT NULL,
    description     TEXT,
    updated_by      BIGINT REFERENCES users(id),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 9. Admin audit log (must record every change from apps/admin)
CREATE TABLE admin_audit_logs (
    id              BIGINT PRIMARY KEY,
    actor_id        BIGINT NOT NULL REFERENCES users(id),
    action          VARCHAR(64) NOT NULL,    -- 'SETTING_UPDATE' | 'USER_BAN' | 'HUB_SUSPEND' | 'R2_GC_TRIGGER'
    target_type     VARCHAR(32),             -- 'user' | 'hub' | 'system_setting'
    target_id       TEXT,
    diff_json       JSONB NOT NULL DEFAULT '{}'::jsonb, -- { "old": ..., "new": ... }
    ip_address      INET,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_audit_created_at ON admin_audit_logs (created_at DESC);
```

### 2-tier authorization & Admin API security (`/api/admin/v1/*`)
* **Separate 2 permission tiers:** Community permissions (`hub_members.role`: `owner | admin | member`) are completely independent from platform admin permissions (`users.system_role`: `super_admin | moderator | support | user`).
* Every Admin route goes through **`RequireSystemRole(...)`** middleware that checks JWT + compares the latest `system_role` from Redis/DB (do not trust an old JWT if an admin was demoted).
* Every data-changing request (`POST/PUT/PATCH/DELETE`) automatically writes one row to `admin_audit_logs`.
* Network layer: Put `admin.cofun.app` behind **Cloudflare Zero Trust (Free for up to 50 users)** to block external access before it reaches the Go server.

---

## 3. Real-time WebSocket & Redis Architecture

### A. Message lifecycle
1. **Client sends** a JSON frame via WebSocket: `{ "op": "MSG_SEND", "room_id": "...", "client_nonce": "uuid", "content": "..." }`.
2. **Go WS Hub**:
   * Checks room membership permission (cached in Redis `room_members:{room_id}` TTL 5 minutes).
   * Generates a Snowflake ID right on the Go server.
   * **Async/batch or direct insert** into PostgreSQL (latency ~2–4ms on local SSD).
   * Pushes the message into **Redis List** `room_recent:{room_id}` (keep at most 50 latest messages).
   * Publishes the event to **Redis Pub/Sub** `chan:room:{room_id}` (or fan-out directly in RAM if running a single Monolith node).
3. **Client receives** `MSG_CREATE` event with `client_nonce` to switch message state from *Sending (optimistic UI)* → *Sent*.

### B. Pomodoro & Kanban real-time sync (no DB writes)
* **Pomodoro Timer:** Do not tick every second into DB! Server stores only 1 Redis key `pomo:{room_id}` containing `{ status: "focus", started_at: 1734400000, duration_sec: 1500 }`.
* When the room host clicks Start/Pause, the server broadcasts this JSON via WebSocket; **the Client calculates countdown locally** based on the time difference from server (`server_time_offset`). When time is up, a Go background timer automatically triggers the AI Bot to summarize the study session.

### C. Presence (Online / Playing / Studying)
* Client sends `HEARTBEAT` every **25 seconds** via WebSocket.
* Server updates Redis key `presence:{user_id}` with `EX 60` (auto-expires after 60s if disconnected).
* When status changes (e.g. `"Studying Math"` or `"Playing Valorant"`), broadcast lightly only to online users in the same Hub.

---

## 4. Cost Control & AI Bot Protection (Anti-Burn-Money)

1. **Redis Token Bucket Rate Limit:**
   * Free account: Max **15 AI calls / day** and **3 calls / minute** (`INCR ai_quota:{user_id}:{YYYY-MM-DD}`).
   * If the user has entered a **BYOK API Key**: Skip system quota, keep only anti-spam rate limit (10 req/min).
2. **Context Window Capping:**
   * Send at most **20 latest messages** + **3 most relevant `ai_memories` segments** (from `pgvector`) into the prompt. Limit `max_output_tokens = 800` for normal chat.
3. **Streaming Response:**
   * Go calls the LLM with `stream=true`, pushes each text chunk via WebSocket (`AI_CHUNK`) so users see the AI response instantly without HTTP timeout.
4. **Hard Budget Cap:**
   * Set alerts & hard cutoff on Google AI Studio / OpenAI Dashboard at **$10–$20/month** so you never get charged unexpectedly.

---

## 5. Long-Term PostgreSQL Scalability & Cloudflare R2 File Garbage Collection

### A. Can PostgreSQL store a huge number of messages later?
* **Stage 1,000–50,000 MAU (tens of millions → ~300 million messages):** **Completely feasible** thanks to 3 techniques:
  1. **Monthly Partitioning:** Keeps the current month's index comfortably in RAM.
  2. **Cursor Pagination with Snowflake ID:** Avoids `OFFSET`, stable speed regardless of total row count.
  3. **Cold Data Archival:** Periodic job exports partitions older than 1–2 years into **Parquet / Zstd JSON** files pushed to **Cloudflare R2** ($0.015/GB/month), then `DROP PARTITION` from PostgreSQL to free SSD.
* **Very large stage (billions–trillions of messages, > 500k MAU):** When 1 PostgreSQL node hits write IOPS ceiling, you have 2 upgrade paths **without rewriting business logic** (thanks to wrapping behind the `MessageRepository` interface):
  * **SQL Sharding:** Use **Citus (PostgreSQL Sharding)** to shard by `hub_id` / `room_id`.
  * **Split Storage Engine (Discord-style):** Move only the `messages` table to **ScyllaDB**, keep User/Hub/Kanban/Study in PostgreSQL.

### B. File garbage-collection job system on Cloudflare R2 (Media Garbage Collector)
Do not delete R2 files synchronously in HTTP requests (avoid slowness/errors when R2 lags and also handle the case where a user uploads an image but never clicks Send). Use the `media_assets` table + **2 Background Jobs (Asynq / Redis Cron)**:

```sql
-- Media assets: used for R2 attachments; GC job is a background job (Asynq/Redis) per 05-tech-canonical.md.
CREATE TABLE media_assets (
    id          BIGINT PRIMARY KEY,
    owner_id    BIGINT NOT NULL,
    r2_key      TEXT NOT NULL UNIQUE,
    status      VARCHAR(16) NOT NULL DEFAULT 'pending', -- 'pending' | 'active' | 'deleted'
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);
CREATE INDEX idx_media_cleanup ON media_assets (status, created_at, deleted_at);
```

1. **Marking flow (inside DB Transaction):**
   * Request Presigned URL → create `media_assets` with `status = 'pending'`.
   * Message sent / avatar saved successfully → change to `status = 'active'`.
   * Message deleted or old image replaced/deleted → change old image to `status = 'deleted'`, `deleted_at = NOW()`.
2. **Job 1 — `OrphanMediaReaper` (Runs every 1 hour):**
   * Find records with `status = 'pending'` older than **2 hours** (abandoned uploads never sent) → batch `R2.DeleteObjects()` → delete DB records.
3. **Job 2 — `DeletedMediaGC` (Runs daily / by queue):**
   * Find records with `status = 'deleted'` past the **Grace Period** (e.g. 24h or 7 days for recovery window) → batch up to **1,000 keys/call** with `R2.DeleteObjects()` (Delete API is free on R2) → delete DB records.
4. **R2 Bucket Lifecycle Rule (Secondary protection layer):**
   * Enable rule to auto-delete *Incomplete Multipart Uploads* after **1 day** directly in the Cloudflare R2 Dashboard.


