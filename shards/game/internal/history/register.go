package history

import (
	"github.com/argus-labs/world-engine/pkg/cardinal"

	core "echo_image/pkg/history"
)

// RegisterTypes registers the history plugin's types with the world.
func RegisterTypes(w *cardinal.World) {
	core.RegisterTypes(w)
}
