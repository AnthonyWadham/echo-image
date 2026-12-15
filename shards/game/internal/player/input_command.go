package player

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/player/component"
)

// Input carries a client's unacked input frames, newest last. Clients send one per tick, so a late
// or lost message is covered by the next. Session is random per client run. Routed to the sender's
// Body by the authenticated player ID on the command.
type Input struct {
	Session uint32
	Frames  world.List[component.InputFrame]
}
