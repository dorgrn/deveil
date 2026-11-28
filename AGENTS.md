# Agent notes

## Naming & architecture invariants

- **Canonical project name**: `deveil`
  - CLI binary: `deveil`
  - Optional semantic judge binary: `deveil-judge`
  - Entrypoint: `cmd/deveil`
  - Go module: `github.com/dorgrn/deveil`
  - Lockfile: `deveil.lock`
  - Judge disk cache: `~/.cache/deveil/judge`
- **Forbidden names**: Never use `decloak` or `unveil` in new code, docs, or configs.
- **Core binary isolation**: The core static binary must remain zero-dependency (`CGO_ENABLED=0`) with zero external network calls; isolate all LLM calls strictly inside `deveil-judge`.
- **GitHub Linguist classification**: Keep WASM playground HTML/JS/CSS assets marked `linguist-vendored` or `linguist-documentation` in `.gitattributes` so GitHub Linguist classifies the repository as Go.
- **Playground domain**: Do not use `dorgrn.github.io/decloak/` (GitHub Pages project URLs do not redirect after a repo rename); target a custom `.dev` or `.sh` domain for the WASM playground.

## Benchmark discipline

Always validate against MaliciousSkillBench before changing detection behavior.
Record the baseline first, then change, then rerun and compare.

```bash
CGO_ENABLED=0 go build -trimpath -o deveil ./cmd/deveil
uv run scripts/bench_msb.py --bin ./deveil --part validation
uv run scripts/bench_msb.py --bin ./deveil --part validation --policy --breakdown
```

- Report recall and FPR at HIGH+ (LOW+ when relevant). The validation split is
  the tuning surface.
- Never tune on the `test` split. Run it only for final reporting.
- The default split is `source_disjoint`; the pinned dataset is cached under
  `.bench/msb/`.
- The judge (`deveil-judge`) does not change static detection, but rule changes
  still require the baseline above. Measure judge recall on validation with:

  ```bash
  uv run scripts/bench_msb.py --bin ./deveil --part validation --policy \
    --judge-bin ./deveil-judge --judge-only --judge-provider opencode
  ```

- The judge defaults to `--provider opencode` in the benchmark script and uses
  `deepseek-v4.1-flash-free` unless `--judge-model` is given. Set
  `OPENCODE_API_KEY` before running. Verdicts are cached under
  `~/.cache/deveil/judge`; pass `--no-cache` to force fresh calls.


## Baseline (source_disjoint / validation, 2026-11-18)

- default rules: HIGH+ **23.9% recall / 0.0% FPR**; LOW+ 32.0% / 1.8%.
- `--policy`: HIGH+ **36.3% recall / 1.2% FPR**; LOW+ 44.4% / 3.6%.

Re-record this after any detection change, and update the README numbers if they
shift. Test split numbers are reporting-only: default 3.9%/2.6%, `--policy`
36.7%/3.3% (HIGH+).
