package combat

import (
	"cmp"
	"log/slog"
	"maps"
	"slices"

	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/combat/component"
)

// DamageResolveSystem (act, after every DamageIntent and HealIntent sender) is the only writer of
// HP; Health is otherwise only given (a claimed Body's) and moved (to its Echo). It drains both queues. For each target it takes the tick's damage and heals, and writes HP
// once: never above MaxHP, and at 0 or below the target dies: HP 0 and a component.Died, timed by the
// hit that took it there. A Downable target goes down instead (component.Downed) and takes nothing
// more. Overkill counts, so a small heal can't save a target from a much bigger hit.
// Hits count in the order they land, ties in sorted order, since the order they were sent in can
// change after a restore. O(I log I) for I intents.
type DamageResolveSystem struct {
	Damage    world.Drain[component.DamageIntent]
	Heals     world.Drain[component.HealIntent]
	Health    world.Write[component.Health]
	Downables world.Read[component.Downable]
	Downed    world.Send[component.Downed]
	Died      world.Send[component.Died]
	Log       world.Log
}

func (s DamageResolveSystem) Run(world.Tick) {
	type change struct {
		hits []component.DamageIntent // in the order they land
		heal float64
	}
	changes := map[world.Entity]change{}
	for _, in := range slices.SortedFunc(s.Damage.All(), compareDamage) {
		c := changes[in.Target]
		c.hits = append(c.hits, in)
		changes[in.Target] = c
	}
	for _, in := range slices.SortedFunc(s.Heals.All(), compareHeal) {
		c := changes[in.Target]
		c.heal += in.Amount
		changes[in.Target] = c
	}
	for _, id := range slices.Sorted(maps.Keys(changes)) {
		h, ok := s.Health.Get(id)
		if !ok {
			continue // target despawned this tick, or has no Health — nothing to apply
		}
		c := changes[id]
		if h.HP <= 0 {
			continue // at 0 HP: nothing more lands
		}
		// It died when the first hit that left it at 0 or below landed, or at the tick's end with none.
		hp, timed, until := h.HP+c.heal, false, 1.0
		for _, hit := range c.hits {
			// Debug, not Info: this is the combat hot path (one line per damage event per tick). The
			// client-facing signal for a hit belongs in a sync event, not the server log.
			s.Log.Debug("damage applied", slog.Uint64("target", uint64(hit.Target)),
				slog.Uint64("credit", uint64(hit.Credit)), slog.Float64("amount", hit.Amount))
			hp -= hit.Amount
			if hp <= 0 && !timed {
				timed, until = true, hit.Until
			}
		}
		if hp <= 0 {
			s.Health.Set(id, component.Health{MaxHP: h.MaxHP})
			if s.Downables.Has(id) {
				s.Downed.Send(component.Downed{Target: id})
			} else {
				s.Died.Send(component.Died{Target: id, Until: until})
			}
			continue
		}
		s.Health.Set(id, component.Health{HP: min(hp, h.MaxHP), MaxHP: h.MaxHP})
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
