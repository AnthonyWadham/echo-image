# echo_image — agent guide

An authoritative game backend in Go on Argus **World Engine**'s `world` framework. Game logic lives
in **shards** (each shard = one World process, built from its modules). The gameplay shard is
`shards/game`.

This file is the always-loaded index: build rules, the rules that hold everywhere, and where each
system's decisions live. **Game design** (the *what*) is [`docs/GDD.md`](docs/GDD.md); this is the *how*.
Update the matching file when we make a new decision.

---

## Build & run

> **⛔ Do NOT run the game.** Never run `world dev`, `world start`, `world stop`, `world reload`,
> `world purge` or `world build`. **The user starts, stops, and runs the game manually.** Use the live
> commands (`world inspect`, `state`, `send`, `step`, `pause`, `resume`, `reset`, `status`, `logs`)
> and any game MCP tools only *after* the user explicitly says the game is running. Building,
> vetting and testing locally is fine: `go build`, `go test`, and `go tool world gen`, `check`,
> `vet` and `schedule`.

- **From the repo root, with moon:** `moon run client:dev` (serve the client), `client:test`,
  `client:build`, `client:typecheck`, `client:world-sdk`, `echo:check` (`scripts/check.sh`),
  `echo:check-go`, `echo:mutate -- <ids>`. `moon tasks` lists them.
- **Plain local build/vet/test:** `go build ./...` / `go vet ./shards/... ./pkg/...` / `go test ./...`.
  Run the tests at 60 Hz too: `go test -tags rate60 ./...`, and in `client/`
  `GOFLAGS=-tags=rate60 bun run test` (see tick-rate independence). `scripts/check.sh` runs every
  check at both rates (gofmt, vet, wasm vet, Go and client tests); `git config core.hooksPath
  .githooks` makes each push run it first (on the working tree, not the pushed commits). CI
  (`.github/workflows/check.yml`) runs it on amd64 and arm64 for every push and pull request;
  `scripts/check.sh go` runs only the Go half.
  The world tests in `shards/game/test` run real ticks of `shard.Definition` in `worldtest`, which
  runs every tick on a second world that must agree, so a missing declaration or a nondeterministic
  system fails there; they also pin the client-sync, prediction, ability, shot, Echo, area, damage
  and effect rules in `.claude/rules/`.
- **Mutation checks:** `go run ./scripts/mutate` breaks each rule in `scripts/mutate/mutants.json` once,
  in a temporary copy (never the working tree), and fails if a check fails with no mutant, a test misses
  one, or its old text is gone; `-anchors` checks only the old texts. Add a mutant with each new rule.
  Mutation runs, `-anchors` in `scripts/check.sh` included, are paused until the tool is fast enough
  (`docs/backlog.md`).
- **Test files:** a test file mirrors one source file or one feature package (`player_test.go`,
  `projectile_test.go`, … in `shards/game/test`). One harness: shared helpers live in
  `harness_test.go`. Never a topical one-off file or a second harness. Unit and fuzz tests sit beside the code they test.
- **world-engine is pinned** in `go.mod`: that line is the version, so no doc repeats it. To move it:
  `go get github.com/argus-labs/world-engine@<commit or tag>`, in a commit of its own that says why.
  No `vendor/`: the shard's Docker build downloads modules itself. The client's World SDK is packed
  from the pinned version into `client/sdk/` (`moon run client:world-sdk`, in the same commit);
  `scripts/check.sh` fails while it holds another.
- `world.toml` declares the shards.
- **World's generated code is committed.** `go tool world gen` writes `shards/game/shard/world.lock`
  (the pinned schema), `wire.gen.go` (`Definition` and the protobuf codecs) and `shard.proto` from the
  modules, and the client's `client/src/generated/shard.gen.ts` (`connect` and every wire type). Rerun it after changing a state or message type, and commit the output; pass `--rename` for
  a rename, so the type keeps its wire number. `scripts/check.sh` runs `world gen --check`, and
  `TestShardMatchesItsLock` fails on a stale lock. A module constructor is a package-level function,
  never a method, or `gen` can't find it.
- **`world vet --enforce` checks World's determinism rules** (in `check.sh`). Silence a finding only
  with `//world:allow <rule> <reason>`, where the code runs outside the tick (boot, tools) or its
  order can't change a result.
- More test, client-build and toolchain details: `.claude/rules/build-and-test.md`,
  `client-build.md`, `kit-packages.md`.

