---
paths:
  - "shards/game/internal/**"
---

# Owner queues (`world.Queue`)

- **An intent goes to its owner's queue.** A request to change state another feature owns (damage, a
  heal, an effect, a launch) is a `world.Queue[T]` in the owner's module (`shard/types.go`), with `T`
  in its `component` leaf. Any system pushes through a `world.Push[T]` field; the owner's one system
  holds the `world.Drain[T]`. World refuses a queue with a second drainer or none.
- **A queue, not a signal.** A queue has one reader, a snapshot keeps it, and an item pushed after the
  drainer ran waits for the next tick instead of being lost. A signal (`world.Signal[T]`) is news any
  number of systems react to within the tick (`Died`, `AbilityCast`).
- **The drainer takes everything and sorts it by the owner's compare** before it acts
  (`slices.SortedFunc(s.Damage.All(), compareDamage)`), never by push order. Why, and which readers
  may skip the sort: `registration-order.md`.
- **No loop guard yet.** Nothing in echo that triggers on a hit or a death can trigger again. Add a
  guard with the first mechanic that can loop, as a rule on that mechanic (`docs/backlog.md`).
- **No delayed intents.** World's queues have no due tick, and nothing in echo needs one. The first
  mechanic that acts on a later tick designs it then.
