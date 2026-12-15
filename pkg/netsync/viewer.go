package netsync

import "github.com/argus-labs/world-engine/world"

// Viewer is a player who receives game state each tick. The game finds them.
type Viewer struct {
	Player world.Identity // the recipient of the sync events
	Team   uint8          // allies share vision, so lists are built per team
	Entity world.Entity   // the entity the player controls
}
