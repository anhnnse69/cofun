---
name: cofun-clean-code
description: CoFun clean-code and code-organization rules for FE/BE and shared packages. Use when implementing/refactoring code to keep structure clean, modular, reusable (i18n/utils/shared types), and verifiable step-by-step.
---

# CoFun Clean Code

Follow `AGENTS.md` and `docs/engineering/source-base-rules.md`. Do not invent missing specs.

## Work method (required)
- Build in small steps. One step = one small scope.
- For each step: read spec -> plan -> implement minimal change -> verify -> report.
- Never implement the whole system in one pass.

## Frontend clean code (React + TS)
- English comments only; explain why, not obvious what.
- Feature-slice: `app/`, `features/<name>/`, `components/ui/`, `lib/`.
- Keep components small/single-purpose; move logic to hooks/services when complex.
- No `any` for API/WS contracts; use `packages/shared-types`.
- Handle loading/empty/error/offline/retry states.
- No cross-feature deep imports; reuse via packages/public APIs.
- Validate forms; prevent duplicate submit; keep UI and business logic separated.

## Backend clean code (Go)
- English comments only, no emojis. Follow `docs/engineering/go-backend-principles.md`.
- Minimal code means fewer total lines AND fewer files; split a file only when genuinely needed (> 300-400 lines or clear separation of concerns).
- Hard caps: `service/` max 1 file (`service.go`) + 1 test file (`service_test.go`); `transport/http/` max 2 files (`handlers.go`, `middleware.go`) + 1 test file (`handlers_test.go`); `repository/` max 1 file (`repository.go`) + 1 test file (`repository_test.go`). Do NOT create `doc.go` or fragment small logic into tiny files.
- Practical Clean Architecture + SOLID (SRP, DIP). Use interfaces only when >= 2 implementations or to cut layer dependencies.
- Layering: `transport -> service -> repository -> domain`. `domain/` must not import `net/http`, `pgx`, `redis`, `chi`, or `jwt`. No cross-module internal imports (`internal/modules/<A>` must not import `internal/modules/<B>`).
- `service`: business rules only (no HTTP/raw SQL). `repository`: SQL/Redis mapping only.
- `transport/http`: parse/validate/call service/map errors only; centralized error mapping in `handlers.go`.
- `cmd/server/main.go` stays thin (< 60-80 lines); wiring in `internal/app/`.
- Mandatory Javadoc-style doc blocks (`/**\n * ...\n */`): every exported and unexported `type`, `interface`, `func`, and `method` across `apps/api/` (including `*_test.go`) must have a standard Javadoc doc block directly above it (`/**` on opening line, ` * ` on each body line, ` */` on closing line; no Markdown bullets `/**\n- ...`).
- Naming conventions (enforced by `internal/archtest`): files `snake_case` (`user_repository.go`); constants `UPPER_SNAKE_CASE` (`REQUEST_TIMEOUT`); exported identifiers `PascalCase` (`NewService`, `AuthService`); unexported funcs/vars/types `camelCase` (`parseData`, `rowScanner`). Verb-first for all functions/methods (`buildUsername`, `lookupProvider`, `formatRefreshKey`, `SetContextUser`, `ReadContextUser`, `RegisterRoutes`, `HandleMe`, `IsValid`); avoid `Get` prefix; uniform `New<Type>` constructors; `...Handler` for HTTP handler factories and `Test<Subject>_<Behavior>` for tests.
- Declaration order in `.go` files: `(const / var) -> (type: interface then struct) -> (func / method: ordered shortest-to-longest, shorter functions at the top and longer functions at the bottom)`.
- Line comments (`// ...`) for WHY/invariants, rollback defers, default fallbacks, or data bounds go strictly on the line **above** the statement. NEVER place trailing inline comments at the end of a code line. No WHAT comments.
- `context.Context` first for I/O; wrap errors with `%w` at DB/Redis/IO/external boundaries (no bare error returns in multi-step functions); no global mutable state.
- Never log secrets/tokens/cookies/BYOK/DSN or sensitive payloads.

## Shared packages (reuse, not clutter)
- `packages/shared-types`: contracts/types/enums only.
- `packages/ui-config`: tokens/theme/ui config only.
- `packages/i18n`: typed keys/locales/helpers only.
- `packages/utils`: pure reusable helpers only; add unit tests.
- Create new package only when reused; keep public API small.

## Verify checklist (every step)
- [ ] Scope matches plan (no extra scope)
- [ ] Layer/import boundaries respected; no god file / thin `main.go`
- [ ] Build/compile passes
- [ ] Lint/format passes (`gofmt -l apps/api` clean)
- [ ] Relevant tests pass (`go vet ./...`, `go test -v ./...` including `internal/archtest`, `pnpm verify`)
- [ ] Smoke/manual flow checked
- [ ] All Go types/interfaces/funcs/methods have `/** ... */` doc blocks; no trailing inline comments
- [ ] No secrets logged/exposed
- [ ] Docs/types updated if contract changed
