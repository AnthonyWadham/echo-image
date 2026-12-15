# Moving echo from Cardinal to World

Planned 2026-12-14 on echo_image `040efd1` (with the uncommitted Echo trail work), against World
Engine `83a170c6` on main (2026-12-14). Nothing is migrated yet: this is the plan to approve.

> **These are findings, not the source of truth.** Code and [`CLAUDE.md`](../../CLAUDE.md) win when
> they disagree with this file.

## TL;DR

- **Problem.** World Engine's main replaced Cardinal with a new framework, `world`, in one commit.
  `pkg/cardinal`, the `physics2d` plugin, `world mcp` and Box2D's character mover are gone.
  Echo's 27 systems, 65 source files and 14 test files import Cardinal, and its movement calls the
  deleted mover. No migration guide exists: the `world-migration` skill covers only older Cardinal versions.
- **Plan.** Four phases. Make three risky changes on Cardinal while echo's tests still run there,
  port the server without changing the game, then move the client to World's TypeScript SDK.
  Replicated tables come last, as their own decision.
- **Cost.** Every system and world test is rewritten. Generated code enters the repo (`world.lock`,
  Go codecs, a `.proto`, TypeScript bindings). Echo keeps its own lag compensation, predictor, mover
  and map worlds, because World has none of them.
- **Time.** About a week of calendar time with agents writing the code: 1 day for phase 1, 3 for
  phase 2, 1 for phase 3. Your review of each phase and one playtest comparing feel set the pace.

## What World changes

The new framework keeps the ECS model. It changes how a game declares its parts, how a system
reaches state, and how state reaches clients:

| Echo on Cardinal today | World |
| --- | --- |
| `RegisterSystem` on Init, PreUpdate, Update, PostUpdate | One `world.Module` list; systems run by stage, then list order |
| `w.Contains[Row]()`, `e.Get[T]()` | Handle fields: `world.Read[T]`, `world.Write[T]`, `world.Entities` |
| System events | `world.Signal[T]`, seen by the systems after the sender |
| `pkg/queue` intents | `world.Queue[T]` with `Push` and `Drain`, first in, first out |
| 32-bit IDs plus `pkg/ref` serials | 64-bit generational `world.Entity`: slot index high, generation low |
| `cardinal.Slice` | `world.List`, edited in place |
| `SendTo` events, MessagePack by reflection | `world.Event[T]` with `To` or `About`, protobuf from `world gen` |
| (none) | Replicated tables: `Public`, `Owner`, `Private`, `SyncEvery`, `Interest` |
| `cardinal.NewTestWorld` | `worldtest.New`: two copies of the world, failing on any difference |
| Snapshots | A journal of each tick's inputs, snapshots, and `world replay` |
| `world mcp` | `world inspect`, `world state`, `world send`, `world step` |
| go-ecs SDK fork | `@argus-labs/world` and `@argus-labs/world/three`, session protocol v2 |

Generational IDs reached Cardinal itself in v0.23.0, and v0.24.0 is the last Cardinal release. The
World rewrite has no release tag, and its README says its APIs can still change.

## Decisions

1. **Prepare on Cardinal first.** The Cardinal bump, 64-bit IDs and the mover each change bits the
   tests pin. Making them while 88 world tests and 448 mutants still run proves each one alone,
   instead of inside a rewrite of everything.
2. **Port without changing the game.** Same rules, same tick order, same sync content. The
   prediction recordings and the mutants are the proof, so a playtest difference is a bug.
3. **Take World's building blocks, keep echo's netcode.** Queues, signals, generational IDs,
   stages, derived resources and the twin test harness replace echo's versions. Lag compensation,
   the wasm predictor, the render clock, the mover and the map worlds stay: World has no equivalent.
4. **Sync stays per-player events during the port.** Each sync system emits a `world.Event` sent
   `To` one player, as `SendTo` does today. Replicated tables are a redesign, so they wait for
   phase 4.
