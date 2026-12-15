package component

import "github.com/argus-labs/world-engine/world"

// BodyClaimed is the signal sent the one tick a player first claims a Body (see player.InputSystem).
// Features set the Body up from it: echo spawns its Echo, ability equips its kit. It lives in this leaf
// so they don't import player's systems.
type BodyClaimed struct {
	Body world.Entity
}
