package player

import (
	"cmp"
	"slices"

	"github.com/argus-labs/world-engine/world"

	combatcomp "echo_image/shards/game/internal/combat/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/effect/status"
)

// BodyEliminationSystem (act, after damage resolves, before effects) puts a Body that went down out for
// the round: it gets the death effect (MovementTuning.DeathEffect, "out"), which the cast gate and the
// default shot rules read. Bodies are the only Downable things. O(D log D) for D downs.
type BodyEliminationSystem struct {
	Tuning  MovementTuning
	Downed  world.Recv[combatcomp.Downed]
	Effects world.Push[effectcomp.EffectIntent]
}

func (s BodyEliminationSystem) Run(world.Tick) {
	byTarget := func(a, b combatcomp.Downed) int { return cmp.Compare(a.Target, b.Target) }
	for _, d := range slices.SortedFunc(s.Downed.All(), byTarget) {
		s.Effects.Push(effectcomp.EffectIntent{
			Target: uint64(d.Target), Kind: s.Tuning.DeathEffect, Ticks: status.Forever, Source: uint64(d.Target),
		})
	}
}
