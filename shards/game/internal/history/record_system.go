package history

import (
	"github.com/argus-labs/world-engine/world"

	historyplugin "echo_image/pkg/history"
	combatcomp "echo_image/shards/game/internal/combat/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
)

// RecordSystem (publish, first, so after every writer) records this tick's rows, told this tick's
// deaths, so a thing's last row ends where it died in the tick.
type RecordSystem struct {
	Recorder historyplugin.Recorder
	Effects  world.Read[effectcomp.Effects]
	Died     world.Recv[combatcomp.Died]
}

func (s RecordSystem) Run(t world.Tick) {
	s.Recorder.Record(uint64(t.Number), tagsOf(s.Effects), func(yield func(world.Entity, float64) bool) {
		for d := range s.Died.All() {
			if !yield(d.Target, d.Until) {
				return
			}
		}
	})
}