---

## Layout in one look

- `shards/game/main.go` runs `world.Main` at the build's tick rate; `shard/shard.go` lists the modules
  in schedule order; `shard/catalog.go` loads content; `world gen` writes the rest of `shard/`.
- `shards/game/internal/<feature>/` = one package per feature (systems, commands, events, `tuning.go`,
  `doc.go`), with its components in a `<feature>/component` leaf. Never a layer bucket (`system/`, …).
- `shards/game/content/<feature>/*.json` = embedded data; `shards/game/test/` = the world tests, one harness.
- `shards/game/predictor/` = the wasm predictor; `client/` = the three.js client, on World's TypeScript
  SDK.
- `pkg/` = plugins: no game words, built to move to world-engine (`history`, `input`, `interact`, `level`,
  `levelstate`, `netsync`, `predict`, `team`, `timestep`).
- Full tree, dependency direction and file-layout rules: `.claude/rules/layout.md`.

## Rules that hold everywhere (detail in the file named)

- **Tick-rate independent.** Rates are per second, scaled by `dt`; durations are seconds, converted by
  `timestep.Ticks`; never hardcode `20`. Tests run at 20 and 60 Hz. → `tick-rate.md`
- **Every collision or overlap check is a Box2D query.** No hand-written distance math, no loop over
  every target. → `collision.md`
- **Shared sim code is deterministic:** no World import, FMA-free, never `math.Hypot`
  (`TestSharedCoreIsDeterministic`). → `movement.md`
- **A change to state another feature owns is an intent to its owner's queue** (`world.Queue`); only
  the owner writes it (`combat.DamageResolveSystem` is the one writer of HP). → `owner-queues.md`,
  `collision.md`
- **Senders come before receivers, pushers before the drainer; `publish` only reads; every receiver
  sorts by a full key** (`TestSendersRunBeforeTheirReceivers`). → `registration-order.md`
- **Content is data:** one loader (`content.Load`), never another JSON loader; a champion, shot type or
  rule is JSON, not code; the GDD's rules are default content. → `content.md`, `interact-rules.md`, `abilities.md`
- **Never `Broadcast` game state;** `netsync` decides who may receive what. → `netsync.md`
- **Abilities never move a Body;** they feed the one mover a forced move, a speed change or a pass.
  → `abilities.md`, `movement.md`

## Index: where each system's decisions live

Files under `.claude/rules/` load by themselves in Claude Code when you touch matching paths. Other
agents: read the file before changing that system.

| System | Read | Also |
|---|---|---|
| Repo layout, conventions, file layout | `.claude/rules/layout.md` | |
| Tick rate | `.claude/rules/tick-rate.md` | `pkg/timestep` |
| X meets Y rules (`interact`) | `.claude/rules/interact-rules.md` | `pkg/interact` |
| Owner queues | `.claude/rules/owner-queues.md` | `docs/research/owner-queues.md` |
| Collision, shots, damage, teams, lag compensation | `.claude/rules/collision.md` | `pkg/history/doc.go`, `docs/research/favor-the-shooter.md` |
| Movement and walls | `.claude/rules/movement.md` | |
| System order, stages | `.claude/rules/registration-order.md` | `shards/game/shard/shard.go`, `go tool world schedule` |
| Content, maps, test content | `.claude/rules/content.md` | `pkg/level/doc.go`, `docs/research/map-loading-strategy.md` |
| Client sync, input, prediction | `.claude/rules/netsync.md` | `pkg/netsync/doc.go`, `pkg/input/doc.go`, `pkg/predict/doc.go`, `docs/research/predictor-on-every-client.md` |
| Abilities and effects | `.claude/rules/abilities.md` | `docs/research/character-foundation.md`, `system-architecture-design.md` |
| Tests, random play, tick cost | `.claude/rules/build-and-test.md` | |
| Client build, toolchain, Unity pairing | `.claude/rules/client-build.md` | |
| `pkg/` packages (world-engine rules) | `.claude/rules/kit-packages.md` | each package's `doc.go` |

---

## Engine cheat-sheet (World)

- **A module** (`world.Module(name, parts...)`) declares types (`world.Component[T]()`, `Singleton`,
  `Command`, `Signal`, `Queue`, `Event` with `world.To`, `Resource`) and systems
  (`world.Stage(stage, world.System(S{...}), world.Init(...))`). `shard/types.go` declares each
  feature's types, so `world gen` writes every codec into `shard`; `shard.Modules` lists the modules.
  Systems run by stage, then module, then list order.
