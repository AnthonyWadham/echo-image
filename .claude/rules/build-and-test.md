---
paths:
  - "shards/game/test/**"
  - "scripts/**"
  - "**/*_test.go"
---

# Build and test details

- **Random play:** `TestRandomPlayIsPredicted` plays 2,000 random but honest ticks from a new seed
  each run, and checks prediction every tick. A failure names its seed; `-seed` reruns it.
  `FuzzFlyMeetsAMovingTargetWhenTheyTouch` (`go test -fuzz`) fuzzes when a shot meets a moving target.
- **Tick cost:** `BenchmarkTick` times a 3v3 tick (`go test -run '^$' -bench Tick ./shards/game/test`, with
  `-tags rate60` for 60 Hz). Beside `ns/op` it reports each system's and the commit's µs per tick
  (`µs/<module>.<System>`, `µs/commit`), so a rise points at its system; the rest of `ns/op` is input
  delivery and the harness. Only the benchmark sets that World `Observer`. `TestTickAllocations`
  fails when that tick allocates past its ceiling for the rate. Allocation counts don't depend on the
  machine; raise a ceiling only for a known reason.
- **Replay a playtest:** after `world dev` stops, `go tool world replay` reruns its journal
  (`journal/game`) and checks each tick's state digest against the recorded one. Run it before you
  change code, with the playtest's `GOFLAGS` (`-tags=rate60` at 60 Hz): ticks another build wrote are
  unverified (exit 3). Exit 0 means every tick matched; exit 1 is a determinism bug, and the report
  names the first tick that diverged (`--from`, `--to` and `--digests` narrow it down).
