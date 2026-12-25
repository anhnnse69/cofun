---
Status: Approved
Owner: Nguyễn Nhật Anh
Last updated: 2026-12-23
Decision: Mandatory Go backend clean-code, layer-boundary, and /** ... */ doc-block standard for `apps/api/`, enforced by `internal/archtest` and `pnpm verify`.
---

# Go Backend Principles (CoFun)

This document is the single enforceable backend standard for `apps/api/`. It complements `source-base-rules.md`; when backend-specific guidance is needed, follow this file.

## 1. Architecture paradigm (single choice)

- Use **Practical Clean Architecture + SOLID**.
- Prioritize **SRP** (one reason to change) and **DIP** (depend on small interfaces owned by the consumer).
- Do **not** add patterns without a real need. No Adapter/Decorator/Facade chains for single implementations.
- Use an interface only when there are **>= 2 implementations** (for example, real + mock external provider, or Redis + in-memory test store) or when it is required to cut a dependency across layers.
- If an interface exists, state why it exists in its `/** ... */` doc block.

## 2. Strict layer responsibilities and import boundaries

Flow: `transport -> service -> repository -> domain` (`cmd/server` / `internal/app` is the composition root).

| Layer | Owns | Must not do |
|---|---|---|
| `domain/` | Pure types, constants, sentinel errors, small consumer interfaces, context helpers | No `net/http`, `chi`, `pgx`, `redis`, `jwt`, SQL, or transport framework logic |
| `repository/` | SQL/Redis queries, row mapping, wrapped persistence errors | No business rules, no HTTP/status mapping |
| `service/` | Business rules and orchestration (use-case workflows, RBAC decisions, invariants) | No `http.Request`/`ResponseWriter`, no raw SQL, no framework routing |
| `transport/http/` | Parse/validate input, call service, map domain errors to HTTP + standard error envelope | No business rules, no direct DB/Redis access |
| `cmd/server/main.go` | Minimal entrypoint (< 60-80 lines): load config, bootstrap, run/shutdown | No route wiring, no business logic |
| `internal/app/` | Composition/wiring (router, dependencies) | No business rules |

Enforced import rules (checked automatically by `internal/archtest`):
- `internal/modules/*/domain/` must not import `net/http`, `github.com/jackc/pgx`, `github.com/redis`, `github.com/go-chi`, or `github.com/golang-jwt`.
- `internal/modules/<A>` must not import `internal/modules/<B>` directly; cross-module communication goes through `internal/app` wiring, shared platform contracts, or an internal event bus.
- Only composition root (`cmd/server`, `internal/app`) imports concrete module implementations to wire them together.

## 3. File consolidation and anti-bloat

- **"Minimal code" means fewer total lines AND fewer files.** Do not split a 150-line file into ten 20-line files to look "clean". Consolidation wins over fragmentation.
- Keep each module compact; split a file only when genuinely needed (`> 300-400` lines or a clear separation of concerns):
  - `service/`: **maximum 1 file** (`service.go`) + **1 test file** (`service_test.go`) unless exceeding `300-400` lines.
  - `transport/http/`: **maximum 2 files** (`handlers.go`, `middleware.go`) + **1 test file** (`handlers_test.go`). Merge `middleware.go` into `handlers.go` if it is tiny.
  - `repository/`: keep in `repository.go` (+ `repository_test.go`) unless exceeding `300-400` lines.
- **No standalone `doc.go` files anywhere.** Package documentation belongs in a short comment above `package X` in the main file of that package.
- Remove unnecessary abstractions, single-use wrappers, and `.gitkeep` files inside non-empty directories.
- **Functions:** target `< 40-50` lines, early returns, max 2-3 nesting levels, exactly 1 blank line between top-level declarations.

## 4. Single Go commenting standard (English only, no emojis)

- **Mandatory Javadoc-style doc blocks (`/**\n * ...\n */`)**: Every `type`, `interface`, `func`, and `method` across `apps/api/` (both **exported and unexported**, including `*_test.go`) MUST have a standard Javadoc-style doc block placed directly above its declaration (`/**` on the opening line, every body line prefixed with ` * `, and ` */` on the closing line — never Markdown bullets like `/**\n- ...` and never single-line `/** ... */`).
  - State the purpose clearly; document non-obvious parameters, return values, or primary errors.
  - Example:
    ```go
    /**
     * Summary line describing the type, function, or method.
     * Optional extra detail on a new line.
     */
    ```
