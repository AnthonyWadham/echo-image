---
paths:
  - "shards/game/shard/**"
---

# System order (`shard.Modules`)

- **World runs systems by stage, then module, then list order.** `shard.Stages` is `move`, `act`,
  `publish`. `shard.Modules` lists the modules: levelstate, then each feature's types, then the game's
  systems in one `game` module, then physics. `go tool world schedule` prints the order a build runs.
- **The map module (`levelstate.Module`) comes first,** so its system runs at Init and first in `move`:
  the map the state names is live before any system reads it (`TestMapIsLiveFirstInTheTick`).
- **Physics comes last, with its step in `move`,** after every mover, so its Box2D world holds this
  tick's poses before `act` queries it.
- **A signal reaches only the systems after its sender,** within the tick: list the sender first.
  `player.InputSystem` (sends `BodyClaimed`) before `echo.SpawnSystem`, `ability.CastSystem` (sends
  `AbilityCast`) before `ability.CastHookSystem`, and `combat.DamageResolveSystem` (sends `Died` and
  `Downed`) before `player.BodyEliminationSystem` and `echo.EchoEliminationSystem`.
- **A queue's pushers come before its drainer,** so an intent applies the tick it's pushed; one pushed
  after the drainer waits a tick. `ability.CastHookSystem` (pushes `LaunchIntent`) before
  `projectile.LaunchSystem`; every `DamageIntent` and `HealIntent` pusher (`projectile.FlightSystem`,
  `area.AreaSystem`) before `combat.DamageResolveSystem`; every `EffectIntent` pusher
  (`ability.CastHookSystem`, the elimination systems) before `effect.ResolveSystem`.
- **`TestSendersRunBeforeTheirReceivers` checks both orders** from the world's `Schedule()`: each
  type's last sender or pusher runs before its first receiver or drainer. World itself refuses a
  queue with no drainer or two.
- **Every receiver sorts what it gets by a full key before it acts.** World's order (senders in
  schedule order, then send order) is deterministic, but the sort keeps a receiver's result the same
  when a sender moves or a new one joins. `LaunchSystem`'s sort fixes which entity IDs new shots get.
  A signal's reader may skip it only if each signal touches its own entity and what it pushes is
  sorted by the drainer (`echo.SpawnSystem`, `ability.CastHookSystem`).
- **`move` is the predictor's step:** `player.InputSystem`, `ability.CastSystem`,
  `player.MovementSystem`, `echo.ReplaySystem`, then the physics step. Movement moves each Body by the
  frame Input just applied, so a frame moves the Body the tick its `InputAck` is sent
  (`TestFrameMovesBodySameTickAsAck`). The predictor steps in the same order: input, cast gate, move,
  then the hooks and shots from where the Body moved. Effects a cast starts apply from the next tick.
- **`echo.ReplaySystem` runs after movement and before the physics step,** so Box2D holds this tick's
  Echo poses when shots and areas query it (`TestShotMeetsEchoWhereItIsNow`). An Echo spawned this
  tick joins Box2D next tick.
- **`history.SceneSystem` runs in `act` after `echo.SpawnSystem`, before `ability.CastHookSystem`,** so
  a just-spawned Echo is in this tick's scene (`TestShotMeetsAnEchoTheTickItSpawns`) and every judge
  after it reads one scene. Nothing between them moves a recorded thing. The scene is a World
  resource (`world.Res[*historyplugin.Scene]`), derived and never saved.
- **Hooks, shots and areas follow:** `ability.CastHookSystem` → `projectile.LaunchSystem` →
  `projectile.FlightSystem` → `area.AreaSystem`. A Body can cast the tick it is claimed (its
  constructor gives it Abilities), and a shot launched this tick moves this tick, its path starting at
  the shooter.
- **`effect.ResolveSystem` runs last in `act`.** What it adds applies from the next tick, and it drops
  what is over by then, so a whole tick reads one status.
- **`act` writes the tick; `publish` reads it.** A new writer goes in `act`; a new recorder or sync
  goes in `publish`, which `TestReadersRunInPublish` checks. Signals (`Died`) still show there.
- **`history.RecordSystem` runs first in `publish`.** Each Body's and Echo's row is exactly what this
  tick's syncs show of it, its tags read for the next tick and its `Until` from its `Died`, so a
  predicted shot meets what its client drew. Judges run in `act`, before it, so a view can use rows up
  to the tick before (`TestHistoryIsWhatSyncsShow`).
- **Sync systems come next** (`player`, `echo`, `ability`, `projectile`, then `history.TargetSyncSystem`),
  so each sends the tick's final state. **`combat.DeathSystem` runs last**, the one `publish` system
  that changes the world: it removes what died this tick, once each sync has sent it.
