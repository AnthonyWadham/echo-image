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
  - `timestep`: `math`.
  - `ref`: `cardinal`. `team`: `cardinal` and `interact`. `netsync`: `cardinal` and `team`.
  - `history/past`: `box2d`, `interact` and `timestep`, so the predictor builds it for wasm.
  - `history`: `cardinal`, physics2d, `history/past`, `netsync`, `ref` and `team`.
  - `input`: `cardinal`.
  - `predict`: the standard library only, so the predictor builds it for wasm.
- **History carries a game's bits, never reads them.** `past.Row.Kind` and `Tags` are plain `uint64`;
  the game converts them in its `Meet` rule. A game answers `history.Game` (tags, client views, viewers) and,
  if things end partway through a tick, runs `RecordSystem.Record` from its own system.
- **A game finds its own viewers.** `netsync.Viewer` is a player, a team and the entity they control;
  the game builds them (Echo's `internal/viewer.All`). The plugin only filters.
- **A game binds `input` to its own frames.** Its frame type has `Name()`, `Sequence()` and
  `RenderTick()`, and `input.Queue[F]` is its component, `<name>_queue` (Echo's `InputQueue`,
  `input_queue`). The game keeps its command, which entity a client plays, its metrics (from `Advance`'s
  `Advanced` and from `Health`) and the timeout. It drops an input of more than `Pacing.Limit` frames
  whole, counted in `Health.OversizedInputs`, before `Enqueue`. `Pacing` comes from its content; it calls
  `Validate` at load.
- **A game's predictor keeps its own state.** `predict.Steps[S]` records each step's state for
  `Stepped`; the game says what "the same" is. `past.Seen` keeps the target syncs and builds the scene its
  actions meet; the game names what it predicts.
- **A game binds `interact` to its own words.** Echo's `internal/interact` declares `Kind` and `Tags`
  and binds `Filter = interactplugin.Filter[Kind, Tags]`. The plugin never lists a game's kinds or tags.
- JSON is `goccy/go-json`. Tests are external packages (`level_test`). Lint with world-engine's config
  and its pinned linter (v2.15.0, built with this repo's Go): `golangci-lint run --config
  ../world-engine/.golangci.yaml --fix=false ./pkg/...`. `level`, `levelstate` and `queue` still have
  findings from before the 2026-11-21 move.
