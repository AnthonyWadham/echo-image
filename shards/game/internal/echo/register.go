package echo

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/echo/component"
)

// Module declares the echo feature's components and its sync event, sent to one player.
func Module() world.ModuleDef {
	return world.Module("echo",
		world.Component[component.Echo](),
		world.Component[component.PathHistory](),
		world.Event[EchoSync](world.To(func(s EchoSync) world.Identity { return s.To })),
	)
}
