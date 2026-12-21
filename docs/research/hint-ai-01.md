---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Original research note; content has been consolidated into docs/architecture and MVP-ready documents (if there is a conflict, prioritize architecture/ADR documents).
---
To build this alone without being crushed by both Discord and API bills, the core principle is: **do not build "Discord plus an AI"**, but build **"a group work/study tool with integrated real-time chat"**.

Below are the 3 most practical niches and a tech stack architecture that helps keep operating costs below the price of one dinner per month.

---

### 1. Choose an AI Bot niche with a "distinctive" feature (hard for Discord to copy)

Discord only treats an AI Bot as a virtual user typing commands (`/ask`) in a fragmented chat channel. You win by turning AI into a **shared-context assistant** tightly attached to the chat room interface:

* **Niche 1: Synchronized Co-working & Group Study Room (Study / Focus Room)**
* **Core features:** Room-based chat + Pomodoro clock synchronized across the room + Lofi/Ambient background music + Shared to-do board.
* **What the AI Bot does:** Automatically breaks down each person's study/work goals when they enter a session; at the end of each Pomodoro session it automatically summarizes the whole group's progress; or acts as a "group tutor" answering knowledge questions right on shared materials.
* **Why it attracts users easily:** Students, exam takers, and freelancers working from home often need the feeling of sitting with others to reduce procrastination (body doubling). Easy to spread on TikTok/Threads/Facebook study groups.


* **Niche 2: Brainstorm & Project Management Space for Indie Hackers / Game Devs**
* **Core features:** Threaded chat + a mini Kanban board right next to the chat box.
* **What the AI Bot does:** Listens in (on command) to team discussion and automatically extracts it into Task cards (what to do, owner, deadline); automatically writes spec documents or generates a code folder structure from the chat snippet.


* **Niche 3: Roleplay / Text-based RPG Room with Friends (AI Dungeon Master)**
* **Core features:** Chat room for 2-6 people with a character stat panel (HP, inventory, mini map) shown on the side.
* **What the AI Bot does:** Acts as the Game Master guiding an interactive storyline based on each person's actions in the room, automatically rolling dice and updating character state. This niche keeps users for a long time and is easy to monetize with story expansion packs.



---

### 2. Cost-optimized Tech Stack architecture for one person

The goal of this architecture is a **Modular Monolith** (one unified block with clear module separation) — easy to code, easy to debug alone, and does not cost money to run many servers like Microservices.

| Component | Recommended technology | Why it is optimized for Solo Dev & cost |
| --- | --- | --- |
| **Frontend** | **React + TypeScript + Vite + Tailwind CSS** | Builds into ultra-light static files, hosted 100% free on **Cloudflare Pages** or **Vercel** with unlimited bandwidth. |
| **Backend & Real-time** | **Go (Fiber/Chi + Gorilla WebSocket)** or **NestJS / .NET 8+ (SignalR)** | Go uses very little RAM (only ~30-50 MB for thousands of WebSocket connections). If you are already familiar with C# (.NET) or TypeScript (NestJS), using SignalR or Socket.IO will help you build the MVP twice as fast. |
| **Primary Database** | **PostgreSQL (running on the same VPS)** | Stores user info, chat rooms, message history, and also uses the **`pgvector`** extension to store long-term memory (RAG) for the AI Bot without renting a separate Vector DB. |
| **Pub/Sub & Rate Limit** | **Redis / Valkey (running on the same VPS)** | Handles online/offline state (Presence), pushes real-time messages if you later scale to multiple instances, and **blocks AI spam per user/second**. |
| **File / Image Storage** | **Cloudflare R2** | Free for the first 10 GB and **completely free egress bandwidth** — avoiding the bill explosion when users send images/files in chat. |
| **AI Model Routing** | **Gemini 2.5 Flash-Lite / GPT-5 nano + BYOK** | Use ultra-cheap model lines for daily chat/summary tasks (~$0.05-$0.10 / 1 million input tokens), combined with allowing users to enter their own API key (BYOK) for unlimited use. |

---

### 3. MVP operating cost estimate (Stage 0 - 2,000 users)

Instead of using services charged per request (easy to burn money when chat volume is high), you only need to rent **a single VPS** with Docker Compose to run the entire Backend + PostgreSQL + Redis:

* **VPS:** Contabo Cloud VPS 4 (4 vCPU, 8 GB RAM, 100 GB SSD) costs about **$5.30 - $6.50/month** (~140,000 - 170,000 VND), or Hetzner CX23 (2 vCPU, 4 GB RAM) costs about **$6 - $7.50/month** (more stable network and faster NVMe SSD). This configuration is more than enough for a few thousand concurrently active users.
* **Domain & CDN/SSL:** `.vn` / `.com` domain (~250,000 - 800,000 VND/year) + **Cloudflare Free** (free SSL, basic DDoS protection, static caching).
* **AI API cost:** Use Google AI Studio free tier (Gemini Flash-Lite allows up to 15 requests/minute and 1 million tokens/day for free) during the early MVP testing stage. When you have real users, set a hard cap API budget at **$10 - $20/month**.

**Total fixed cost:** Only around **$6 - $25/month** (equivalent to **150,000 - 650,000 VND/month**) throughout the first year.

---

### 4. 6-week roadmap to launch an MVP (without getting lost in extra features)

1. **Week 1-2 (Core Chat):** Login (OAuth Google/GitHub), create chat rooms, real-time messaging via WebSocket, store history in PostgreSQL, paginate old messages.
2. **Week 3-4 (Niche feature + AI Bot):** Build the niche-specific interface you chose (for example: Pomodoro timer + Task board next to the chat box) and integrate 1 truly useful AI Bot (support token-by-token streaming like ChatGPT to create an instant response feeling).
3. **Week 5 (Cost-burn prevention & Security):** Set up Rate Limiting with Redis (limit AI calls/day for Free accounts), add a BYOK API Key input for users who want more usage.
4. **Week 6 (Deploy & find the first 20 users):** Package Docker Compose onto a VPS, send the link directly to 20-50 people in the right niche communities, and watch them use it in real life to fix bugs.
