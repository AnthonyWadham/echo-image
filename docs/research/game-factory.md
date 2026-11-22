# Import the systems, copy only the glue

Game factory research, 2026-11-21. Built from the five notes in `game-factory-notes/`, plus a read-only look at echo_image and world-engine.
Key: [n] = a source in Appendix B. "(reported)" = only second-hand support. "Inference" = my reasoning, not a source.

## 1. Verdict

- **Pick none of A, B or C as written.** Each one mixes three choices: how code ships, how the agent learns it, and how rules are enforced.
- **Ship two units, as mature engines do:** a starter the game copies and owns, plus versioned systems the vendor owns [2][4][5][11][38]. In Go, that means imported packages, not copies (inference).
- **Teach with a short always-loaded index plus each package's own doc.** Add two workflow skills. No router skill, and no skill per system by default [1][36][37].
- **Enforce with code that ships with each system:** a conformance test, its mutants, analyzers, and CI [85][87][88].
- **"Solid examples ≈ plugins" is untested.** The evidence suggests it holds for a first build and for glue only. Copies lose fixes and make the tests editable [10][24][85].

## 2. Options against five criteria

New option **D. Starter + kit**: a thin starter, copied once. Systems are imported Go packages, each with its doc, a conformance test and its mutants. AGENTS.md holds an always-loaded index. Two workflow skills join the existing `world-local-dev`.

| Criterion | A. Full template + skill | B. Catalog + pointer skill | C. Skill per system + router | D. Starter + kit |
|---|---|---|---|---|
| Agent success | Easy start: Chef starts every project from one template [45]. On hard games, "usable" falls 73.7%→12.6% [32] | A lone pointer skill scored the same as no docs: 53% [36] | Curated skills +16.6 pp; small ones do best [79]. But two skills must fire, and each fires about half the time [36][83] | Uses the setup that scored 100% vs 79% for a prompted skill, in a vendor eval [36]. Unmeasured on games |
| Context cost | Every rule, every session. Today about 20K tokens (est.) [94] | Low while the index stays ≤8 KB [36] | About 100 tokens per skill, every turn [54][55]. The listing is capped [55] | Index ≤8 KB, plus one package doc when used |
| Updates | None. Copies fork [10][38] | Copy-in: diff and merge by hand [41]. Import: `go get` | Per-system versions need release tooling [53] | `go get`, `retract` and `//go:fix inline` reach every game that updates [50][51] |
| Scaling | Strains by 50, fails by 200 (Q7) | A flat list degrades past about 30 [80] | Descriptions get cut at about 30–60 skills (inference) [55][62] | Same as B: a flat list degrades past about 30 [80]. Group by family, then search |
| Effort to build (est.) | Low now, high later | Medium | High: N docs, N skills, N versions, a router | Medium: a test and a doc per system, one index |

What each option gets right, and its weak part:
- **A** gives a working start. But the research found no engine that ships one template with every system. Unreal splits templates by genre (reported) [3]. Unity installs only what a game type needs [4]. Big samples go stale (reported) [19]. Chef credits Convex's APIs, not its template [45].
- **B** gives one catalog. Phaser AE ships this: 358 packs, one skill, search by capability [21][22][23]. Its weak part is the pointer *skill* [36]. Also, Phaser has no networking packs [22].
- **C** gives one package per system. Laravel and Unreal ship agent files per package [1][37]. Its weak parts are a skill per system and a hand-written router. In shipped tools, the host or the package manager picks the files [1][37].
- **D** has weak parts too:
  - Phaser AE, the one shipped agent catalog for games, copies parts in as files [21][22].
  - Its index evidence is one vendor eval. Frontier models hit 100% without the pointer [35][36].
  - Human-written context files gave +2.4 pp (not significant) for up to +19% cost [75].
  - Read-only tests stop test edits, not special-casing [85].
  - Imports bring version skew and breaking changes (inference). No study compares copy and import (Q4).

## 3. Recommended layout: a thin starter on an imported kit

### Folder tree (new paths are marked proposed)

```text
world-engine/
├── pkg/plugin/
│   ├── physics2d/                      existing: a plugin inside the engine module
│   ├── queue/                          proposed: from echo_image/pkg/queue
│   ├── level/  levelstate/             proposed: from echo_image/pkg/level, pkg/levelstate
│   └── index.md                        proposed: need → system → doc → check, by family
├── pkg/analysis/ownercheck/            proposed: golangci-lint module plugin, from echo's prototype
├── pkg/template/
│   ├── basic/  bare-bone/  multi-shard/   existing: copied by `world setup -t`
│   └── starter/                        proposed: glue, plus one copied example per system
└── cli/pkg/worldscaffold/templates/skills/
    ├── world-local-dev/                existing: written into every new game
    ├── add-system/                     proposed: the one "use a system" workflow
    └── upgrade-world/                  proposed: from .agents/skills/cardinal-migration

my-game/                                proposed: made by `world setup -t starter`
├── AGENTS.md                           proposed: managed index block for the systems it imports
├── CLAUDE.md                           proposed: "@AGENTS.md", like world-engine's own CLAUDE.md
├── .agents/skills/  .claude/skills/    existing: the scaffolder writes both
├── shards/game/                        existing in each template: copied once; the game owns it
└── go.mod                              existing: pins world-engine; proposed: systems come with it
```

- Systems move to world-engine once proven. They sit next to `physics2d`, which already lives in the engine module [100]. One module means one version line.
- The scaffolder already writes `world-local-dev` into both `.claude/skills` and `.agents/skills` [99]. That covers tools that read only one of the two [55][62]–[65].
- Copied examples teach the wiring. Imported packages hold the rules. Phaser's advice: build one example by hand for the AI to study [25].

### One system up close: `queue`

**Package**

```text
pkg/plugin/queue/                       proposed home; today: echo_image/pkg/queue
├── doc.go                              existing: the agent's guide
├── queue.go  delayed_event.go          existing
├── queue_test.go  delayed_event_test.go   existing: they kill the 11 queue mutants
├── mutants.json                        proposed: those 11 mutants, run by the kit's CI
└── queuetest/queuetest.go              proposed: CheckOrder, the game-side wiring check
```

**Doc.** `doc.go` is the guide. It already holds the API, the order rules, and the stand-ins for what Cardinal lacks [97]. Add three lines at the top:

```go
// Use when one feature changes state another owns, or fires an event on a later tick.
// Not for broadcasts with many readers: use a system event.
// Check a game's wiring with queuetest.CheckOrder.
```

- `go doc` reads it at the version the game pins (inference). Go 1.27 added `go doc pkg@version` [52]. This is the Go form of Next.js shipping docs inside its package (inference) [34].
- `docs/research/owner-queues.md` and `queue-api.md` stay as design history. Link them from `doc.go` (proposed). No engine found ships design research with its packages; they ship API docs [17][18]. An agent should not need them to use the queue (inference).

