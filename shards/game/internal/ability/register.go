package ability

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/ability/component"
)

// Module declares the ability feature's component, AbilityCast, and its sync event, sent to one
// player.
func Module() world.ModuleDef {
	return world.Module("ability",
		world.Component[component.Abilities](),
		world.Signal[component.AbilityCast](),
		world.Event[AbilitySync](world.To(func(s AbilitySync) world.Identity { return s.To })),
	)
}
