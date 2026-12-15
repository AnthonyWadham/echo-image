// Package physics configures World's physics module for the game and holds the body helpers that
// gameplay packages build on.
//
// A shape's Box2D category bits are its kind (interact.Kind), never its team. A shape's CategoryBits
// says "what I am", MaskBits says "what I collide with"; two shapes interact only if each one's
// category is in the other's mask (the cheapest place to stop pairs you'd otherwise classify and
// discard). Friend/foe is decided from Owner and Team components in gameplay code, NOT baked into
// these bits (see CLAUDE.md → Collision filtering & teams).
//
// A map shape's category is its map kind (wall, bounds) and its mask is all bits, so each query's mask
// decides what stops it.
package physics

import (
	"fmt"
	"math"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	"echo_image/pkg/timestep"
)

// ServerTickRateHz is the fixed simulation rate of the world and so of the physics step. It is
// timestep.Rate, which the client predictor shares.
const ServerTickRateHz = timestep.Rate

// SecondsPerTick is dt — the wall-clock duration of one tick (1 / ServerTickRateHz). Scale per-second
// rates by this to stay tick-rate independent; never hardcode 0.05 (see CLAUDE.md → Tick-rate
// independence).
const SecondsPerTick = timestep.Seconds

// Module returns the physics module, its step in stage. Every body is manual, so the step moves nothing:
// it keeps the Box2D world that queries (physics2d.Query) see in step with the tables.
//
// Gravity is zero for a top-down game (physics is used for collision on the ground plane, not falling).
func Module(stage world.StageName) world.ModuleDef {
	return physics2d.Module(physics2d.Config{Stage: stage})
}

// NewBody2D returns a PhysicsBody2D with the module's Box2D defaults (Active, Awake and SleepingAllowed
// true; GravityScale 1), except that a Manual body never sleeps, and the given collider shapes. Set
// fields like Bullet or FixedRotation on the result before writing it to a table.
//
// Box2D never moves a Manual body, so its sleep saves nothing. A rebuild of the Box2D world (each
// snapshot, abort and reset) restarts Box2D's wait for sleep, so a body that sleeps leaves a rebuilt
// world's state unlike one never rebuilt.
func NewBody2D(bodyType physics2d.BodyType, shapes ...physics2d.ColliderShape) physics2d.PhysicsBody2D {
	b := physics2d.NewPhysicsBody2D(bodyType, shapes...)
	b.SleepingAllowed = bodyType != physics2d.BodyTypeManual
	return b
}

// WorldPoint returns a shape's local offset in world space, at pose.
func WorldPoint(pose physics2d.Transform2D, local physics2d.Vec2) physics2d.Vec2 {
	c, s := math.Cos(pose.Rotation), math.Sin(pose.Rotation)
	return physics2d.Vec2{X: pose.Position.X + c*local.X - s*local.Y, Y: pose.Position.Y + s*local.X + c*local.Y}
}

// CircleTouches reports whether the circle of radius at center touches shape, on a body at pose, by
// Box2D's own overlap test: their distance with radii is within a tenth of LinearSlop, as
// box2d.World.OverlapShape decides. It is the exact test after a query's box found the shape. shape must
// be a circle, which every shape Echo gives the physics world is.
func CircleTouches(center physics2d.Vec2, radius float64, pose physics2d.Transform2D, shape physics2d.ColliderShape) bool {
	if shape.ShapeType != physics2d.ShapeTypeCircle {
		panic(fmt.Sprintf("physics: CircleTouches on shape type %d, not a circle", shape.ShapeType))
	}

	input := box2d.DistanceInput{
		ProxyA:     box2d.MakeProxy([]box2d.Vec2{box2d.Vec2(center)}, 1, radius),
		ProxyB:     box2d.MakeProxy([]box2d.Vec2{box2d.Vec2(shape.LocalOffset)}, 1, shape.Radius),
		TransformA: box2d.TransformIdentity,
		TransformB: box2d.Transform{P: box2d.Vec2(pose.Position), Q: box2d.MakeRot(pose.Rotation)},
		UseRadii:   true,
	}

	var cache box2d.SimplexCache

	return box2d.ShapeDistance(&input, &cache, nil).Distance <= 0.1*box2d.LinearSlop
}
