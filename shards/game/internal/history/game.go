package history

import (
	"iter"

	"github.com/argus-labs/world-engine/pkg/cardinal"

	historyplugin "echo_image/pkg/history"
	"echo_image/pkg/ref"
	effectcomp "echo_image/shards/game/internal/effect/component"
	playercomp "echo_image/shards/game/internal/player/component"
	"echo_image/shards/game/internal/viewer"
)

// Game is Echo's answers to the history plugin: tags from effects, each client's view from its Body's
// input queue, and Echo's viewers.
func Game() historyplugin.Game {
	return historyplugin.Game{Tags: tags, Views: views, Viewers: viewer.All}
}

func tags(e cardinal.Entity, tick uint64) uint64 { return uint64(effectcomp.TagsOf(e, tick)) }

// clientRow is a Body a client plays.
type clientRow struct {
	Spawn ref.Spawn
	Input playercomp.InputQueue
}

func views(w *cardinal.World, tick uint64) iter.Seq2[cardinal.Entity, float64] {
	return func(yield func(cardinal.Entity, float64) bool) {
		for e := range w.Contains[clientRow]().Iter() {
			if view, ok := e.Get[playercomp.InputQueue]().View(tick); ok {
				if !yield(e, view) {
					return
				}
			}
		}
	}
}
