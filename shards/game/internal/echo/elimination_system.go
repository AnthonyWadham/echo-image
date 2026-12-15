package echo

import (
	"cmp"
	"slices"

	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/team"
	combatcomp "echo_image/shards/game/internal/combat/component"
	"echo_image/shards/game/internal/echo/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/effect/status"
)

// EchoEliminationSystem (act, after damage resolves, before effects) puts the player whose Echo died
// out for the round (GDD §8): their Body gets the death effect (EchoTuning.DeathEffect, "out"), which
// the cast gate and the default shot rules read. Rounds will clear it. O(D log D) for D deaths.
type EchoEliminationSystem struct {
	Tuning  EchoTuning
	Died    world.Recv[combatcomp.Died]
	Echoes  world.Read[component.Echo]
	Owners  world.Read[team.Owner]
	Effects world.Push[effectcomp.EffectIntent]
}

func (s EchoEliminationSystem) Run(world.Tick) {
	byTarget := func(a, b combatcomp.Died) int { return cmp.Compare(a.Target, b.Target) }
	for _, d := range slices.SortedFunc(s.Died.All(), byTarget) {
		owner, ok := s.Owners.Get(d.Target)
		if !ok || !s.Echoes.Has(d.Target) {
			continue
		}
		s.Effects.Push(effectcomp.EffectIntent{
			Target: uint64(owner.Entity), Kind: s.Tuning.DeathEffect, Ticks: status.Forever,
			Source: uint64(d.Target),
		})
	}
}
