package combat

import (
	"github.com/argus-labs/world-engine/pkg/cardinal"

	"echo_image/pkg/queue"
	"echo_image/shards/game/internal/combat/component"
)

// RegisterTypes registers the combat feature's components, the queues it drains, Died and Downed.
func RegisterTypes(w *cardinal.World) {
	w.RegisterComponent[component.Health]()
	w.RegisterComponent[component.Downable]()
	queue.Declare[component.DamageIntent](w)
	queue.Declare[component.HealIntent](w)
	w.RegisterSystemEvent[component.Died]()
	w.RegisterSystemEvent[component.Downed]()
}
