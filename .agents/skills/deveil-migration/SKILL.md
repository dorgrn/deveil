---
name: deveil-migration
description: Step-by-step migration and pre-launch checklist for renaming github.com/dorgrn/decloak to github.com/dorgrn/deveil before v1.0.0.
---

# `deveil` Migration & Pre-Launch Skill

Follow this checklist in order when executing the `decloak` -> `deveil` migration. Do not skip verification steps.

## Phase 1: Pre-Flight Checks (External Availability)

Before modifying the repository, verify that the `deveil` namespace is clear:

1. **Domain availability**: Check `deveil.dev` and `deveil.sh` availability and register the target custom domain for the WASM playground.
2. **Package registries**: Confirm `deveil` is unclaimed (or owned by you) on:
   - `pkg.go.dev` (`github.com/dorgrn/deveil`)
   - Homebrew (tap / core formula naming)
   - npm
   - PyPI

## Phase 2: Codebase & Config Refactor

1. **Go module & imports**:
   - Update `go.mod` module path from `github.com/dorgrn/decloak` to `github.com/dorgrn/deveil`.
   - Update all `internal/*` and `cmd/*` Go imports referencing `github.com/dorgrn/decloak`.
2. **Entrypoints & binaries**:
   - Rename `cmd/decloak` -> `cmd/deveil`.
   - Rename `cmd/decloak-judge` -> `cmd/deveil-judge`.
   - Rename `cmd/decloak-wasm` -> `cmd/deveil-wasm` (if present).
   - Ensure core static binary remains `CGO_ENABLED=0` with zero external network calls, and all LLM calls remain isolated in `deveil-judge`.
3. **Paths, lockfile & cache**:
   - Update lockfile references to `deveil.lock`.
   - Update judge disk cache path from `~/.cache/decloak/judge` to `~/.cache/deveil/judge`.
4. **Docs, CLI help & build/CI configs**:
   - Update CLI `Use`, `Short`, `Long`, and example strings.
   - Update `README.md`, `SECURITY.md`, `AGENTS.md` (benchmark commands), `Makefile`, `.goreleaser.yaml`, `action.yml`, `.pre-commit-hooks.yaml`, and `.github/workflows/*`.
   - Update Homebrew tap formula (`dorgrn/homebrew-tap`) when ready for release.

## Phase 3: GitHub Linguist Configuration

1. Create or update `.gitattributes` at the repository root.
2. Mark WASM playground HTML/JS/CSS assets (e.g., `site/*.html`, `site/*.js`, `site/*.css`) as `linguist-vendored` or `linguist-documentation` so GitHub Linguist classifies the repository as **Go**.

## Phase 4: Repository-Wide Audit & Verification

1. Search the entire repository (case-insensitive) for any remaining `decloak` or `unveil` references:
   ```bash
   rg -i "decloak|unveil"
   ```
2. Verify build and tests pass:
   ```bash
   CGO_ENABLED=0 go build -trimpath -o deveil ./cmd/deveil
   CGO_ENABLED=0 go build -trimpath -o deveil-judge ./cmd/deveil-judge
   go test ./...
   ```
3. Run the MaliciousSkillBench validation check per `AGENTS.md` to confirm zero regression in detection recall/FPR.

## Phase 5: GitHub Rename, Domain Setup & `v1.0.0` Tag

Guide the user through these manual/remote steps:

1. **Verify custom domain first**: Verify the custom `.dev` or `.sh` domain in GitHub account/Pages settings *before* creating DNS records (prevents subdomain takeover).
2. **Rename GitHub repository**: Rename `dorgrn/decloak` -> `dorgrn/deveil` in GitHub repository settings. **Never** create a new repository named `decloak` afterward (preserves GitHub's automatic repo redirects).
3. **Update local git remote**:
   ```bash
   git remote set-url origin https://github.com/dorgrn/deveil.git
   ```
4. **Deploy WASM playground**: Configure GitHub Pages (or static host) on the verified custom `.dev`/`.sh` domain. Confirm no links point to `dorgrn.github.io/decloak/`.
5. **Tag `v1.0.0`**: Once CI is green and `cmd/deveil` is verified, tag and push `v1.0.0`.
