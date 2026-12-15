package effect

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/effect/component"
)

// Module declares the effect feature's component and the queue ResolveSystem drains.
func Module() world.ModuleDef {
	return world.Module("effect",
		world.Component[component.Effects](),
		world.Queue[component.EffectIntent](),
	)
}