5. **The client takes World's SDK from a pinned tarball.** `@argus-labs/world` isn't on npm. A
   tarball packed at the `go.mod` commit and committed under `client/` replaces the `../../go-ecs`
   alias, so CI can run the client half.

## How the tick maps

Each Cardinal hook becomes a World stage, and `shard.go`'s registration order becomes the order of
one module list:

```mermaid
flowchart LR
  subgraph Cardinal
    I[Init: map, physics, dev roster]
    P[PreUpdate: map, input, cast, move, Echo replay, physics step]
    U[Update: Echo spawn, scene, hooks, shots, areas, damage, eliminations, effects]
    Q[PostUpdate: history record, syncs, deaths]
  end
  subgraph World
    WI[Init: dev roster]
    S1[stage move: input, cast, move, Echo replay]
    S2[stage act: same systems as Update]
    S3[stage publish: history record, sync events, deaths]
  end
  I --> WI
  P --> S1
  U --> S2
  Q --> S3
```

The map stops being a system. Its Box2D world becomes a derived resource (`world.Res`), rebuilt
from a map singleton. The physics step goes too: echo's mover moves every Body and Echo, and only
areas query the physics plugin. Areas query the tick's scene instead (`past.Scene`, zero-length
cast). If that can't match today's circle overlap, the fallback is `world/physics` with its AABB
query plus an exact pair test.

## Phases

```mermaid
flowchart LR
  A[1 Prepare on Cardinal] --> B[2 Port the server] --> C[3 Move the client]
  C -.-> D[4 Replicated tables, later]
```

Phases 2 and 3 ship together, because the old client can't talk to a World shard. Each phase
updates the rules files and `AGENTS.md` sections it changes.

### Phase 1: prepare on Cardinal

Each step is one commit that passes `scripts/check.sh` at 20 and 60 Hz and
`go run ./scripts/mutate`:

1. **Bump to v0.24.0** and fix what breaks. It brings generational IDs and a `physics2d` cleanup.
2. **Widen entity IDs to 64 bits end to end and delete `pkg/ref`.** 16 sites cast an ID to
   `uint32`, including `team.SideOf`, `past.Thing`, `interact.Side.Owner` and every sync event.
   Under World that cast keeps the generation and drops the slot. The client keys by the full ID,
   which stays exact in a JavaScript number until phase 3 makes it a `bigint`.
3. **Own the mover.** Upstream deleted `CollideMover`, `CastMover`, `SolvePlanes` and `ClipVector`
   on 2026-12-09 as unused. The plane solver is pure math and copies into `physics/mover`. The two
   world queries read Box2D internals, so echo builds its own tree of the map's shapes, as it does
   for the scene. Replace `SetShapeUserData` and `ShapeAABB` too: the new main removed them. Done
   when `mover_test` and the prediction recordings match the upstream mover bit for bit.

### Phase 2: port the server

1. **Pin `go.mod` to `83a170c6`**, with the World CLI as a tool. A `Modules(cat Catalog)` list
   marked `//world:game` replaces `shard.Register`, and `main.go` calls
   `world.Main(game.Definition(cat))`. Content loads in `main` as today, and each system keeps its
   `Tuning` as a config field.
2. **Port bottom up**: component leaves and `pkg/` first, then each feature in `shard.go` order:
   - **System events** become signals
   - **Intents** use `world.Queue`, and `pkg/queue` goes. Each drainer keeps its compare sort,
     which `LaunchSystem` needs for shot spawn order. No game code uses `SendAt`
   - **Shared pointers** (`*past.Scene`, the map worlds) become `world.Res`, so each twin world
     builds its own
   - **`pkg/history`** rows become a `world.List`, and its `Game` callbacks take handles
   - **Connect and disconnect** come from `session.Module()`. Bodies stay host-owned and claimed,
     because World can't change an entity's owner
   - **Tick rate** keeps the build tag, which the predictor needs at compile time. `world.toml`
     sets `tick_rate`, and the boot fails if `Tick.Duration()` disagrees with `timestep`
3. **Run `world gen`** and commit `world.lock`, `wire.gen.go` and the `.proto`. The "No codegen"
   rule in `AGENTS.md` goes.