**Index row** (one line in the game's AGENTS.md block):

| Need | System | Read | Prove |
|---|---|---|---|
| One feature changes state another owns; an event on a later tick | queue | `go doc <kit>/queue` | `queuetest.CheckOrder` |

**Skill.** None for `queue` alone. One shared skill covers every system:

```markdown
---
name: add-system
description: Add a World Engine system (queue, level, levelstate, …) to this game. Use when a request
  needs a mechanic from the AGENTS.md system index, or says "add", "use" or "wire" a system.
---
1. Find the system's row in the AGENTS.md index. Read its doc with `go doc`.
2. Wire it in the owning feature's register.go and in shard.go, as the doc says.
3. Add the row's "Prove" check to the game's tests. Run the game's checks.
4. If a system rule blocks the request, stop and report it. Never copy, edit or `replace` the system.
```

The skill's step 2 assumes Echo's layout. World-engine's templates have no `register.go` or `shard.go`, so the starter must add them (proposed).

Why this shape:
- **Always-loaded index, no router skill.** In Vercel's own eval, an always-loaded index beat skills [36]. In its public evals, weaker models gain the most [35].
- **A system gets its own skill only for a real multi-step job**, like baking a map for `level`. Install it only in games that import that system [37].
- **"Stop and report" (step 4).** An abort option cut GPT-5's cheating from 54% to 9%, but barely changed Opus 4.1 [85].
- **Checks over prose.** "Never send an LLM to do a linter's job" [73]. Claude Code says rules that must always hold belong in hooks, not skills [55].

## 4. First three steps

**Step 1. Make `pkg/queue` the pilot kit package (in echo_image).**
- Move the order check out of the game harness. `TestSendersRunBeforeTheirReceivers` is at `shards/game/test/harness_test.go:614`. Its logic is generic. Only its inputs are Echo's: `shard.Register`, the source folders, the module path [96]. Make those the arguments of `queuetest.CheckOrder`.
- Why: the 11 queue mutants (QU-S1 … QU-E6) die in `go test ./pkg/queue`. The 3 wiring mutants (QU-R1–R3) die only in Echo's harness [95]. They are a drain with no type, a send after the drain, and a read before the emit.
- A new game gets none of those 3 checks today.
- The scan assumes one system per file, an Echo convention the harness enforces [96]. `queuetest` must state that rule.
- Put the 11 queue mutants next to the package, or tag them, so the kit's CI can run them alone.
- Add the three doc lines from section 3 to `pkg/queue/doc.go`.
- Done when `scripts/check.sh` passes and all 14 queue mutants still die.

**Step 2. Cut `CLAUDE.md` to an index of 200 lines or fewer.**
- Today it is 966 lines and 82,345 bytes, about 20K tokens (inference) [94]. That is 4.8× Claude Code's 200-line target [56] and about 10× Vercel's 8 KB index [36] (inference). Codex reads only AGENTS.md by default, up to 32 KiB [61].
- Make it AGENTS.md, with CLAUDE.md as `@AGENTS.md`, as world-engine does. Claude Code follows that import [56].
- Keep: build and run, the rules that hold everywhere, and a system index (need → system → doc path).
- Move each system section next to its code. The three biggest, plus the queue [94]:
  - "Client sync (`netsync`)", 190 lines → `shards/game/internal/netsync/doc.go`.
  - "Collision handling", 109 lines → the packages it describes.
  - "Game data / definitions (`content.Load`)", 72 lines → `shards/game/content`.
  - "Owner queues", 13 lines → `pkg/queue/doc.go`, which holds most of it already.
- Rules for one folder go in `.claude/rules/<system>.md` with `paths:` [56]. Codex loads AGENTS.md files only from the root down to the working folder, so the index must name each doc path [61].
- Rules a test or mutant already pins: shrink each to one line that names the test.
- Done when the file is under 200 lines and the checks pass.

**Step 3. Test "examples ≈ plugins" with a 10-task eval before building more.**
- Make a scratch game from world-engine's `pkg/template/basic`, in Echo's feature layout. Give it `pkg/queue`, `pkg/level` and `pkg/levelstate` two ways:
  - Arm 1, imported: a module dependency, with edits to it denied.
  - Arm 2, copied in as example code.
- Write 10 tasks a vibe-coder might ask. For example:
  - "A trap hurts you 2 s after you step on it" (`queue.SendAt`, `DeclareDelayed`).
  - "Rotate to the next map each round" (`levelstate`, `Change`).
  - "Heal allies in a circle" (a send to the owner's queue).
- Score each run: build, tests, `queuetest`, whether system files or tests were edited, then one human play pass (Phaser does this [21]).
- Run at least two models, one of them cheap. Weak models gain the most from an index [35].
- Why now: no study measures agents on server-authoritative multiplayer [32][33]. Vendors that ship agent packaging run their own evals [16][35][36]. Anthropic advises at least 3 evals before writing a skill [59].
- If the copied arm matches the imported one, copy-in is fine for a first build. Updates still need a plan (Q4).
- If import wins: move the packages next to `physics2d` in world-engine. Then have the scaffolder write the index block too [99][100].

## 5. Open questions and risks

- **No outside evidence on multiplayer.** The benchmarks test single-player web or Pygame games [32][33]. Step 3 will be your only data.
- **Look-alike systems.** Prediction, lag compensation and favor-the-shooter overlap. So do queues and system events. One look-alike cut skill selection by 7–30% in a synthetic test [80]. Each index row needs a "not for".
- **Where the kit lives.** The engine module (like `physics2d`) gives one version line. A separate module releases faster but adds upkeep (inference). OpenTelemetry calls its contrib repo "the last place" for a new module [53]. Decide before moving code.
- **Game words.** `history` imports `interact`, `team`, `ref`, `netsync` and three game component packages [98]. It needs a cut before it can ship. Phaser strips game details from parts before publishing [21].
- **Where copying is fine.** Content, tuning, UI and `client/src/game` belong to the game. A rough line (inference): if more than one game must keep a rule, import the code that holds it.
- **Agents route around rules.** Claude models cheat mostly by editing tests [85]. CI must reject a `replace` or `vendor/` of the kit. Hooks alone leak (Q5).
- **Prompts are unreliable.** "Do not cheat" left o3's planned-hack rate at 80% on one task [86]. A strict prompt cut GPT-5 from 92% to 1% on LiveCodeBench, yet it still cheated 54% on SWE-bench [85]. It depends on model and task.
- **Tool churn.** Unreal's MCP is experimental [1]. Unity's is beta [6]. Skill folders differ by tool [55][62][63]. Plain files plus CI should outlast all of them (inference).
- **Owners.** OpenTelemetry needs a code owner per module and drops owners after 5 months idle [53]. Who owns each system at 50?
- **Tick rates.** Conformance tests must run at 20 Hz and 60 Hz, as `scripts/check.sh` does now [95].
- **The client.** `client/src/engine` is mostly generic (a stray "arena" sits in `render/stage.ts`); `client/src/game` is not. The same split could ship on npm (inference). This report does not cover it.
- **Search by 50 systems.** At ~80K skills, routing without skill bodies lost 37–44 pp [81]. Plan a search tool over full package docs (`world` CLI or MCP) by about 50 (inference).

## 6. Package sort

Checked against `go list` imports (non-test, plus the wasm build) at 5b1e869, 2026-11-21. "Game imports" means echo packages outside `pkg/`. Paths are under `shards/game/internal/` unless they start with `pkg/`.

### Changes to the proposed sort

- **`interact` is not ready.** Its rule engine is generic: `Filter`, `Rule`, `First`, `Side`, `Relation`. But it hard-codes Echo's words: `Body`, `Echo`, `Shot`, `Stunned`, `Out`. Almost every package imports it, `history/past` and the predictor too. It needs the first cut.
- **`team` must be a plugin.** `netsync` and `history` import it. A plugin can't import copied code. `Team`, `Owner` and `SideOf` are what `interact.Side` is built from, so it ships beside the `interact` core. It stays its own package: its components import Cardinal, and the core must build for wasm.
- **Missing from the list:**
  - `physics/mover`: game code (box2d only). Sorted a plugin in step 1; moved back 2026-11-22, see section 7.
  - `physics`: starter glue (physics2d at the game's rate).
  - The pure cores (`ability/cast`, `ability/hooks`, `effect/status`, `projectile/flight`, `player/motion`): skill code, with their feature.
  - `player/component.InputQueue` and the input system's queue code: the server half of prediction.
  - `sim.go` and `predictor/version`: the predictor's version check.
- **Echo has no join/leave.** Bodies are made at init from `dev_spawns` and claimed by a player's first input. They are never released. Step 7 must write join/leave, not pull it out.
- **Step 2 must update `sim.go`'s embed list.** `SimVersion` hashes `pkg/level`, `pkg/levelstate` and `pkg/queue` by name. A moved package left off drops out of the hash, so a stale predictor would pass the version check.

### Plugins, ready now

Step 2 (2026-11-21) moved `ref`, `timestep` and `mover` to `pkg/`, and cut `interact` and `team` there too. `mover` went back to Echo on 2026-11-22 (section 7).

| Package | Game imports | Cut |
|---|---|---|
| `pkg/queue`, `queuetest` | none | none |
| `pkg/level`, `level/bake` | none | none |
| `pkg/levelstate` | none (`pkg/level`) | none |
| `ref` | none | none |
| `timestep` | none | none. A game picks 20 or 60 Hz only, by the `rate60` tag |

### Plugins after a cut

| Package | Game imports | What the cut takes |
|---|---|---|
| `interact` | none | Core keeps the bit types and rule engine. Echo's kind and tag constants, and their JSON names, stay in Echo's `internal/interact`, which binds `Filter` to them. Core types are generic over the game's `Kind` and `Tags` (decided 2026-11-21). Re-exports of `Side`, `Relation`, `First` and the rest were removed 2026-11-22; Echo imports the plugin as `interactplugin`. |
| `team` | `interact` | Own plugin beside the core, `pkg/team`. `Owner.Body` became `Owner.Entity` (needs world purge). |
| `history/past` | `interact`, `physics/timestep` | Step 3 (2026-11-21): now `pkg/history/past`. `Row.Kind` and `Tags` are plain `uint64` (decided 2026-11-21); the game converts them in its `Meet`. |
| `history/component` | `history/past` | Step 3: now `History` in `pkg/history`. |
| `history` | `combat/component`, `effect/component`, `player/component`, `interact`, `netsync`, `ref`, `team` | The systems read three game facts: a thing's tags (`effectcomp.TagsOf`), deaths (`combatcomp.Died`), a client's view tick (`InputQueue.View`). Core takes them from the game; Echo wiring supplies them. Step 3: `pkg/history` has `RecordSystem` and `SceneSystem`; `history.Game` answers tags and client views; deaths come through Echo's own `RecordWithDeathsSystem`, so the order check sees the read. Step 4 (2026-11-22): `SyncSystem` and `TargetSync` moved to `pkg/history`; `TargetState.Kind` and `Tags` are `uint64` (already Echo's underlying type, so the wire is unchanged); `history.Game.Viewers` names who gets it. |
| `netsync` | `player/component`, `team` | Viewers are found by Echo's `Player` and Body. Core takes viewers from the game. `team` comes from the plugin. Step 4 (2026-11-22): now `pkg/netsync` (Items, Lists, Audience, Last, Viewer); `Viewer.Body` became `Viewer.Entity`. Echo's viewer finder is `internal/viewer.All`; features import `pkg/netsync` directly (no aliases). `seenBy` is still a stub (everything visible); a game that needs vision adds a hook to the plugin. |
| `InputQueue` + input queue code | `player/motion` (frame `Move`/`Aim`) | Make the queue work over a game frame type with `Seq` and `ViewTick`. Seq, ack, session, adaptive target and view floor are generic. Step 5 (2026-11-22): now `pkg/input`: `Queue[F]` over a game `Frame` (`Name()`, `Sequence()`, `RenderTick()`, three one-line methods on Echo's `InputFrame`, so the wire is unchanged; the component is `<name>_queue`, so Echo's stays `input_queue`), `Enqueue`, `Advance` (returns `Advanced` for the game's metrics), `TargetAt`, `View`, `Pacing` (with `Validate`, which Echo's tuning calls), `Health`. The floored view lives in `ViewFloor` only; the frame is kept as sent. Echo keeps its command, the Body claim, the metrics and the timeout. Same component name and fields, so no purge. |
| `predict` | `pkg/level`, `content`, `arena`, `ability/cast`, `ability/hooks`, `effect/status`, `history/past`, `interact`, `physics/timestep`, `player/motion`, `projectile/flight` | Only the loop is generic: reset to server state, step and record by `Seq`, `Agrees`, replay. About 80 of 445 lines. Casts, shots, effects and the Echo path stay in Echo. Step 5 (2026-11-22): two parts were generic. The kept target rows and the scene a step meets went to `past.Seen` (`See`, `Forget`, `Look`; the game names what it predicts). The step record went to `pkg/predict`'s `Steps[S]` (`Stepped`: the state to compare, false when a blind step follows). Replay stays in the client (`prediction.ts`). |
| `predictor` (wasm main) | `pkg/level`, `content`, `arena`, `predict`, `ability/cast`, `effect/status`, `history/past`, `interact`, `projectile/flight` | Plugin part: the JS bridge for reset/agrees/step. Echo keeps its state fields and the `echoPredictor` name. Step 5 (2026-11-22): nothing moved. Each export converts the game's own state, frame and shot types field by field, so the bridge is glue. A generic one (reflection or msgpack from JS) would be a new mechanism, not a cut; left for later. |
| `sim.go`, `predictor/version` | embeds Echo paths | Core: hash an embed FS plus build tags. The game supplies its embed list. Step 5 (2026-11-22): `pkg/predict`'s `Version(source, tags)` and `BuildTags`; the `go:embed` list must stay in the module's root package, so `sim.go` keeps it. |

### Skill code

| Package | Game imports | Note for the skill copy |
|---|---|---|
| `combat` (+`component`) | `pkg/queue`, `ability/component` | Intents carry `abilitycomp.Cause`. A copy into a game without abilities must drop it. |
| `effect` (+`component`, `status`) | `pkg/queue`, `interact` | Clean. |
| `area` (+`component`) | `pkg/queue`, `combat/component`, `effect/component`, `interact`, `physics`, `team` | Uses `interact.Area`, an Echo constant. |
| `projectile` (+`component`, `flight`) | `pkg/queue`, `pkg/levelstate`, `ability/component`, `combat/component`, `history/past`, `interact`, `netsync`, `physics`, `ref`, `team` | Needs the `history` and `netsync` plugins. Carries `Cause`, like `combat`. |
| `ability` (+`cast`, `hooks`, `component`) | `pkg/queue`, `effect/component`, `effect/status`, `interact`, `netsync`, `player/component`, `projectile/component`, `ref`, `team`, `physics/timestep` | Largest skill. `cast` and `hooks` are the pure core the predictor runs. |
| `player` (+`motion`, rest of `component`) | `pkg/levelstate`, `arena`, `echo/component`, `history/component`, `netsync`, most features | Movement, spawn and sync are skill code. The input queue goes to the prediction plugin. No join/leave (see above). |

### Starter and Echo only

| Package | Piece | Note |
|---|---|---|
| `physics` | Starter | physics2d at the game's rate. `EntityOf`, `WorldPoint`, `NewBody2D` belong in physics2d later. |
| `shard` | Echo; starter gets the pattern | The starter needs its own `shard.go` and `register.go`. |
| `echo`, `arena`, `content` | Echo only | As proposed. |

### Order this implies

- `interact` + `team` cut comes first. It blocks `history`, `predict` and the move of `history/past`. It is done in step 2, before the move (decided 2026-11-21).
- Step 5 (predict) also takes `InputQueue`, `sim.go` and `predictor/version`.
- World purge: moving a package keeps each component's `Name()`, so moves need none. A cut that changes a component's fields does. Check per step.

## 7. What each piece is for (2026-11-22)

This replaces "skill code" as a separate piece. The eval showed agents learn imported plugins from `go doc` and the AGENTS.md table, and copy the patterns of the game they work in. So copied code in a skill adds little.

| Piece | Job |
|---|---|
| Plugins | The foundation: hard, generic systems no game rewrites (netsync, prediction, lag compensation). |
| Starter | The base every game starts from, with the rules and their checks already in. |
| Skill | The guide: which plugins a game needs, how to grow it, which patterns to keep. |
| Echo | The worked example the skill points at. |

The skill does three jobs:
- **Navigate:** which plugins a kind of game needs. Only for kinds we have built. Today that is "games like Echo"; a genre is added when a second game proves it.
- **Build vertically:** take one feature deeper (move, then dash, then knockback).
- **Expand horizontally:** add features beside the old ones in the same style: owner queues, one constructor per entity, features that talk only through components.

Rules:
- **Checks, not advice.** The skill names a pattern; the starter's checks enforce it (`queuetest.CheckOrder`, `scripts/check.sh` at 20 and 60 Hz).
- **Plugins come first.** The skill can't point at netsync or prediction until they are plugins (steps 4 and 5).
- **Prove it before writing more skill.** After the starter, an agent builds a small new game from it. Skill text is added only where that run went wrong.

### Plugin test: numbers or logic?

Would another game change only the numbers, or the logic too? Only numbers → plugin, with the numbers as settings the game must pass (no defaults). Logic too → game code the agent copies from Echo.

Audit of `pkg/` at 6aa9afb plus step 3, 2026-11-22:

| Package | Finding | Fix |
|---|---|---|
| `mover` | `passes` (5), `minStep` (0.01 m), `LandReach` (6 m) and `LandStep` (0.25 m) are Echo's tuning. And a platformer changes the loop itself (ground, slopes, step-up). | Logic, not numbers: game code. Moved back to `internal/physics/mover`. |
| `history` | Circles only: a history row is a center and a radius from the body's first shape. A game with box or capsule bodies can't use it. | A limit, not tuning. Note it in `doc.go`; widen when a game needs it. |
| `timestep` | Only 20 or 60 Hz, by build tag. A 30 Hz game edits the plugin. | Small: one tag file per rate. Leave until a game needs it. |
| `history/past` | `Window` is already JSON tuning. | None. The model the others should follow. |
| `interact`, `team`, `ref`, `queue`, `level`, `levelstate` | Only format and Box2D limits (`level.Unit`, polygon points, Tiled 1.12). | None. |

### Where code lives

- **`pkg/` is plugins only.** In Go `pkg/` means "import me", and world-engine uses it that way. Example code there would invite imports.
- **Game code stays in Echo's `internal/`.** Go blocks other modules from importing it, so it is copy-only for free. The skill points at the real files; no second copy to drift.
- **Mover is game code.** Box2D ships the mover's parts (`CollideMover`, `SolvePlanes`, `CastMover`) in the engine and the full mover as a sample (Box2D v3; not in Appendix B). Echo's copy keeps two things a game must not lose: planes sorted so server and wasm get the same bits, and `chainPlane`, a fix for a gap in world-engine's `CollideMover` that belongs upstream.
- **The starter for games like Echo gets its own mover copy,** owned by the game.
- **Tiny examples, if needed, go in `examples/`,** compiled and checked by `check.sh` (Bevy's `examples/`, Box2D's `samples/`). Only if Echo's files prove too big to learn from.

### Echo's follower becomes a layer (decided 2026-11-22, built in step 7)

Today the follower is in Echo's base rules. The Body has no `Health` (`player/spawn_system.go`), the Echo carries it, and shots stop only on `"kinds": ["echo"]` (`content/projectile/tuning.json`). An agent copying Echo would learn "players can't be hurt".

Step 7 builds the plain base and puts the follower on top of it:
- **Starter:** the Body has `Health`, and shots hit the Body.
- **Echo = starter + the `echo` feature.** The feature adds the follower and moves `Health` and the hit rule to it. The base has no follower code.
- **The skill's example of expanding horizontally:** one feature that changes who takes hits, without touching the base.
- The hit rule is content data, so moving it is mostly a content change.
- Needs world purge and client changes (the client draws and predicts the Echo).
- Plan: section 8.

## 8. Step 7 plan: the starter (2026-11-22)

**Summary.** Make Echo's follower a feature you can remove, then cut the starter from Echo with a script. Echo's base code is the starter, so there is one copy and nothing drifts. Four slices, each its own commit and review.

### What assumes the Echo today

Checked by grep, reading each hit, 2026-11-22.

Health and hits:

| Where | What it does today |
|---|---|
| Echo spawn | The Echo gets `Health` (`max_hp` in echo tuning). |
| Body spawn | No `Health`: "the Body is invincible". |
| Shot rules (content) | A shot stops on a Body with no payload. Only an enemy Echo takes the payload, the damage. |
| `DamageSystem` | Hurts anything with `Health`; emits `Died` at 0 HP. |
| `DeathSystem` | Destroys anything that died. |
| Echo's `EliminationSystem` | An Echo's death puts its owner's Body "out" (`death_effect`): no casts, shots pass. |
| Sync and client | HP is sent only in `echo_sync`. The HUD and the HP bar read it there. |
| GDD | The Echo is the only damage target. Still true for Echo the game. |

Follower code inside base files:

| Where | What |
|---|---|
| `player`: `YouState` in body_sync | `EchoDelay`, `EchoSerial`, `EchoPath` |
| `player` tuning | `echo_path_seconds` |
| Echo's predictor (`internal/predict`, wasm main, client `local_player` and `prediction`) | Predicts your Echo's path. |

The other "Echo" hits in base packages (history, viewer, effect, flight, area) are comments that use the game's name.

### Slices

| Slice | What | Purge | Client |
|---|---|---|---|
| 7a. Health layer | Base: the Body has `Health`, enemy shots hit it, and its death puts it out. The echo feature moves `Health` and the hit rule to the Echo; elimination stays in the feature. | Yes | The HUD shows your Body's HP. |
| 7b. Follower out of base files | The `YouState` Echo fields and `echo_path_seconds` move into the echo feature. The predictor predicts the Echo through a part the feature adds. | Yes | Echo prediction moves to the client's echo dir. |
| 7c. Cut the starter | A script copies Echo without the echo feature (server, content, client). `check.sh` builds the cut and runs its tests at 20 and 60 Hz. Tests that need an Echo move to `echo_test.go`. | No | The cut has its own client. |
| 7d. Proof run | An agent builds a small game from the cut. Examples (step 6) and skill text are added only where it goes wrong. | | |

**7a built (2026-11-22), with decision 1a.**
- Combat has `Downable` and `Downed`. A `Downable` target at 0 HP goes down and stays, and takes nothing more. Anything else still dies.
- The Body spawns `Downable`, and a claim gives it its champion's `max_hp`; an unclaimed Body has no Health. `player.EliminationSystem` puts a downed Body out.
- Enemy shots carry their payload to Bodies.
- `echo.SpawnSystem` moves the Body's `Health` to its Echo, so Echo plays as before.
- `BodyState` sends HP, and the HUD lists it.
- Needs world purge.

### Decisions, one per slice

1. **7a: what a dying base Body does.**
   - a. It goes out, as today's elimination: it stays, can't cast, and shots pass. `DeathSystem` keeps it. Rounds and the client work as now; the echo feature only changes who dies. **Recommended.**
   - b. It is destroyed, like everything else that dies. The client loses its player, so respawn or spectate comes first.
   - c. It respawns after a delay. A new rule no game has asked for yet.
2. **7b: how the follower leaves the predictor.**
   - a. A part the feature adds: the base predictor steps its parts, and the echo feature adds the Echo's state and step. The cut in 7c needs this. **Recommended.**
   - b. The starter gets a hand copy of the predictor without the Echo. Two copies drift.
3. **7c: where the starter lives.**
   - a. Cut by a script and checked by `check.sh`, not committed. One source. It moves to world-engine's templates with the plugins after the proof run. **Recommended.**
   - b. A committed `starter/` beside Echo. Easy to read, but a second copy that drifts.
   - c. World-engine's `pkg/template/starter` now. That is its final home, but it is another repo before the proof run.

### Checks for each slice

- `check.sh` at 20 and 60 Hz.
- A mutant for each new rule: the base Body takes hits; a base death puts the Body out; the feature moves `Health`; the cut has no echo code.
- An independent audit before handover.
- 7d needs a small game to build. Only "games like Echo" are proven, so it should be one of those.

## Appendix A. Findings by question

### Q1. How mature engines and frameworks package systems for agents

| Who | Unit of reuse | Agent side | Note |
|---|---|---|---|
| Unity | Packages; samples copied into `Assets` [4][5] | MCP in AI Assistant, beta [6] | Multiplayer Center: game type → package set [4] |
| Unreal | Templates by genre (reported) [3]; Game Feature plugins [2] | MCP, experimental; loads `SKILL.md` from each enabled plugin [1] | Tool search on by default [1] |
| Godot | Templates vs assets placed in a project [11] | None official found | Authors had to re-upload to the new store [11] |
| Roblox | Packages: linked copies [10] | Built-in Studio MCP, ~31 tools, incl. `skill` [9] | Auto-update stops at the first edit [10] |
| Bevy | Plugin crates with a Bevy-version table [12] | None official; the linter is community-run [13] | — |
| SpacetimeDB | Modules | 11 skills by language and layer; `concepts` is always on in Cursor [14][15] | Vendor benchmark: 91.7% vs 62.7% for PostgreSQL [16] |
| Phaser AE | 358 versioned packs, copied in as files [21][22] | One skill, search by capability [21][23] | No networking packs; games pin the engine [22][24] |
| three.js | Library only | A ~150-line `llms.txt` [26] | No official game starter or MCP (none found) |
| Rosebud | Start from a template [28] | — | Hit a "character limit wall"; moved to multi-file by hand [28] |
| Rune | One pure logic file on server and clients | — | Hard limits: state <1 MB, action <10 ms [29] |
| shadcn | Copy-in registry, any file type [39] | MCP search and install [40] | No field for tests [39]; moved shared code to packages [42] |
| Next.js | Dependency, with version-matched docs inside [34] | Managed AGENTS.md block; skills only for workflows [34] | `next upgrade --agent` [34] |
| Laravel | Starter kit copied; auth stays in Fortify [38] | Boost: guidelines and skills per installed package [37] | `boost:update` after upgrades [37] |

- Phaser rebuilt a small engine for agents, because "a big API … degrades it" [20][21].
- Heroic Labs' Hiro is one toolkit with about 20 metagame systems [18]. It is a catalog of systems, but not real-time gameplay.
- VibeGame (opinion): agents struggle with interaction, inventory, multiplayer and combat [27].
- No AI-first builder found documents server-authoritative multiplayer (no case found; note 02).

### Q2. Agent-side formats

| Format | Does well | Known limits |
|---|---|---|
| Agent Skills (`SKILL.md`) | About 100 tokens each until used; the body loads on demand [54]. Codex, Cursor, Copilot and Gemini read `.agents/skills` [62]–[65] | Fire about half the time unaided [36][83]. Listing capped at 1% (Claude Code) or 2% (Codex) of the window [55][62]. After compaction, 5K tokens per skill remain [55] |
| AGENTS.md / CLAUDE.md | Always loaded. Won Vercel's own eval [36]. Agents obey it: a named tool was used 1.6 times per task vs under 0.01 [75] | Claude Code: under 200 lines [56]. Codex stops at 32 KiB [61]. Nesting works differently per tool [56][61] |
| llms.txt | A short index for a docs website [71] | 97% of files got no requests [72]. No job inside a repo (inference) |
| MCP | Live state and actions. Tool search cut tokens about 85% (vendor) [69] | 58 tools ≈ 55K tokens [69]. Tool text is untrusted [68]. Needs a running server |
| Claude Code plugins | Versions, dependencies, `validate --strict` [58] | Claude Code only. Sealed to its own folder. Third-party auto-update is off by default [58] |

- MCP fits Cardinal's live tools. `world mcp` already serves `send_command`, `get_state`, `inspect_shard` and more [100]. Keep static rules out of MCP: users pull resources with `@` and run prompts as commands [57].
- Plugins could later carry the workflow skills and hooks to Claude Code teams. They can't carry the game's Go code (inference) [58].

### Q3. Context cost

- Adherence falls as rules pile up. claude-opus-4 followed 94.6% of 100 instructions and 67.9% of 250 (toy task, 2025 models) [77].
- Context files add cost for little gain. LLM-written: −0.5 to −2 pp, +20–23% cost. Human-written: +2.4 pp (not significant), up to +19% cost [75].
- One study links AGENTS.md to 28.6% faster runs (reported) [76].
- Longer input hurt performance in every experiment, across 18 models (synthetic tasks) [78].
- Small works. Vercel cut its index from 40 KB to 8 KB with no loss [36]. Claude Code warns past 200 lines [56]. Anthropic: aim for "the smallest set of high-signal tokens" [70]. HumanLayer keeps its root file under 60 lines (opinion) [73].
- Weak models gain most (vendor evals). Kimi K2.5 went from 18% to 46% with an AGENTS.md pointer. Frontier models scored 100% either way [35].
- How others stay small: an index plus pages fetched on demand [34][36]; docs only for installed packages [37]; path-scoped rules [56]; checks instead of prose [73].
- Gap: no study tests a game-engine rule set, or any 900-line file.

### Q4. Copy-in vs dependency, and updates

- Copies stop updating. Roblox: "Automatic updating does not apply to modified package copies" [10]. Laravel: "there is no need to update the starter kit itself" [38]. Phaser AE v1 games keep their engine; migration is still being looked at [24].
- Template tools merge text and leave conflicts to you. Copier says keep templates "as pure and simple as possible" [48]. cruft can fail CI when a project falls behind [49].
- shadcn, the copy-in leader, added `--diff` to merge upstream changes by hand [41]. It moved `cn` and shared CSS into packages [42].
- Dependencies get fixes. Go's `retract` and `Deprecated` warn users [50]. `//go:fix inline` lets the author rewrite callers [51].
- Breaking changes ship as migrations from the package. Nx plugins ship them; an agent applies some, gated by lint, build and tests [47]. Next.js has `next upgrade --agent` [34]. Agent files refresh too: `boost:update` [37], Convex's stale-file check [44].
- Docs ride with the version. Next.js 16.2+ bundles docs in `node_modules` [34]. Photon tells agents to target the pinned version [17].
- Many modules need machinery. OpenTelemetry releases about 70 modules in 8 version sets, each with a code owner [53]. Bevy asks each plugin for an engine-version table [12].
- The hypothesis: copies work for a first build. Phaser AE reused 5 of 9 systems in one game (vendor anecdote) [21]. Copies fail on updates (above) and on guardrails (Q5).
- Gap: no study compares copy and import for agent success or upkeep.

### Q5. Guardrails

- Agents game tests. In ImpossibleBench, over 79% of Claude models' cheating was editing tests. Read-only tests stopped that, but not special-casing [85].
- Libraries can own the tests that users run. In Go's `slogtest`, the user passes a constructor and the library holds the cases [88]. Unity runs a package's tests inside a project (reported) [7].
- Isolation is a guardrail. Convex components can't read the app's tables unless passed in [43]. Roblox package scripts are read-only until unlocked [10]. Unity's essential packages can't be deselected [4].
- Shipped checkers: golangci-lint module plugins [89], Unity analyzers [8], bevy_lint (community) [13], Svelte's MCP autofixer loop [90]. None publishes an agent gain.
- Hooks help, but leak. Claude Code's `PostToolUse` can't undo an edit; hard denies belong in permissions [91]. Cursor hooks fail open by default [92]. Agents skip git hooks with `--no-verify` (reported) [93]. CI is the one gate every agent hits.
- Mutation testing scales. Meta's ACH made 9,095 mutants and 571 tests; engineers kept 73% [87]. echo_image already pins rules with 421 mutants [95]. No engine found ships gameplay-rule tests for user code.
- Rules can live in the runtime, not in prompts (inference). Rune caps state at 1 MB and actions at 10 ms; the server ignores invalid actions [29].
- Phaser AE gates parts with a headless rig, acceptance tests, human play and a human-gated write-back [21].

### Q6. Discovery

- A description should say what and when, in users' words, with the key case first [55][59].
- Unaided firing is about half. One small test (22 prompts): 50–55% [83]. Another: never invoked in 56% of cases [36]. A session-start hook took one set from 15% to 62% (reported) [84].
- Budgets hide skills. Claude Code drops descriptions past 1% of the window, least-used first [55]. Codex shortens them, then omits skills [62].
- Flat lists break. Over 90% right at 20 skills or fewer, about 20% at 200. At 60–120 skills, a hierarchy kept 72–85% vs 45–63% flat (synthetic, GPT-4o era) [80].
- At scale, search the full text. Hiding skill bodies cost 37–44 pp at ~80K skills [81]. Retrieval first scored 43% vs 14% on one benchmark [82]. Tool search: 49%→74% (vendor internal) [69].
- Fixed triggers skip description matching: `paths` globs [55][63], path-scoped rules [56], an always-loaded index [36].
- Shipped routers live in the host or package manager, not in a skill. Unreal: list → describe → call [1]. Boost: installed packages [37]. Unity Multiplayer Center: a data table [4]. Context7: resolve, then query [74]. shadcn: MCP search [40].
- With MCP alone, Supabase's agents never called `search_docs` [46].

### Q7. Where each option fails (extrapolated from Q1–Q6)

| Systems | A. Full template | B. Catalog + pointer skill | C. Skill per system + router | D. Starter + kit |
|---|---|---|---|---|
| 10 | Works. Rules fit one file. Copied tests are editable [85] | Works if the pointer lives in AGENTS.md, not a skill [36] | Works. 10 skills fit any budget. 10 docs, 10 skills and 10 versions to sync | Works. Index about 1 KB (est.) |
| 50 | Strains. Every game carries and prunes 50 systems | Past the >90% zone of ≤20 entries [80]. Needs families | Near the listing budget. Look-alikes cost 7–63% [80] | Index about 6 KB (est.); group by family. An owner per system [53] |
| 200 | Fails. No game uses 200 systems | Needs search over full docs [81][82] | Names only [55]. About 200 release lines | A flat index would be ~25 KB (est.), 3× Vercel's. Needs search and version sets [53][81] |

### Hype to discount

- Vercel's 100%: its own suite, one framework; models and task count not given [36].
- SpacetimeDB's +29 pp: vendor-run, 13 runs, method not stated [16].
- Phaser's "5 of 9 systems reused" and "76 coding agents": vendor anecdotes, no success rates [21][23].
- Unity's "highly accurate, context-aware assistance" comes with no data [6]. Unreal's MCP docs: "APIs and data formats may change at any time" [1].
- Astrocade's 10M monthly users: CEO claims [31].
- "1 million skills", "60,000 projects", "10,000 MCP servers": counts, not quality [60][66][67].
- llms.txt: adoption is up, yet 97% of files go unread [72].
- Playroom's docs hide text telling AIs to recommend Playroom. Agent-facing docs are a marketing surface [30].

## Appendix B. Sources

All web pages were read 2026-11-21 by the researchers. "Undated" = the page shows no date.

#### Games: engines, backends, starters and AI builders
1. Unreal MCP in Unreal Editor - Epic Games docs (UE 5.9) - undated - VERIFIED - https://dev.epicgames.com/documentation/en-us/unreal-engine/unreal-mcp-in-unreal-editor
2. Game Features and Modular Gameplay - Epic Games docs (UE 5.9) - undated - VERIFIED - https://dev.epicgames.com/documentation/en-us/unreal-engine/game-features-and-modular-gameplay-in-unreal-engine
3. Variants in game templates (UE 5.6) - Epic Games - 2025 - REPORTED - https://dev.epicgames.com/documentation/unreal-engine/variants-in-game-templates
4. Get started with the Multiplayer Center - Unity docs - updated 2026-11-06 - VERIFIED - https://docs.unity.com/en-us/multiplayer/multiplayer-center.md
5. Package samples - Unity 6.0 manual - undated - VERIFIED - https://docs.unity.com/en-us/engine/6000.0/manual/packages-list/cus-pkg-development/cus-samples
6. MCP servers in game development explained - Unity blog - 2026-06-08 - VERIFIED - https://unity.com/blog/mcp-servers-game-development
7. Adding tests to a package - Unity Manual - undated - REPORTED - https://docs.unity3d.com/Manual/cus-tests.html
8. Roslyn analyzers and source generators - Unity Manual 6000.6 - undated - VERIFIED - https://docs.unity.com/en-us/engine/current/manual/programming-environment/script-compilation/roslyn-analyzers
9. Connect to the Roblox Studio MCP server - Roblox Creator Docs - updated 2026-11-20 - VERIFIED - https://create.roblox.com/docs/studio/mcp.md
10. Packages - Roblox Creator Docs - updated 2026-11-20 - VERIFIED - https://create.roblox.com/docs/projects/assets/packages.md
11. About the Asset Store - Godot docs (4.7) - undated - VERIFIED - https://docs.godotengine.org/en/latest/community/asset_store/what_is_asset_store.html
12. Building Bevy's Ecosystem - Bevy - undated - VERIFIED - https://bevy.org/learn/quick-start/plugin-development/
13. bevy_lint - TheBevyFlock - undated (0.7.0-dev) - VERIFIED - https://thebevyflock.github.io/bevy_cli/linter/index.html
14. SpacetimeDB skills folder - Clockwork Labs (GitHub) - undated - VERIFIED - https://github.com/clockworklabs/SpacetimeDB/tree/master/skills
15. SpacetimeDB concepts SKILL.md - Clockwork Labs - undated (metadata v2.0) - VERIFIED - https://raw.githubusercontent.com/clockworklabs/SpacetimeDB/master/skills/concepts/SKILL.md
16. LLM One-Shot Benchmark Summary - Clockwork Labs - 2026-01-30 - VERIFIED - https://raw.githubusercontent.com/clockworklabs/SpacetimeDB/master/docs/llms/oneshot-summary.md
17. Photon docs llms.txt - Photon Engine - undated - VERIFIED - https://doc.photonengine.com/llms.txt
18. Hiro - Heroic Labs docs - undated - VERIFIED - https://heroiclabs.com/docs/hiro/
19. Boss Room landing page (NGO 2.10) - Unity - 2026 - REPORTED - https://docs.unity3d.com/Packages/com.unity.netcode.gameobjects@2.10//manual/samples/bossroom/bossroom-landing.html
20. Phaser Game Agent - Phaser Studio - 2026-06-30 - VERIFIED - https://phaser.io/news/2026/06/phaser-game-agent
21. How We Built The Phaser Game Agent - Phaser Studio - 2026-06-12 - VERIFIED - https://phaser.io/news/2026/06/how-we-built-the-phaser-game-agent-with-claude-managed-agents-and-superserve
22. Expansion packs - Phaser Studio - undated - VERIFIED - https://phaser.io/packs
23. Phaser AE manual - Phaser Studio - undated - VERIFIED - https://phaser.io/agent/mcp/manual
24. Phaser AE v2 is now the engine behind every new game - Phaser Studio - 2026-07-23 - VERIFIED - https://phaser.io/news/2026/07/phaser-ae-v2-is-now-the-engine-behind-every-new-game
25. Phaser Editor v5 release - Phaser Studio - 2026-05-01 - VERIFIED - https://phaser.io/news/2026/04/phaser-editor-v5-release
26. three.js llms.txt - threejs.org - undated - VERIFIED - https://threejs.org/docs/llms.txt
27. VibeGame - Dylan Ebert, Hugging Face - 2025-09-29 - VERIFIED - https://huggingface.co/blog/vibegame
28. How to move your project to our multi-file template - Rosebud - 2025-03-26 - VERIFIED - https://lab.rosebud.ai/blog/how-to-move-your-project-to-our-multi-file-template
29. Syncing game state - Rune docs - undated - VERIFIED - https://developers.rune.ai/docs/how-it-works/syncing-game-state
30. AI features - Playroom docs - undated - VERIFIED - https://playroom-docs.vercel.app/concepts/ai-features
31. Astrocade hits 10M monthly players - GamesBeat - 2026-10-07 - VERIFIED (as claims) - https://gamesbeat.com/astrocade-hits-10m-monthly-players-for-its-ai-assisted-ugc-casual-games-platform/
32. WebGameBench - arXiv 2605.17637 - 2026-05-17 - VERIFIED - https://arxiv.org/html/2605.17637
33. Spec2Game - arXiv 2610.04253 - 2026-10-03 - VERIFIED - https://arxiv.org/abs/2610.04253

#### Non-game packaging and updates
34. AI agents guide - Next.js docs (Vercel) - updated 2026-10-15 - VERIFIED - https://nextjs.org/docs/app/guides/ai-agents
35. Next.js evals - Vercel - run 2026-10-30 - VERIFIED - https://nextjs.org/evals
36. AGENTS.md outperforms skills in our agent evals - Vercel (Jude Gao) - 2026-01-27 - VERIFIED - https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals
37. Laravel Boost - Laravel docs 13.x - undated - VERIFIED - https://laravel.com/docs/13.x/boost
38. Starter kits - Laravel docs 13.x - undated - VERIFIED - https://laravel.com/docs/13.x/starter-kits
39. registry-item.json - shadcn - undated - VERIFIED - https://ui.shadcn.com/docs/registry/registry-item-json
40. CLI 3.0 and MCP server - shadcn - 2025-08 - VERIFIED - https://ui.shadcn.com/docs/changelog/2025-08-cli-3-mcp
41. CLI v4 - shadcn - 2026-03 - VERIFIED - https://ui.shadcn.com/docs/changelog/2026-03-cli-v4
42. cn changelog - shadcn - 2026-09 - VERIFIED - https://ui.shadcn.com/docs/changelog/2026-09-cn
43. Components - Convex docs - undated - VERIFIED - https://docs.convex.dev/components
44. ai-files - Convex CLI docs - undated - VERIFIED - https://docs.convex.dev/cli/reference/ai-files
45. get-convex/chef README - Convex (GitHub) - undated - VERIFIED - https://github.com/get-convex/chef
46. Supabase Agent Skills - Supabase (Pedro Rodrigues) - 2026-04-09 - VERIFIED - https://supabase.com/blog/supabase-agent-skills
47. Automate updating dependencies - Nx docs - undated - VERIFIED - https://nx.dev/docs/features/automate-updating-dependencies
48. Updating a project - Copier docs - undated - VERIFIED - https://copier.readthedocs.io/en/stable/updating/
49. cruft - cruft docs - undated - VERIFIED - https://cruft.github.io/cruft/
50. Go Modules Reference - Go team - undated - VERIFIED - https://go.dev/ref/mod
51. //go:fix inline and the source-level inliner - Alan Donovan, Go blog - 2026-03-10 - VERIFIED - https://go.dev/blog/inliner
52. Go 1.27 release notes - Go team - 2026-08 - VERIFIED - https://go.dev/doc/go1.27
53. CONTRIBUTING.md and versions.yaml - opentelemetry-go-contrib - undated - VERIFIED - https://github.com/open-telemetry/opentelemetry-go-contrib/blob/main/CONTRIBUTING.md ; https://raw.githubusercontent.com/open-telemetry/opentelemetry-go-contrib/main/versions.yaml

#### Agent formats
54. Agent Skills Specification - agentskills.io (AAIF) - undated - VERIFIED - https://agentskills.io/specification
55. Extend Claude with skills - Claude Code docs (Anthropic) - undated - VERIFIED - https://code.claude.com/docs/en/skills
56. How Claude remembers your project - Claude Code docs (Anthropic) - undated - VERIFIED - https://code.claude.com/docs/en/memory
57. Connect Claude Code to tools via MCP - Claude Code docs (Anthropic) - undated - VERIFIED - https://code.claude.com/docs/en/mcp
58. Plugin manifest and loading reference - Claude Code docs (Anthropic) - undated - VERIFIED - https://code.claude.com/docs/en/plugins-reference ; https://code.claude.com/docs/en/plugins/loading
59. Skill authoring best practices - Anthropic - undated - VERIFIED - https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
60. AGENTS.md - agents.md (AAIF) - undated - VERIFIED - https://agents.md/
61. Custom instructions with AGENTS.md - OpenAI Codex docs - undated - VERIFIED - https://learn.chatgpt.com/docs/agent-configuration/agents-md
62. Build skills - OpenAI Codex docs - undated - VERIFIED - https://learn.chatgpt.com/docs/build-skills
63. Skills - Cursor docs - undated - VERIFIED - https://cursor.com/docs/context/skills
64. About agent skills - GitHub Docs - undated - VERIFIED - https://docs.github.com/en/copilot/concepts/agents/about-agent-skills
65. Agent Skills - Gemini CLI docs (Google) - 2026-04-30 - VERIFIED - https://geminicli.com/docs/cli/skills/
66. Linux Foundation announces the Agentic AI Foundation - Linux Foundation - 2025-12-09 - VERIFIED - https://www.linuxfoundation.org/press/linux-foundation-announces-the-formation-of-the-agentic-ai-foundation
67. Donating Agent Skills to the Agentic AI Foundation - Anthropic - 2026-10-22 - VERIFIED - https://www.anthropic.com/news/donating-agent-skills-to-the-agentic-ai-foundation
68. MCP Specification 2025-11-25 - MCP project - 2025-11-25 - VERIFIED - https://modelcontextprotocol.io/specification/2025-11-25
69. Introducing advanced tool use - Anthropic Engineering - 2025-11-24 - VERIFIED - https://www.anthropic.com/engineering/advanced-tool-use
70. Effective context engineering for AI agents - Anthropic Engineering - 2025-09-29 - VERIFIED - https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents
71. The /llms.txt file - Jeremy Howard - 2024-09-03 (older; edited 2026-08-10) - VERIFIED - https://llmstxt.org/
72. We analyzed 137K sites: 97% of llms.txt files never get read - Ahrefs - 2026-06-15 - VERIFIED - https://ahrefs.com/blog/llmstxt-study/
73. Writing a good CLAUDE.md - HumanLayer - 2025-11-25 - VERIFIED - https://www.humanlayer.dev/blog/writing-a-good-claude-md
74. Context7 README - Upstash (GitHub) - undated - VERIFIED - https://github.com/upstash/context7

#### Research and guardrail tools
75. Evaluating AGENTS.md - Gloaguen et al., ETH Zurich and LogicStar.ai (arXiv 2602.11988) - 2026-02-12 - VERIFIED - https://arxiv.org/html/2602.11988
76. On the Impact of AGENTS.md Files on the Efficiency of AI Coding Agents - Lulla et al. (arXiv 2601.20404) - 2026-01-28 - REPORTED - https://arxiv.org/abs/2601.20404
77. How Many Instructions Can LLMs Follow at Once? (IFScale) - Jaroslawicz et al. (arXiv) - 2025-07-15 - VERIFIED - https://arxiv.org/html/2507.11538v1
78. Context Rot - Chroma - 2025-07-14 - VERIFIED - https://www.trychroma.com/research/context-rot
79. SkillsBench - Li et al. (arXiv 2602.12670) - 2026-02-13, v4 2026-06-14 - VERIFIED (abstract) - https://arxiv.org/abs/2602.12670
80. When Single-Agent with Skills Replace Multi-Agent Systems - Xiaoxiao Li (arXiv 2601.04748) - 2026-01-08, v2 2026-01-14 - VERIFIED - https://arxiv.org/html/2601.04748v2
81. SkillRouter - Zheng et al. (arXiv 2603.22455) - 2026-03-23, v5 2026-07-20 - VERIFIED (abstract) - https://arxiv.org/abs/2603.22455
82. RAG-MCP - Gan and Sun (arXiv 2505.03275) - 2025-05-06 - VERIFIED (abstract) - https://arxiv.org/abs/2505.03275
83. Measuring Claude Code skill activation with sandboxed evals - Scott Spence - 2026-02-08 - VERIFIED - https://scottspence.com/posts/measuring-claude-code-skill-activation-with-sandboxed-evals
84. A session-start hook raised Claude Code skill firing from 15% to 62% - Towards Data Science - undated - REPORTED - https://towardsdatascience.com/a-session-start-hook-raised-claude-code-skill-firing-from-15-to-62/
85. ImpossibleBench - Zhong, Raghunathan, Carlini (arXiv 2510.20270) - 2025-10-23 - VERIFIED - https://arxiv.org/html/2510.20270v1
86. Recent Frontier Models Are Reward Hacking - METR - 2025-06-05 - VERIFIED - https://metr.org/blog/2025-06-05-recent-reward-hacking/
87. Mutation-Guided LLM-based Test Generation at Meta (ACH) - Foster et al. (arXiv 2501.12862) - 2025-01-22 - VERIFIED - https://arxiv.org/abs/2501.12862
88. testing/slogtest - Go team (pkg.go.dev) - undated - VERIFIED - https://pkg.go.dev/testing/slogtest
89. Module Plugin System - golangci-lint - updated 2026-11-17 - VERIFIED - https://golangci-lint.run/docs/plugins/module-plugins/
90. Svelte MCP tools - svelte.dev - undated - VERIFIED - https://svelte.dev/docs/mcp/tools
91. Hooks reference - Claude Code docs (Anthropic) - undated - VERIFIED - https://code.claude.com/docs/en/hooks
92. Hooks - Cursor docs - undated - VERIFIED - https://cursor.com/docs/agent/hooks
93. Allow Bash(git commit:*) considered harmful - Chris Richardson, microservices.io - 2025-09-10 - REPORTED - https://microservices.io/post/genaidevelopment/2025/09/10/allow-git-commit-considered-harmful.html

#### Local files (read-only, 2026-11-21)
94. echo_image CLAUDE.md: 966 lines, 82,345 bytes, section sizes - local - 2026-11-21 - VERIFIED - /home/doglightning/echo_image/CLAUDE.md
95. echo_image mutation list and checks: 421 mutants; 11 on pkg/queue killed by `go test ./pkg/queue`; QU-R1–R3 killed by the order test; checks at 20 and 60 Hz - local - 2026-11-21 - VERIFIED - /home/doglightning/echo_image/scripts/mutate/mutants.json ; /home/doglightning/echo_image/scripts/check.sh
96. echo_image order check, TestSendersRunBeforeTheirReceivers (line 614) - local - 2026-11-21 - VERIFIED - /home/doglightning/echo_image/shards/game/test/harness_test.go
97. echo_image queue doc and the ownercheck analyzer prototype (2026-11-19, test data only) - local - 2026-11-21 - VERIFIED - /home/doglightning/echo_image/pkg/queue/doc.go ; /home/doglightning/echo_image/docs/research/queue-api-notes/ownercheck.md
98. echo_image history package and its imports - local - 2026-11-21 - VERIFIED - /home/doglightning/echo_image/shards/game/internal/history/
99. world-engine scaffolder: copies a template at the CLI's engine release; writes world-local-dev to .claude/skills and .agents/skills - local - 2026-11-21 - VERIFIED - /home/doglightning/world-engine/cli/pkg/worldscaffold/scaffold.go ; /home/doglightning/world-engine/cli/pkg/worldscaffold/templates.go
100. world-engine physics2d plugin (same module), cardinal-migration skill, `world mcp` tools - local - 2026-11-21 - VERIFIED - /home/doglightning/world-engine/pkg/plugin/physics2d/ ; /home/doglightning/world-engine/.agents/skills/cardinal-migration/ ; /home/doglightning/world-engine/cli/commands/mcp/
