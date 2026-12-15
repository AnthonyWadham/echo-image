package echo

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/shards/game/internal/effect/status"
)

// EchoSync is one player's view of the Echoes this tick. Sent every tick and complete: an Echo
// missing from it is dead or hidden. One that died in the tick is in it once more.
type EchoSync struct {
	To     world.Identity // the player it is sent to
	Tick   uint64
	Echoes world.List[EchoState]
}

// EchoState is what an Echo's row in history.TargetSync lacks: whose it is and its health. Its row has
// its owner, team, spot, size, tags and when it died in the tick.
type EchoState struct {
	EntityID uint64
	PlayerID uint32
	Effects  world.List[status.Shown] // its effect kinds from the next tick on, for their visuals
	HP       float64                  // 0 the tick it dies, when it's sent once more
	MaxHP    float64
}
