package combat

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/combat/component"
)

// Module declares the combat feature's components, the queues DamageResolveSystem drains, Died and
// Downed.
func Module() world.ModuleDef {
	return world.Module("combat",
		world.Component[component.Health](),
		world.Component[component.Downable](),
		world.Queue[component.DamageIntent](),
		world.Queue[component.HealIntent](),
		world.Signal[component.Died](),
		world.Signal[component.Downed](),
	)
}
