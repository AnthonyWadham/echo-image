package history

import (
	"github.com/argus-labs/world-engine/pkg/cardinal"

	historyplugin "echo_image/pkg/history"
	combatcomp "echo_image/shards/game/internal/combat/component"
)

// RecordWithDeathsSystem (PostUpdate, first, so after every writer) is the plugin's RecordSystem,
// told this tick's deaths, so a thing's last row ends where it died in the tick.
type RecordWithDeathsSystem struct {
	Plugin historyplugin.RecordSystem
}

func (s *RecordWithDeathsSystem) Run(w *cardinal.World) {
	s.Plugin.Record(w, func(yield func(cardinal.EntityID, float64) bool) {
		for d := range w.SystemEvents[combatcomp.Died]() {
			if !yield(d.Target, d.Until) {
				return
			}
		}
	})
}
