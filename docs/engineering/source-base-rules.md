---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-22
Decision: Source base rules for CoFun. Build in small steps, each step must have verification. Stack/ADR are the source of truth.
---

# Source Base Rules (CoFun)

## 1. Goal
- Code that is clean, compact, clear, and easy to extend later.
- Build in small steps (vertical slice), do not do everything at once.
- Each step must have a test plan and be confirmed as meeting the bar before moving to the next step.

## 2. Source of truth
- Decisions: `../architecture/adr/README.md`
- Canonical stack: `../architecture/05-tech-canonical.md`
- Architecture/rules: `../architecture/04-monorepo-structure-and-rules.md`, `../architecture/06-frontend-design.md`, `../architecture/07-backend-design.md`
- MVP scope: `../product/PRD.md`, `../product/feature-inventory.md`

## 3. Monorepo structure (standard)

```text
CoFun/
├── apps/
│   ├── web/                  # User app (Study-first MVP)
│   ├── admin/                # Admin app (settings + audit log MVP)
│   └── api/                  # Go modular monolith
├── packages/
│   ├── shared-types/         # DTO, enums, error codes, WS/REST contracts
│   ├── ui-config/            # Tailwind/shadcn tokens, theme, shared UI config
│   ├── i18n/                 # Locale messages, typed keys, translation helpers
│   └── utils/                # Pure TS utilities (format/date/guard/string/id...)
├── deploy/                   # docker-compose.dev.yml + .env.example (placeholders only)
├── docs/                     # Source-of-truth docs
└── .opencode/skills/ + .agents/skills/  # Internal agent skills (synced)
```

### 3.1 `packages/` rules (reuse)
- `shared-types`: types/schemas/contracts only; **no** heavy runtime logic.
- `ui-config`: tokens/theme/config only; no business logic.
- `i18n`: stable keys, locale-based messages, typed helpers; do not hardcode scattered UI strings in features.
- `utils`: pure, small functions, no React/Go runtime dependency; add unit tests when created.
- Do not create a new package when there is no real reuse need; prefer placing it in the right spot first, extract to a package when repeated in >=2 places.
- Export clearly through `index` (small public API); avoid deep imports into internal files.

### 3.2 Go shared code
- Use `apps/api/internal/platform/` for shared infrastructure (db, redis, logger, errors, eventbus).
- Use `apps/api/internal/pkg/` **only when** there is a pure helper reused by multiple modules (TBD when it appears).
- Do not create an unclear "junk drawer" `common/utils`.

## 4. Clean code — Frontend (React + TS)

- **English comments only**. Comments explain "why" briefly; no obvious comments.
- Feature-slice: `app/`, `features/<name>/`, `components/ui/`, `lib/`.
- No deep cross-feature imports; share through `packages/*` or a public module API.
- Small components, single responsibility; extract logic into hooks/services when they grow.
- No `any` for API/WS payloads; use types from `packages/shared-types`.
- Naming: `PascalCase` for components/types, `camelCase` for variables/functions, `UPPER_SNAKE` for constants/events.
- Must handle states: loading / empty / error / offline / retry (when relevant).
- Forms must have validation + clear error messages; avoid duplicate submits.
- No business rules in UI components; no duplicate util/i18n.

## 5. Clean code — Backend (Go)

- **English comments only**; short comments for non-obvious decisions.
- Module boundaries: `transport -> service -> repository`; no importing other modules' internals.
- Thin handlers: bind/validate/map response; business rules in service.
- SQL in `sqlc`/repository; no scattered queries in handlers.
- `context.Context` is the first parameter; propagate timeout/cancel.
- Errors have context (`fmt.Errorf("...: %w", err)`), map to standard error codes; do not leak internal details.
- Interfaces are placed at the boundary where needed; implementations are small and testable.
- No global mutable state; wiring in `cmd/` + `platform/`.
- Do not log secrets/tokens/BYOK/sensitive plaintext.

## 6. Extension rules
- Add new features as a vertical slice: UI + API/WS + DB + test in one small rhythm.
- Extend through interfaces/event bus, do not wire modules cross-wise.
- Later-phase features (Work/Gaming/advanced RAG/self-hosted Voice/K8s) are placeholders only, do not implement early.
- Abstract only when a pattern repeats 2-3 times; avoid over-engineering.

## 7. Step-by-step working process (mandatory)

Each step follows this cycle:

1. **Choose a small scope** (1 item in `feature-inventory` or 1 subtask).
2. **Read related specs** (`docs/product`, `api`, `security`, `architecture`).
3. **Make a plan + done criteria + tests** before coding.
4. **Implement the minimum** for the scope.
5. **Verify**: run appropriate lint/test/build; smoke-test the related flow.
6. **Report**: what was done, what was verified, what remains/TBD/risk.
7. Move to the next step only when the current step meets the bar.

## 8. Test & verify plan (always required)

| When | Required action |
|---|---|
| Pure logic change | Unit test (Go/TS) |
| DB/query change | Integration test + check cursor/index/partition impact |
| REST/WS contract change | Contract test + update `docs/api`/types |
| UI flow change | E2E/smoke by flow (login/chat/pomodoro) |
| Before finishing a task | Run `pnpm verify` (or scope-appropriate verify command); clearly state pass/fail/not run |

**Minimum verify checklist:**
- [ ] Build/compile pass
- [ ] Lint/format pass (when config exists)
- [ ] Related tests pass
- [ ] No leaked secrets/sensitive logs
- [ ] Docs/types updated if contract changed
- [ ] Did not exceed MVP scope / did not add tech outside canonical

## 9. Definition of Done (DoD)
- Matches spec or clearly marked `TBD`.
- Clean code, clear names, no unnecessary duplication.
- Has corresponding test/verify.
- Does not break module boundaries, does not break security rules.
- Has a next-step note (small, specific).

## 10. Confirmed bootstrap (2026-12-21)
- **PM/workspaces:** `pnpm` + `pnpm-workspace.yaml`; Node 22 (`.nvmrc`).
- **Go:** `go 1.24` + `toolchain go1.27.5` in `apps/api/go.mod`.
- **Lint/format/verify:** ESLint + Prettier at root; `apps/api/.golangci.yml`; `pnpm verify` script (`scripts/verify.mjs`). When `golangci-lint` is missing, baseline is `gofmt -l` + `go vet ./...` + `go test ./...`; do not install binaries on your own.
- **Step 1 packages:** `packages/shared-types`, `packages/ui-config`, `packages/i18n`, `packages/utils`. `packages/api-client` not created yet.
- **Env contract:** `deploy/.env.example` includes `PORT`, `DATABASE_URL`, `REDIS_URL`, `JWT_SIGNING_KEY`, `MINIO_*`, `R2_*`, `CADDY_DOMAIN`; placeholders only, no real values.
- **Migration tool:** `goose` (chosen to avoid Tomcat's `migrate.bat` on PATH). Migrations/seed belong to Step 3.
- Progress: Step 1 `done` (2026-12-21); `pnpm verify` PASS, details in `step-by-step-plan.md`.

## 11. i18n conventions (confirmed 2026-12-22)
- Locales: `en` (default), `vi` (skeleton). Unknown locale input resolves to `en`.
- Keys are typed and namespace-based: `namespace.section.item` (for example `room.empty`, `settings.title`). The key union is derived from the English catalog.
- `t(locale, key, params?)` uses `{{name}}` interpolation and falls back to `en` when the active locale misses a key.
- Vietnamese product strings are allowed only inside the `vi` catalog as locale examples; never hardcode display text in features.
- No external i18n library in MVP. Unit tests live beside the package in `src/index.test.ts`.
