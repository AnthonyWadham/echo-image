package combat

import (
	"cmp"
	"maps"
	"slices"

	"github.com/argus-labs/world-engine/pkg/cardinal"

	"echo_image/pkg/queue"
	"echo_image/shards/game/internal/combat/component"
)

// Damageable is the search row for entities that carry Health. DamageResolveSystem uses it to look a
// damage target up by ID; any archetype containing Health matches, regardless of what else the entity
// has (physics body, AI, etc.). It's a query projection over the Health component, so it lives with
// the system that queries it, not in the component leaf.
type Damageable struct {
	Health component.Health
}

// DamageResolveSystem (Update, after every DamageIntent and HealIntent sender) is the only writer of
// HP; Health is otherwise only given (a claimed Body's) and moved (to its Echo). It drains both queues. For each target it takes the tick's damage and heals, and writes HP
// once: never above MaxHP, and at 0 or below the target dies: HP 0 and a component.Died, timed by the
// hit that took it there. A Downable target goes down instead (component.Downed) and takes nothing
// more. Overkill counts, so a small heal can't save a target from a much bigger hit.
// Hits count in the order they land, ties in sorted order, since the order they were sent in can
// change after a restore. O(I log I) for I intents.
type DamageResolveSystem struct{}

func (s *DamageResolveSystem) Run(w *cardinal.World) {
	type change struct {
		hits []component.DamageIntent // in the order they land
		heal float64
	}
	changes := map[cardinal.EntityID]change{}
	for _, in := range queue.Drain(w, compareDamage) {
		c := changes[in.Target]
		c.hits = append(c.hits, in)
		changes[in.Target] = c
	}
	for _, in := range queue.Drain(w, compareHeal) {
		c := changes[in.Target]
		c.heal += in.Amount
		changes[in.Target] = c
	}
	targets := w.Contains[Damageable]()
	for _, id := range slices.Sorted(maps.Keys(changes)) {
		target, err := targets.GetByID(id)
		if err != nil {
			continue // target despawned this tick, or has no Health — nothing to apply
		}
		c, h := changes[id], target.Get[component.Health]()
		if h.HP <= 0 {
			continue // at 0 HP: nothing more lands
		}
		// It died when the first hit that left it at 0 or below landed, or at the tick's end with none.
		hp, timed, until := h.HP+c.heal, false, 1.0
		for _, hit := range c.hits {
			// Debug, not Info: this is the combat hot path (one line per damage event per tick). The
			// client-facing signal for a hit belongs in an event sent with SendTo, not the server log.
			w.Logger().Debug().
				Uint32("target", uint32(hit.Target)).
				Uint32("credit", uint32(hit.Credit)).
				Float64("amount", hit.Amount).
				Msg("damage applied")
			hp -= hit.Amount
			if hp <= 0 && !timed {
				timed, until = true, hit.Until
			}
		}
		if hp <= 0 {
			target.Set(component.Health{MaxHP: h.MaxHP})
			if target.Has[component.Downable]() {
				w.EmitSystemEvent(component.Downed{Target: id})
			} else {
				w.EmitSystemEvent(component.Died{Target: id, Until: until})
			}
			continue
		}
		target.Set(component.Health{HP: min(hp, h.MaxHP), MaxHP: h.MaxHP})
	}
}

func compareDamage(a, b component.DamageIntent) int {
	return cmp.Or(cmp.Compare(a.Target, b.Target), cmp.Compare(a.Until, b.Until), cmp.Compare(a.Credit, b.Credit),
		a.Cause.Compare(b.Cause), cmp.Compare(a.Amount, b.Amount))
}

func compareHeal(a, b component.HealIntent) int {
	return cmp.Or(cmp.Compare(a.Target, b.Target), cmp.Compare(a.Credit, b.Credit), a.Cause.Compare(b.Cause),
		cmp.Compare(a.Amount, b.Amount))
}
