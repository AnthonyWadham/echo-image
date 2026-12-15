package component

import "github.com/argus-labs/world-engine/world"

// Downed is emitted the tick a Downable target's HP reaches 0. It stays, at 0 HP, and takes no more
// damage or healing. Its feature says what being down means.
type Downed struct {
	Target world.Entity
}
