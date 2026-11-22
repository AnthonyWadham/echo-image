---
paths:
  - "pkg/**"
---

# Packages built to move to world-engine

- **Every package in `pkg/` is built to move to world-engine,** so it follows world-engine's rules, not
  this repo's. None names a game word, and none imports `shards/`. Imports:
  - `level`: `box2d` and the standard library. `level/bake` adds `level`.
  - `levelstate`: `cardinal` and `level`.
  - `queue`: `cardinal`. `queue/queuetest` adds `queue` and OpenTelemetry's test recorder.
  - `interact`: the standard library and go-json, so the predictor builds it for wasm.
  - `mover`: `box2d`. `timestep`: `math`.
  - `ref`: `cardinal`. `team`: `cardinal` and `interact`.
- **A game binds `interact` to its own words.** Echo's `internal/interact` declares `Kind` and `Tags`
  and aliases `interact.Filter[Kind, Tags]`. The plugin never lists a game's kinds or tags.
- JSON is `goccy/go-json`. Tests are external packages (`level_test`). Lint with world-engine's config
  and its pinned linter (v2.15.0, built with this repo's Go): `golangci-lint run --config
  ../world-engine/.golangci.yaml --fix=false ./pkg/...`. `level`, `levelstate` and `queue` still have
  findings from before the 2026-11-21 move.
