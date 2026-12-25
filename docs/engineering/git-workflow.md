# Git Workflow & Pull Request Guide

- **Status:** Approved
- **Owner:** Engineering
- **Last updated:** 2026-12-25
- **Decision:** Use a two-branch integration model (`develop` for daily integration, `main` for stable releases) with Conventional Commits and mandatory PR checks.

## Branching Model

| Branch | Purpose | Accepts PRs From | Direct Push |
| :--- | :--- | :--- | :--- |
| `main` | Production / stable releases (`v0.x.y`) | `develop`, `hotfix/*` | Forbidden |
| `develop` | Active integration branch (default working base) | `feat/*`, `fix/*`, `refactor/*`, `chore/*`, `docs/*`, `test/*` | Forbidden (use PRs) |
| `feat/<scope>-<topic>` | New feature or MVP vertical slice | — | Feature author |
| `fix/<scope>-<topic>` | Bug fix | — | Author |
| `chore/<scope>-<topic>` | Tooling, CI, dependency, or repo maintenance | — | Author |
| `hotfix/<topic>` | Urgent production fix branched from `main` | — | Author (merge back to `main` and `develop`) |

## Daily Workflow

1. Sync `develop`:
   ```bash
   git checkout develop
   git pull origin develop
   ```
2. Create a scoped working branch from `develop`:
   ```bash
   git checkout -b feat/<scope>-<short-description>
   ```
3. Commit in small, logical units using Conventional Commits:
   - `feat(auth): implement OAuth login and refresh token rotation`
   - `fix(api): prevent oversized JSON payload decoding`
   - `chore(ci): enforce race detector and PR policy checks`
4. Run local verification before pushing:
   ```bash
   pnpm verify
   pnpm report:api
   ```
5. Push your branch and open a Pull Request targeting **`develop`** using the PR template.
6. Merge via **Squash and merge** (for feature branches into `develop`) or **Merge commit** (when promoting `develop` to `main` for a release tag).

## Automated GitHub Checks

- **CI (`.github/workflows/ci.yml`):** runs on `push` and `pull_request` to `develop` and `main` (ESLint, Prettier, Typecheck, workspace tests/build, `gofmt`, `go vet`, `go test -race`, `archtest`, Docker Compose validation, and `pnpm report:api` with Postgres + Redis services).
- **PR Policy (`.github/workflows/pr-check.yml`):** validates Conventional Commit PR titles and blocks direct feature PRs into `main`.

## Recommended GitHub Branch Protection Settings

Apply these rules in **GitHub Repository Settings -> Branches -> Branch protection rules**:

1. **`main`**:
   - Require a pull request before merging (at least 1 approval).
   - Require status checks to pass (`Verify`, `API Integration & Coverage Report`, `Validate PR Title & Branch Policy`).
   - Require branches to be up to date before merging.
   - Disallow force pushes and branch deletions.
2. **`develop`** (set as default branch if you want PRs to target `develop` automatically):
   - Require a pull request before merging.
   - Require status checks to pass (`Verify`, `API Integration & Coverage Report`, `Validate PR Title & Branch Policy`).
   - Disallow force pushes.
