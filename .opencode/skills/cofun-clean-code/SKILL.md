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
- English comments only.
- Layering: `transport -> service -> repository`; no cross-module internal imports.
- Handlers thin; business rules in services; SQL in `sqlc` repos.
- `context.Context` first; wrap errors with `%w`; map to standard error codes.
- No global mutable state; wire in `cmd/` + `platform/`.
- Never log secrets/tokens/BYOK or sensitive payloads.

## Shared packages (reuse, not clutter)
- `packages/shared-types`: contracts/types/enums only.
- `packages/ui-config`: tokens/theme/ui config only.
- `packages/i18n`: typed keys/locales/helpers only.
- `packages/utils`: pure reusable helpers only; add unit tests.
- Create new package only when reused; keep public API small.

## Verify checklist (every step)
- [ ] Scope matches plan (no extra scope)
- [ ] Build/compile passes
- [ ] Lint/format passes (when configured)
- [ ] Relevant tests pass
- [ ] Smoke/manual flow checked
- [ ] No secrets logged/exposed
- [ ] Docs/types updated if contract changed