- **Why / invariant line comments (`// ...`)**: Explain non-obvious logic, security invariants, rollback defers, default fallbacks, or data bounds using `// ...` on the **line directly above** the target statement.
- **No trailing inline comments**: NEVER place comments at the end of a code line (except compiler/tooling directives like `//go:` if ever needed).
- **No WHAT comments**: Do not restate obvious code (`// increment counter`, `// check error`, `// return result`). Keep comments factual and remove stale comments during refactors.

## 5. Error, context, transaction, and safety discipline

- `context.Context` is the first parameter for every I/O or request-scoped function.
- **Wrap errors with context (`%w`)** at DB, Redis, I/O, and external boundaries. Never return bare errors from multi-step functions; preserve sentinel errors for domain mapping.
- **Transaction & resource safety**: Add a short `// ...` "why" comment above `defer tx.Rollback(ctx)`, default fallback assignments, or bounded data/string truncation.
- Keep sentinel errors in `domain/` and map them to standard API error codes in one centralized place inside `transport/http/handlers.go`.
- No global mutable state. Wire dependencies in `cmd/server` + `internal/app` / `internal/platform`.
- Never log secrets, tokens, cookies, BYOK keys/plaintext, DSNs, or sensitive payloads. Log only redacted/safe metadata.

## 6. Automated enforcement & verification

Every change in `apps/api/` must pass:
- `gofmt -l apps/api` (empty output)
- `go vet ./...`
- `go test -v ./...` (including `internal/archtest`, which enforces `/** ... */` doc blocks, no trailing inline comments, domain layer boundaries, and no cross-module imports)
- `pnpm verify`

## 7. Unified Go naming convention & file layout

Follow this exact naming convention table across all `apps/api/` Go code (enforced by `internal/archtest`):

| Item | Convention | Example |
|---|---|---|
| Files | `snake_case` | `user_repository.go` |
| Functions / Variables | `camelCase` (unexported) / `PascalCase` (exported) | `parseData()`, `NewService()` |
| Structs / Interfaces | `PascalCase` (exported) / `camelCase` (unexported) | `AuthService`, `rowScanner` |
| Constants | `UPPER_SNAKE_CASE` | `REQUEST_TIMEOUT`, `ACCESS_TOKEN_TTL` |

Additional naming & layout rules:
- **Verb-first for every function and method**: Functions and methods must start with a clear verb (`buildUsername`, `lookupProvider`, `formatRefreshKey`, `scanUser`, `SetContextUser`, `ReadContextUser`, `SetContextRequestID`, `ReadContextRequestID`, `ResolveRequestID`, `RegisterRoutes`, `HandleMe`, `IsValid`).
- **No `Get` prefix on simple getters**: Prefer `Read*`, `Find*`, `Resolve*` over `Get*` (`ReadContextUser`, `FindByID`, `ResolveRequestID`).
- **Uniform `New<Type>` constructors**: Every constructor across all packages uses `New<Type>` (`NewRepository`, `NewService`, `NewPool`, `NewClient`, `NewServer`, `NewHandlers`, `NewMiddleware`, `NewGenerator`, `NewCipher`).
- **Consistent HTTP handler/factory suffixes**: Name handler factories with `New*Handler` or `*Handler` (`NewHealthHandler`, `openAPISpecHandler`, `swaggerUIHandler`, `adminStubHandler`).
- **Test naming**: Use `Test<Subject>_<Behavior>` (for example `TestAuthService_UseCases`, `TestRepository_IntegrationUpsertAndFindByID`).
- **Declaration order inside every `.go` file** (enforced by `internal/archtest`):
  1. `const` and `var` declarations (grouped at the top, right after `import`)
  2. `type` declarations (`interface` first, then `struct` / scalar types)
  3. `func` and `method` declarations (ordered from **shortest to longest** — shorter functions/constructors at the top, longer functions toward the bottom)
