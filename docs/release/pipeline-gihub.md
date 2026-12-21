---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Use SemVer `v0.x.y` for the MVP/Beta stage; `v0.4.0` is voice POC/embed only (Jitsi/LiveKit Cloud) if demand is validated, no self-hosted SFU.
---

### Phase Split & Versioning (SemVer) for GitHub

You should use the **Semantic Versioning (`vMAJOR.MINOR.PATCH`)** standard on GitHub Tags/Releases, but start from **`v0.x.y`** during the build & testing stage (do not use `v1.0.1` from the beginning):

#### MVP & Beta stage (`v0.x.y` — before opening to the general public)
Each **major Phase** increments **MINOR** (`0.1.0`, `0.2.0`...), each **bug fix / small patch** in that phase increments **PATCH** (`0.1.1`, `0.1.2`...):

* **`v0.1.0` — Phase 1 (Core Chat & Auth):**
  * Monorepo, Docker Compose local, Auth (Google/GitHub), create Hub/Room, WebSocket Chat + Cursor Pagination, image upload (MinIO/R2).
  * *Bug fixes during internal testing:* `v0.1.1`, `v0.1.2`...
* **`v0.2.0` — Phase 2 (Mode Study + AI MVP):**
  * **Study** (synchronized Pomodoro) as the first mode (confirmed) + AI Bot streaming + Redis Rate Limit; BYOK: TBD whether enabled in MVP.
* **`v0.3.0` — Phase 3 (Production Hardening & Closed Beta):**
  * `messages` table partitioning, automatic backup to R2, deploy to VPS + real domain for the first 20–100 users.
* **`v0.4.0` — Phase 4 (Expand remaining Modes & optional Voice POC):**
  * Add Micro-lessons (advanced Study), expand Work/Gaming based on real feedback.
  * **Voice/Video (only when demand is validated):** POC/embed (Jitsi/LiveKit Cloud), **no self-hosted SFU** in this phase.

#### Official stage (`v1.0.0+` — Public Launch)
* **`v1.0.0`:** Only tag this when the entire core flow (Auth, Chat, at least 1–2 Modes, AI Guardrail) has run stably 24/7, DB structure no longer has breaking changes, and you are ready to open to thousands of users.
* **After `v1.0.0`:**
  * Bug fix / performance optimization → **`v1.0.1`**, **`v1.0.2`** (increment `PATCH`).
  * Add new feature (e.g. add Call, add a new mode) → **`v1.1.0`**, **`v1.2.0`** (increment `MINOR`).
  * Tear down and rebuild major architecture / incompatible API change → **`v2.0.0`** (increment `MAJOR`).

> **GitHub tip:** Use the **Conventional Commits** convention (`feat:`, `fix:`, `docs:`, `chore:`) so each time you create a Tag & GitHub Release, GitHub can automatically generate a professional change list via the **"Generate release notes"** button.
