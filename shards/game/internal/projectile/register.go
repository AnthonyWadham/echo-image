package projectile

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/projectile/component"
)

// Module declares the projectile feature's component, the queue LaunchSystem drains, ShotEnded, and
// its sync event, sent to one player.
func Module() world.ModuleDef {
	return world.Module("projectile",
		world.Component[component.Projectile](),
		world.Queue[component.LaunchIntent](),
		world.Signal[component.ShotEnded](),
		world.Event[ProjectileSync](world.To(func(s ProjectileSync) world.Identity { return s.To })),
	)
}
