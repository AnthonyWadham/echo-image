package combat

import (
	"cmp"
	"log/slog"
	"slices"

	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/combat/component"
)

// DeathSystem (publish, after the syncs) removes what died this tick. The syncs ran first, so each sent
// it once more, alive until it died. O(D log D) for D deaths.
type DeathSystem struct {
	Died     world.Recv[component.Died]
	Entities world.Entities
	Log      world.Log
}

func (s DeathSystem) Run(world.Tick) {
	byTarget := func(a, b component.Died) int { return cmp.Compare(a.Target, b.Target) }
	for _, d := range slices.SortedFunc(s.Died.All(), byTarget) {
		// The physics step removes its Box2D body on the next tick.
		s.Entities.Destroy(d.Target)
		s.Log.Debug("entity died", slog.Uint64("target", uint64(d.Target)))
	}
}
