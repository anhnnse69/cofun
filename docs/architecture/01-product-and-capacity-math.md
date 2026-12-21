---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Use PostgreSQL + partitioning for Phase 1 (no Cassandra/Scylla); load assumptions are based on 1k-5k MAU.
---

# 01. Product Direction & System Capacity Math

> **Document goal:** Turn the multi-mode idea (Gaming + Work + Study) into a unified data model and **accurately calculate Read/Write traffic, storage, RAM, and bandwidth** for a scale of **1,000–5,000 users** based on real numbers published by Discord.

---

## 1. Unify 3 development directions (Gaming – Work – Study) into 1 Core

Instead of building 3 separate systems (which would exhaust a solo dev), CoFun uses a **"1 Core Engine + 3 Mode Skins (Modules)"** model:

| Mode | Inspiration & experience | Distinctive features (attached module) | Shared-context AI Bot |
| :--- | :--- | :--- | :--- |
| **Gaming / Chill** | Like **Discord** / Steam | Topic-based chat channels, currently-playing status (Rich Presence), lineup / Roleplay RPG table | Game master (Dungeon Master), find teammates, summarize matches/tactics |
| **Work / Indie** | Fast like **Zalo**, compact like **Slack** | Chat by **Thread**, **Mini Kanban** right next to the chat box, pin decisions | Listens to discussion (on command) → automatically extracts into Tasks (owner, deadline), writes Specs |
| **Study / Co-working** | Synchronized group study room | **Pomodoro Timer** synchronized across the room, Ambient background music, **Micro-lessons** (small lessons per session) | Break goals down at session start, summarize progress at session end, act as a tutor answering questions on shared materials |

### Common core (Unified Domain Model)
All 3 modes run on the same 4 root entities:
1. **Hub (Workspace / Server):** Shared space for a group/class/team.
2. **Room (Channel):** A specific chat room (tagged with `mode_type`: `general | gaming | work | study`).
3. **Thread & Message:** Real-time messages, supporting thread replies and file/image attachments.
4. **Room Widget State:** Synchronized state next to the chat box (Pomodoro timer, Mini Kanban board, or Game/RPG state) stored as lightweight structures via Redis + PostgreSQL.

> [!IMPORTANT]
> **Survival rule for a Solo Dev:** **Do not build Voice/Video/Screen Share in Phase 1.** Only do Text Chat + Real-time State + AI Bot to reduce **80% of technical complexity** and avoid massive WebRTC/SFU server and bandwidth costs.

---

## 2. Deriving the system problem from numbers published by Discord

From architecture materials published by Discord (see [sample-discord.txt](../research/discord/sample-discord.txt) and the diagram [0174-discord-store-messages.png](../research/discord/0174-discord-store-messages.png)):

| Discord milestone | Database | Message scale | Problems encountered & lessons for CoFun |
| :--- | :--- | :--- | :--- |
| **11/2015** | 1 Replica **MongoDB** | **100 million** messages | Data & index exceeded RAM capacity → latency spiked unpredictably. **Lesson:** Do not let DB indexes bloat out of control; use monthly Partitioning & Cursor Pagination. |
| **2017** | 12 nodes **Cassandra** | **Billions** of messages | Switched to LSM-Tree to handle large write load. |
| **Early 2022** | 177 nodes **Cassandra** | **Trillions** of messages | Reads on LSM-Tree are more expensive than Writes; crowded rooms cause **Read Hotspot**; Java Garbage Collection (GC) caused 10s pauses ("stop-the-world"); p99 read 40–125ms. |
| **2023+** | **Rust Data Service + ScyllaDB** | **Trillions** of messages | Rewritten in C++/Rust (no GC), shard-per-core → **p99 Read = 15ms, p99 Write = 5ms**. |

### Practical conclusion for CoFun (scale 1,000–5,000 users)
Discord only hit single-node DB limits around the **100 million messages** mark. With CoFun in the early stage (thousands of users), using Cassandra or ScyllaDB is **over-engineering** (RAM cost, operational effort, no JOIN/Transaction support for Work/Study). **PostgreSQL with time-based Partitioning** is sufficient for **10 million to over 100 million messages** on a single VPS at a cost of only a few USD/month.

