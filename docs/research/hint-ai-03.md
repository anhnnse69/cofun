---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-21
Decision: Voice/Video is not self-built in MVP; if needed, only POC/embed (Jitsi/LiveKit Cloud) in a later phase.
---

### 1. Should Call (Voice/Video) be included in the first Phase?

**Recommendation: Do not self-build a Call system (WebRTC/SFU) in Phase 1.**
* **Practical reason:** Building your own Media Server (LiveKit/Mediasoup) + TURN/STUN server to traverse NAT/Firewall takes a lot of debugging effort for one person and burns VPS bandwidth very quickly (cost can easily jump from $10 to hundreds of USD). Also, as analyzed in [hint-ai-02.md](./hint-ai-02.md), skipping Voice/Video in the early stage helps you **reduce ~80% of technical complexity** so you can launch the product sooner.
* **A smart workaround if users still need group calls right away:**
  * **Phase 1-2:** Focus 100% on **Text Chat + Pomodoro/Kanban + AI Bot** (in reality many study/co-working rooms prefer quiet typing + Lofi listening over turning on the mic). If people need to talk, allow quickly attaching an external meeting room link (Google Meet / Discord) in the room corner.
  * **Phase 3-4 (when real Call is needed but still cost-efficient):** Instead of self-hosting from the start, embed **Jitsi Meet** or use **LiveKit Cloud (Free tier)** via SDK so they carry the media infrastructure. When the system has stable revenue, self-host **LiveKit** (also written in Go) on a separate VPS.