- **Systems** are structs with `Run(t world.Tick)` (`t.Number` is the tick; the first is 1). World
  binds the handle fields when the game starts; any other field is config, set in `shard.go`
  (content `Tuning`, metrics). Log through a `world.Log` field.
- **Tables:** `world.Read[T]` (`Get(e)`, `Has`, `All()`) and `world.Write[T]` (adds `Set(e, v)`,
  `Update(e, f)`, `Mut(e)`, `Delete(e)`). There are no archetypes or row structs: hold a handle per
  component you need. `world.ReadSingleton`/`WriteSingleton` for one value; `world.Res[T]` for a
  derived cache, rebuilt from state, never saved.
- **Entities:** `world.Entity` is 64-bit and generational, so an ended entity's ID never names
  another. `world.Entities` spawns (`Spawn(owner)`; `world.HostIdentity` for the game's own) and
  destroys: `Destroy` hides the entity at once and frees its slot when the tick commits.
- **Commands:** `world.Cmds[T]` with `Each(func(c world.Cmd[T]) error)`: `c.Body`, and `c.Sender`, a
  `world.Identity` (`Player()` is the player, false for the host or a shard). Route by the sender,
  never a client-supplied id. A returned error (`world.Reject`) undoes the command and is its reply.
- **Within a tick:** `world.Send[T]`/`world.Recv[T]` carry a signal to the systems after the sender.
  **Across ticks:** `world.Push[T]`/`world.Drain[T]` (one drainer). **To clients:** `world.Emit[T]`,
  routed by the event's `To` field. All three are protobuf on the wire, from `world gen`'s codecs.
- **State rules:** values only, at any depth: no Go slices, maps, pointers, interfaces or unexported
  fields (World refuses them). A list is `world.List[T]`: edit your copy (`Append`, `Set`, `Delete`),
  then `Set` the row. A lookup table is `world.Map[K, V]`. World names a type `<module>.<Type>` and
  pins it in `world.lock`.
- **Physics body = a trio of components** from `world/physics` (imported as `physics2d`):
  `Transform2D` (pose, authoritative) + `Velocity2D` + `PhysicsBody2D` (Box2D body + collider
  shapes). Use `physics.NewBody2D` for correct Box2D defaults (bare `PhysicsBody2D{}` literals are
  inactive/asleep with zero gravity scale — almost never right).
- **Tests** use `worldtest` (`newWorld` in `harness_test.go`): `w.Tick()`, `w.Send(w.Player(id), cmd)`,
  `worldtest.Get`/`Set`/`Signals`/`Events`/`PushQueue`, and `w.Schedule()` for order checks.

---

## Reference

- `rampage-backend` (`../rampage-backend`) is a mature World Engine game we mine for patterns. It's a
  useful reference but **not a style authority** — we deliberately diverge from it (see the
  package-per-feature vs. its `system/` junk drawer, and deferred intents vs. its typed-event
  fan-out). Compare against general best practice, not just what rampage did.
- **Research findings** (not source of truth; this file and the code win) live in `docs/research/`.
  Map loading: [`docs/research/map-loading-strategy.md`](docs/research/map-loading-strategy.md) (it
  replaces the proposal in [`map-system-findings.md`](docs/research/map-system-findings.md) §6-§7).
  The predictor on Unity, phones and consoles:
  [`docs/research/predictor-on-every-client.md`](docs/research/predictor-on-every-client.md).
  How features affect each other (events and owner queues):
  [`docs/research/event-architecture.md`](docs/research/event-architecture.md), its survey
  [`gameplay-coupling-survey.md`](docs/research/gameplay-coupling-survey.md), the queue API
  [`queue-api.md`](docs/research/queue-api.md), and what echo built:
  [`owner-queues.md`](docs/research/owner-queues.md).
- **Backlog of ideas and decisions for later:** [`docs/backlog.md`](docs/backlog.md). Read it when
  asked what to build next, and add to it when asked to save an idea.
- **World Engine source, at the pinned version:** `go list -m -f '{{.Dir}}'
  github.com/argus-labs/world-engine` (`world`, `world/physics`, `world/worldtest`). The
  `../world-engine` checkout may be on another commit. Never add a local `replace`: it would leave its
  code out of `SimVersion`.