---

## 3. Read / Write capacity calculation for CoFun

Below is the standard scale calculation for **Phase 1 (target 1,000–5,000 MAU)**, used as the basis for infrastructure design:

### A. Traffic assumptions
* **MAU (Monthly Active Users):** 5,000 users.
* **DAU (Daily Active Users):** ~35% MAU = **1,750–2,000 people/day**.
* **CCU (Concurrent Users - Online at the same time):**
  * Average: ~10–15% DAU = **200–300 WebSocket connections**.
  * Peak hours (e.g. 20:00–23:00 evening study/group gaming): **800–1,500 CCU** (Target design load: **2,000 CCU**).
* **Number of active rooms:** ~100–200 rooms/day, average **15–25 people/room** viewing at the same time.

### B. Write workload
* **Chat messages:** Average 1 DAU sends **40 messages/day** (mix of short chat and discussion).
  * Total writes/day: $2.000 \times 40 = \mathbf{80.000\text{ messages/day}}$.
  * Average (Avg Write QPS): $80.000 / 86.400 \approx \mathbf{0.93\text{ msg/s}}$.
  * Peak hours (Peak Factor 10x): **~10 msg/s**.
  * Burst (when many rooms end Pomodoro at the same time or discussions heat up): **30–50 msg/s**.
* **State & Widget (Kanban/Pomodoro/Presence):** ~5–10 writes/s to Redis (only periodic sync or on state changes down to PostgreSQL).
* **Write-load conclusion:** Extremely light for PostgreSQL (1 PostgreSQL node on NVMe SSD can handle 2,000–5,000+ inserts/s).

### C. Read & fan-out workload (the real bottleneck)
As in Discord's lesson, in group chat applications, **Read load is always 15–50x Write load**:
1. **Real-time Fan-out (Push via WebSocket):**
   * 1 message written to a room with $N = 20$ people online → The system must broadcast to **20 WebSocket connections**.
   * At peak (10 msg/s × 20 people) = **200 WebSocket frames/s** (Burst ~1,000 frames/s).
   * *Solution:* Push entirely through **RAM (Go Goroutines + Redis Pub/Sub)**, **do not touch the Database** when fan-outing new messages.
2. **DB History Reads (Load history when opening a room / scrolling up):**
   * Each time a user opens the app or switches rooms: load the 50 most recent messages.
   * Peak hours: ~30–80 queries/s.
   * *Solution:* **Cache the 50–100 most recent messages of each room in Redis** (Read-through cache) → Reduce **80–90% of reads to PostgreSQL**.

### D. AI Bot & file attachment traffic
* **AI Bot:**
  * Free plan limit: **15 calls/person/day** (+ unlimited if using BYOK).
  * Practical estimate: ~5 calls/DAU/day = **10,000 requests/day** (~0.12 req/s average, ~2–5 req/s peak).
  * **Cost control:** Use a cheap model (`Gemini 2.5 Flash-Lite` / `GPT-5 nano`) for summaries & normal chat; enforce Rate Limit with Redis Token Bucket.
* **File / image upload:**
  * ~5% of messages have images/files = **4,000 files/day**.
  * Compress images on the client (WebP/JPEG max 1MB) before upload → ~200 KB/image average = **~800 MB/day (~24 GB/month)**.
  * *Cost note:* If stored on AWS S3, Egress fees (download for 20 people viewing in the room) are very expensive. Use **Cloudflare R2** (first 10GB free, **$0 Egress**, $0.015/GB/month after) or **Cloudinary** (Free tier 25 credits/month for optimized images).

### E. Database storage projection
* 1 message (content + metadata + small JSONB) ≈ **300–500 bytes** (plus ~300 bytes index) ≈ **~800 bytes/row**.
* **1 year** (80,000 msg/day × 365 days ≈ **29.2 million messages**):
  * `messages` table + index size ≈ **23–25 GB/year**.
  * Only **1 100 GB SSD** on a VPS is enough to run **3–4 years** continuously if partitioned well and messages older than 2 years are archived to R2 (Parquet/JSON) when needed.