4. **Rewrite the world tests on `worldtest.New`** (88 tests, 4,408 lines). Rebuild
   `TestSendersRunBeforeTheirReceivers` over `w.Schedule()`. World checks only that some receiver
   follows each sender, and doesn't check queues. Re-anchor the 132 mutants whose text moves.
5. **Add `world check` and `world vet --enforce`** to `scripts/check.sh`. Keep
   `TestSharedCoreIsDeterministic`: World promises replay only on the recording architecture, and
   the wasm predictor needs equal bits on every machine.
6. **Replace `world mcp`** in `.mcp.json` and `AGENTS.md` with the CLI's `inspect`, `state`, `send`
   and `step`.

Done when every world test passes at both rates, the prediction recordings replay to the same
positions, every mutant is killed, and `world check` is clean.

### Phase 3: move the client

1. **Pack `sdk/typescript` at `83a170c6`**, commit the tarball and install `@argus-labs/world`.
   Remove the go-ecs alias from `vite.config.ts` and `tsconfig.json`.
2. **Generate bindings** with `world gen --typescript`. The generated event types replace the
   hand-written `*_sync_event.ts` mirrors and the wire fixtures, and 64-bit fields become `bigint`.
3. **`connect()` replaces `shard_connection.ts`.** Vite proxies the session service, as
   `examples/tools/proxy.ts` does.
4. **Keep `Timeline`, `InputStream` and the predictor.** The SDK's `Prediction` replays a small
   TypeScript step, not the Go sim, and its tick blend follows frame arrival, not echo's `ViewTick`.
   The predictor's glue reads protobuf objects instead of MessagePack maps.
5. **Keep `InputAck` and your Body's ID in game data.** A command's reply only says its input
   frames were queued, and the SDK doesn't say which entity you play.

Done when the client tests pass at both rates, CI runs the client half, and a playtest at 20 and
60 Hz feels the same as the Cardinal build.

### Phase 4: replicated tables, later

Tables would give deltas, `Interest` for fog of war, and view binding in three.js and Unity. Echo
would first need three things the port doesn't:

- **Team-only state**: World has no team visibility, so it takes a separate root entity per team
  view, or one `To` event per ally
- **A per-tick history on the client** for `Timeline` and `past.Seen`: the mirror keeps two rows,
  and frames can skip ticks
- **A rule for entities that end mid-tick**: a destroyed row leaves in that tick's frame

World's physics tables are Public, so `shard.Interest` shows no session an entity until then
(`docs/backlog.md`).

Decide after phase 3, with numbers from the running game.

## Hazards the compiler won't catch

- **ID casts**: `uint32(e.ID())` compiles and keeps the generation. Phase 1 removes them
- **Rounding**: `Tick.Ticks` rounds up and `timestep.Ticks` rounds to nearest. Keep `timestep`
- **Partial drains**: a `Drain` takes only what its loop yields, so a `break` leaves the rest queued
- **Signal timing**: a signal shows after its sender returns, never to the sender, and Init
  systems can't send one
- **Per-command rollback**: an error from a `Cmds.Each` callback undoes that command's writes,
  signals and pushes. A panic aborts the tick, which reruns without its commands
- **Cascading destroy**: destroying an entity destroys its children, so shots and Echoes stay roots
- **Tick numbering**: Init sees tick 0 and the first tick is 1. Exact-tick tests may shift by one
  (not checked against Cardinal's `TickHeight`)

## Before starting

- **The uncommitted Echo trail work lands first.** It edits 30 files in sync and prediction, which
  the port rewrites.
- **Your `~/world-engine` checkout is on `f7d4a52b`**, 40 commits behind `origin/main`. Phase 3
  packs the SDK from a checkout at `83a170c6`.
- **Two notes for upstream**, neither blocking: echo used the mover they removed as unused, and an
  npm release of `@argus-labs/world` would replace the tarball.
- **Out of scope**: Unity, more shards, and deploys. A World journal starts fresh, and no Cardinal
  snapshot carries over.
