package player

import (
	"log/slog"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	"echo_image/pkg/levelstate"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/physics"
	"echo_image/shards/game/internal/player/component"
	"echo_image/shards/game/internal/player/motion"
)

// MovementSystem (move, after InputSystem and the casts and before the physics step, so a frame moves
// the Body the same tick it is acked) moves each Body one tick with motion.Step, the code the client
// predictor runs too: Box2D's geometric mover through the live map's world, where the map kinds in its
// mask stop it and it slides along them, while other Bodies don't block it. Effects feed it and never
// move a Body. It is the only writer of a Body's Transform2D and Velocity2D. O(B).
type MovementSystem struct {
	Tuning MovementTuning
	Levels levelstate.Live

	Queues     world.Read[component.InputQueue]
	Speeds     world.Read[component.MoveSpeed]
	Bodies     world.Read[physics2d.PhysicsBody2D]
	Effects    world.Read[effectcomp.Effects]
	Transforms world.Write[physics2d.Transform2D]
	Velocities world.Write[physics2d.Velocity2D]
	Log        world.Log
}

func (s MovementSystem) Run(t world.Tick) {
	shapes := s.Levels.Shapes()
	timeout := s.Tuning.TimeoutTicks()
	tick := uint64(t.Number)
	for body, q := range s.Queues.All() {
		pose, ok := s.Transforms.Get(body)
		speed, sped := s.Speeds.Get(body)
		fx, affected := s.Effects.Get(body)
		shape, shaped := s.Bodies.Get(body)
		if !ok || !sped || !affected || !shaped || !s.Velocities.Has(body) {
			continue
		}
		center, v, stuck := motion.Step(shapes, motion.Body{
			Center: box2d.Vec2(pose.Position),
			Radius: radius(shape),
			Move:   move(q, tick, timeout),
			Speed:  speed.Value,
		}, fx.Status(tick), physics.SecondsPerTick)
		if stuck {
			s.Log.Error("a Body inside a wall found nowhere to land", slog.Uint64("body", uint64(body)),
				slog.Float64("x", pose.Position.X), slog.Float64("y", pose.Position.Y))
		}
		pose.Position = physics2d.Vec2(center)
		s.Transforms.Set(body, pose)
		s.Velocities.Set(body, physics2d.Velocity2D{Linear: physics2d.Vec2(v)})
	}
}

// move is a Body's input direction this tick. With no frame this tick it keeps the last one, until the
// input timeout.
func move(q component.InputQueue, tick, timeout uint64) box2d.Vec2 {
	if _, ok := q.Queue().Applied(tick); !ok && tick > q.LastTick+timeout {
		return box2d.Vec2{} // the client went silent
	}
	x, y := q.Last.Move()
	return box2d.Vec2{X: x, Y: y}
}
