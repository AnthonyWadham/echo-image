package component

import (
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	abilitycomp "echo_image/shards/game/internal/ability/component"
)

// LaunchIntent asks projectile.LaunchSystem to launch a shot of type Shot this tick, from From along
// Dir (a unit vector), for Owner on Team. Launch is its place among its cast's launches. A sender
// sends it to projectile's queue with world.Push. It lives in this leaf so a sender doesn't import
// projectile's systems.
type LaunchIntent struct {
	Shot   string // a key of projectile.ProjectileTuning.Shots
	Cause  abilitycomp.Cause
	Launch uint32
	Owner  world.Entity
	Team   uint8
	From   physics2d.Vec2
	Dir    physics2d.Vec2
}
