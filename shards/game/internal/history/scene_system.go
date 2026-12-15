package history

import (
	"github.com/argus-labs/world-engine/world"

	historyplugin "echo_image/pkg/history"
	effectcomp "echo_image/shards/game/internal/effect/component"
	playercomp "echo_image/shards/game/internal/player/component"
)

// SceneSystem (act, after echo.SpawnSystem, before every judge) builds this tick's scene: each
// recorded thing with its tags from its effects, and each client's view from its Body's input queue.
type SceneSystem struct {
	Builder historyplugin.Builder
	Effects world.Read[effectcomp.Effects]
	Queues  world.Read[playercomp.InputQueue]
}

func (s SceneSystem) Run(t world.Tick) {
	tick := uint64(t.Number)
	s.Builder.Build(tick, tagsOf(s.Effects), views(s.Queues, tick))
}
