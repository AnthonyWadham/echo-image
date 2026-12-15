package ability

import "github.com/argus-labs/world-engine/world"

// AbilitySync is one player's view of their team's kits this tick. Enemy kits are never sent, so an
// enemy can't time your next cast. Sent every tick and complete.
type AbilitySync struct {
	To        world.Identity // the player it is sent to
	Tick      uint64
	Abilities world.List[AbilityState]
}

// AbilityState is one ability in an allied Body's kit. It can be cast from ReadyTick on.
type AbilityState struct {
	Body      uint64 // the Body's EntityID
	Slot      uint32 // input button Slot casts it
	Ability   string // ability ID
	ReadyTick uint64
}
