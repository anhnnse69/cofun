## Summary

<!-- Briefly describe what this PR changes and why. -->

-

## Scope / Related Step

- Step / Issue:
- Base branch: `develop` (use `main` only for `develop` release merges or `hotfix/*`)

## Type of Change

- [ ] `feat` — New feature or vertical slice
- [ ] `fix` — Bug fix
- [ ] `refactor` — Code restructure without behavior change
- [ ] `docs` — Documentation or ADR update
- [ ] `chore` / `ci` — Tooling, DX, CI/CD, or repo maintenance
- [ ] `test` — Test or coverage improvements

## Key Changes

-

## Verification

- [ ] `pnpm verify` passed (ESLint, Prettier, Typecheck, Build, Go checks)
- [ ] `go test -count=1 -v ./internal/archtest` passed (7/7 rules)
- [ ] `go test -race -count=1 ./...` passed (0 data races)
- [ ] `pnpm report:api` passed with expected coverage on `./internal/...`
- [ ] `docker compose -f deploy/docker-compose.dev.yml config` validated

## Security & Hygiene Checklist

- [ ] No secrets, `.env`, tokens, API keys, or BYOK keys committed or logged
- [ ] Changes stay within confirmed MVP/ADR guardrails
- [ ] Comments and docs are in English with no emojis

## Reviewer Notes

<!-- Highlight tricky logic, migration steps, or areas needing closer review. -->
