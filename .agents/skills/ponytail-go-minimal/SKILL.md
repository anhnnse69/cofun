---
name: ponytail-go-minimal
description: Enforce minimal, concise, maintainable Go code architecture with strict file consolidation, /** ... */ doc blocks, above-line why-comments, and compact spacing rules.
---

# Ponytail Go Minimalist Rules

## 1. File Consolidation & Anti-Bloat
- Do NOT split a single small feature into dozens of tiny files.
- Keep each module compact and split files only when genuinely needed (> 300-400 lines or clear separation of concerns):
  - `transport/http/handlers.go` (+ `middleware.go` when substantial, + `handlers_test.go`)
  - `service/service.go` (+ `service_test.go`)
  - `repository/repository.go` (+ `repository_test.go`)
  - `domain/domain.go` (pure types, sentinel errors, small consumer interfaces)
- Do NOT create standalone `doc.go`, `contracts.go`, `random.go`, `logout.go`, `refresh.go`, or `oauth_mock.go` files unless a single file exceeds 300-400 lines.
- Remove `.gitkeep` files inside non-empty directories.
- Merge one-liner wrappers and redundant helper functions directly into their callers.
- Follow idiomatic Go simplicity: use interfaces only when >= 2 implementations exist or to cut layer dependencies.

## 2. Layer Boundaries & Error Discipline
- `domain/` must not import infrastructure (`net/http`, `pgx`, `redis`, `chi`, `jwt`).
- No cross-module internal imports (`internal/modules/<A>` must not import `internal/modules/<B>`).
- Wrap errors with context using `%w` at DB, Redis, I/O, and external boundaries (never return bare errors from multi-step functions).
- Add a short `// ...` "why" comment above rollback defers, default fallbacks, or data bounds.

## 3. Commenting Rules (Single Standard)
- Write ALL comments in English only. No emojis.
- Use standard Javadoc-style `/**\n * ...\n */` doc blocks directly above every exported and unexported `type`, `interface`, `func`, and `method` (including `*_test.go`): `/**` on the opening line, ` * ` on every body line, and ` */` on the closing line (never Markdown bullets like `/**\n- ...` and never single-line `/** ... */`).
- Use `// ...` ONLY for non-obvious "why / invariant" explanations placed on the **line directly above** the target statement.
- NEVER place trailing inline comments at the end of a code line (except compiler/tooling directives such as `//go:`).
- Keep exactly 1 blank line between top-level declarations.
- Order top-level declarations in every `.go` file as `(const / var) -> (type: interface then struct) -> (func / method)`, placing **shorter functions at the top and longer functions toward the bottom**.

Correct:
```go
/**
 * Greet prints a greeting to stdout for the given name.
 */
func Greet(name string) {
	// Guard against empty input so logs never record blank subjects.
	if name == "" {
		name = "world"
	}
	fmt.Println("Hello", name)
}
```
