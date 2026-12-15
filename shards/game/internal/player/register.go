package player

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/player/component"
)

// Module declares the player feature's components, command, signal and event.
func Module() world.ModuleDef {
	return world.Module("player",
		world.Component[component.Player](),
		world.Component[component.Champion](),
		world.Component[component.InputQueue](),
		world.Component[component.MoveSpeed](),
		world.Command[Input](),
		world.Signal[component.BodyClaimed](),
		world.Event[BodySync](world.To(func(s BodySync) world.Identity { return s.To })),
	)
}
