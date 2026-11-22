package netsync

import "github.com/argus-labs/world-engine/pkg/cardinal"

// Viewer is a player who receives game state each tick. The game finds them.
type Viewer struct {
	Player string          // the SendTo recipient
	Team   uint8           // allies share vision, so lists are built per team
	Entity cardinal.Entity // the entity the player controls
}
