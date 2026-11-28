---
trigger: model_decision
description: Brand collision analysis (decloak, deveil, unveil, unshroud), GitHub rename/Pages redirect rules, WASM playground UX, and v1.0 empirical benchmark launch playbook. Read when renaming, updating docs/README, building the WASM demo, or preparing launch materials.
---

# Brand & Launch Research

## 1. Why `decloak` Must Be Replaced

`decloak` suffers from a 4-way collision that creates brand confusion, SEO/domain conflicts, and security-space ambiguity:

1. **`decloak.dev`**: Commercial SaaS marketing MCP and agent security scans.
2. **Prismor's `decloak.sh`**: Existing Claude Code hook project using the exact `.sh` domain.
3. **DeCloak Intelligences**: Unrelated commercial entity using the DeCloak brand.
4. **VPN/Tor jargon**: "Decloaking" is widely used to describe de-anonymizing Tor hidden services or VPN users, muddying search intent.

## 2. Candidate Evaluation (`deveil` vs. alternatives)

- **`deveil` (Winner)**:
  - 6 characters, 2 syllables, crisp verb/noun pairing ("de-veil" hidden prompt injections / cloaked instructions).
  - Zero collisions in application security, MCP, AI agent tooling, or the Go ecosystem.
  - Minor, non-competing overlap: `DeVeil` (a YouTube-hiding Chrome extension on `.app`) and computer-vision rain-removal papers.
- **`unshroud` (Runner-up)**: Clear semantics, viable fallback if needed, slightly longer (8 chars).
- **`unveil` (Rejected)**:
  - Collides with `henio828/unveil` on GitHub.
  - Collides with OpenBSD's `unveil(2)` syscall.
  - Collides with the `UNVEIL.AI` trademark.

## 3. Technical Rename & Go Ecosystem Rules

- **Zero Go module lock-in**: `pkg.go.dev` shows 0 external importers at `v0.6.0`, making a pre-`v1.0.0` module path change (`github.com/dorgrn/decloak` -> `github.com/dorgrn/deveil`) clean.
- **Entrypoint before v1.0.0**: Expose `cmd/deveil` before tagging `v1.0.0` so `go install github.com/dorgrn/deveil/cmd/deveil@latest` resolves cleanly at launch.
- **GitHub Pages redirect caveat**: GitHub redirects repository URLs (`github.com/dorgrn/decloak` -> `github.com/dorgrn/deveil`), **but GitHub Pages project URLs (`dorgrn.github.io/decloak/`) do NOT redirect** after a repo rename. Never link to `dorgrn.github.io/decloak/`.
- **Custom domain verification**: Verify the custom `.dev` or `.sh` domain in GitHub Pages / account settings *before* configuring DNS records to prevent subdomain takeover.
- **Repo name retirement**: Never reuse the `decloak` repository name after renaming to `deveil` (creating a new repo under the old name breaks GitHub's automatic repository redirects).
- **Linguist classification**: Mark WASM playground HTML/JS/CSS assets as `linguist-vendored` or `linguist-documentation` in `.gitattributes` so GitHub Linguist classifies the repository as Go rather than HTML/JS.

## 4. Launch & README Conversion Playbook

- **Pair the rename with an empirical benchmark**: Do not launch a bare rename. Anchor `v1.0.0` around a reproducible scanner bake-off:
  - Corpus: 5,000 public `SKILL.md` / `.cursorrules` files.
  - Baselines: Compare `deveil` against Cisco `skill-scanner` and Snyk `agent-scan`, highlighting `deveil`'s zero-dependency `CGO_ENABLED=0` binary and **0 external network calls**.
- **WASM Playground UX**: Ship 4 preloaded 1-click exploit tabs in the WASM playground so visitors can test real cloaked payloads immediately in-browser without installing anything.
- **Demo media**: Embed a tight 15–25 second terminal demo video near the top of `README.md`.
- **Launch timing**: Execute a compressed 48-hour launch window on **Tuesday–Wednesday around 12:30 UTC**.
- **Follow-up wave**: Publish a 14-day `deveil.lock` drift study 2–3 weeks after `v1.0.0` to sustain momentum and showcase lockfile integrity monitoring.
