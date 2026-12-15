package player

import (
	"cmp"
	"slices"

	"github.com/argus-labs/world-engine/pkg/cardinal"

	"echo_image/pkg/queue"
	combatcomp "echo_image/shards/game/internal/combat/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/effect/status"
)

// EliminationSystem (Update, after damage resolves, before effects) puts a Body that went down out for
// the round: it gets the death effect (MovementTuning.DeathEffect, "out"), which the cast gate and the
// default shot rules read. Bodies are the only Downable things. O(D log D) for D downs.
type EliminationSystem struct {
	Tuning MovementTuning
}

func (s *EliminationSystem) Run(w *cardinal.World) {
	byTarget := func(a, b combatcomp.Downed) int { return cmp.Compare(a.Target, b.Target) }
	for _, d := range slices.SortedFunc(w.SystemEvents[combatcomp.Downed](), byTarget) {
		queue.Send(w, effectcomp.EffectIntent{
			Target: uint64(d.Target), Kind: s.Tuning.DeathEffect, Ticks: status.Forever, Source: uint64(d.Target),
		})
	}
}
