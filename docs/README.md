---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
Decision: Organize docs by purpose; keep original research; MVP-ready docs use templates/outlines and mark TBD when not confirmed.
---

# CoFun Docs

## Structure
- `product/` — PRD, MVP scope, non-goals.
- `architecture/` — existing system design + ADR.
- `api/` — REST/WS/error contracts.
- `security/` — authz, secrets/key management.
- `ops/` — deploy, backup/restore.
- `engineering/` — testing, load test.
- `ai/` — AI spec and cost/safety guardrails.
- `release/` — versioning/release process.
- `research/` — original notes and reference materials (Discord, prompt, hints).

## Starting points
- Architecture overview: [architecture/README.md](./architecture/README.md)
- Confirmed decisions: [architecture/adr/README.md](./architecture/adr/README.md)
- MVP scope: [product/PRD.md](./product/PRD.md)
- Feature inventory: [product/feature-inventory.md](./product/feature-inventory.md)
- Canonical stack: [architecture/05-tech-canonical.md](./architecture/05-tech-canonical.md)
- Design details: [architecture/06-frontend-design.md](./architecture/06-frontend-design.md), [architecture/07-backend-design.md](./architecture/07-backend-design.md)
- Source base rules: [engineering/source-base-rules.md](./engineering/source-base-rules.md)
- Step-by-step plan: [engineering/step-by-step-plan.md](./engineering/step-by-step-plan.md)

## Index by group (avoid orphaned docs)
- **Product:** [PRD](./product/PRD.md), [feature inventory](./product/feature-inventory.md), [non-goals](./product/non-goals.md)
- **Architecture:** [README](./architecture/README.md), [ADR](./architecture/adr/README.md), [01 capacity](./architecture/01-product-and-capacity-math.md), [02 tech stack](./architecture/02-architecture-and-tech-stack.md), [03 database & realtime](./architecture/03-database-and-realtime-design.md), [04 monorepo rules](./architecture/04-monorepo-structure-and-rules.md), [05 canonical](./architecture/05-tech-canonical.md), [06 FE design](./architecture/06-frontend-design.md), [07 BE design](./architecture/07-backend-design.md), [canvas HTML](./architecture/architecture-canvas.html)
- **API:** [REST](./api/rest-api.md), [WebSocket](./api/ws-protocol.md), [error codes](./api/error-codes.md)
- **Security:** [authz matrix](./security/authz-matrix.md), [secrets & keys](./security/secrets-key-management.md)
- **Ops:** [deployment runbook](./ops/deployment-runbook.md), [backup/restore](./ops/backup-restore.md)
- **Engineering:** [source base rules](./engineering/source-base-rules.md), [go backend principles](./engineering/go-backend-principles.md), [step-by-step plan](./engineering/step-by-step-plan.md), [testing strategy](./engineering/testing-strategy.md), [load test plan](./engineering/load-test-plan.md)
- **AI:** [AI product spec](./ai/ai-product-spec.md)
- **Release:** [pipeline GitHub](./release/pipeline-gihub.md)
- **Research:** [hint-ai-01](./research/hint-ai-01.md), [hint-ai-02](./research/hint-ai-02.md), [hint-ai-03](./research/hint-ai-03.md)

## Document conventions
- Each main document has a header: `Status`, `Owner`, `Last updated`, `Decision`.
- Information not yet confirmed must be clearly marked as `TBD (pending confirmation)`; do not invent numbers/policies.

## Local tooling
- Migration tool: `goose` **v3.30.2**, installed on 2026-12-22 with `go install github.com/pressly/goose/v3/cmd/goose@latest`. `goose down` rolls back one step and does not accept `-y` in this version.
- Do not use the `migrate` command found on PATH; on this machine it resolves to Tomcat's `migrate.bat`, not a database migration tool.
- Local Compose uses `bitnamilegacy/minio:latest`: the official `minio/minio` and `quay.io/minio/minio` images could not be retrieved in this environment. It runs as root (`user: "0:0"`) only to write the local named volume; this is a dev-only workaround.
