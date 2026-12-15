package history

import (
	"iter"

	"github.com/argus-labs/world-engine/world"

	historyplugin "echo_image/pkg/history"
	effectcomp "echo_image/shards/game/internal/effect/component"
	playercomp "echo_image/shards/game/internal/player/component"
)

// tagsOf is Echo's tags for the history plugin: a thing's effects' tags at a tick.
func tagsOf(effects world.Read[effectcomp.Effects]) historyplugin.Tags {
	return func(e world.Entity, tick uint64) uint64 { return uint64(effectcomp.TagsOf(effects, e, tick)) }
}

// views is each client's view at tick: the view its Body's input queue says its screen showed.
func views(queues world.Read[playercomp.InputQueue], tick uint64) iter.Seq2[world.Entity, float64] {
	return func(yield func(world.Entity, float64) bool) {
		for e, q := range queues.All() {
			if view, ok := q.Queue().View(tick); ok {
				if !yield(e, view) {
					return
				}
			}
		}
	}
}
