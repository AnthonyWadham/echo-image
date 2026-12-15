package area

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/area/component"
)

// Module declares the area feature's component.
func Module() world.ModuleDef {
	return world.Module("area", world.Component[component.Area]())
}
