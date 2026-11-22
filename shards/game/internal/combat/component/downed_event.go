package component

import "github.com/argus-labs/world-engine/pkg/cardinal"

// Downed is emitted the tick a Downable target's HP reaches 0. It stays, at 0 HP, and takes no more
// damage or healing. Its feature says what being down means.
type Downed struct {
	Target cardinal.EntityID
}

// Name is the system-event name.
func (Downed) Name() string { return "downed" }
