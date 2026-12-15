package projectile

import (
	"log/slog"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	historyplugin "echo_image/pkg/history"
	"echo_image/pkg/history/past"
	"echo_image/pkg/levelstate"
	"echo_image/pkg/team"
	combatcomp "echo_image/shards/game/internal/combat/component"
	"echo_image/shards/game/internal/physics"
	"echo_image/shards/game/internal/projectile/component"
	"echo_image/shards/game/internal/projectile/flight"
)

// FlightSystem (act, after LaunchSystem, before combat.DamageResolveSystem) moves every shot one
// tick along its path with flight.Fly, the code the client predictor flies its own shots with, and
// resolves the first thing on it that the shot doesn't pass. Rules decide what a shot does on meeting
// each thing: the shot type's own, then the defaults (GDD §7). It passes the thing or stops there, and
// a payload rule gives the thing its damage as a DamageIntent. Every end, its range included, is a
// component.ShotEnded: where, when in the tick and on what. A shot launched this tick moves this tick,
// so its path starts at the shooter.
//
// A shot meets the live map now, and each recorded thing as its actor saw it: a predicted shot at its
// caster's view, while that caster is still the one its Cause names, any other as screens draw this
// tick, as the client's predictor does. O(P·(log N + K log K + K·R)) for P shots, N shapes, K things, R
// rules.
type FlightSystem struct {
	Tuning      ProjectileTuning
	Scene       world.Res[*historyplugin.Scene] // this tick's recorded things, as history.SceneSystem built it
	Levels      levelstate.Live
	Entities    world.Entities
	Projectiles world.Write[component.Projectile]
	Transforms  world.Write[physics2d.Transform2D]
	Sides       team.Sides
	Damage      world.Push[combatcomp.DamageIntent]
	Ended       world.Send[component.ShotEnded]
	Log         world.Log
}

func (s FlightSystem) Run(world.Tick) {
	var shots []world.Entity
	for e := range s.Projectiles.All() {
		if s.Transforms.Has(e) && s.Sides.Teams.Has(e) && s.Sides.Owners.Has(e) {
			shots = append(shots, e)
		}
	}
	if len(shots) == 0 {
		return
	}
	engine, scene := s.Levels.Engine(), s.Scene.Get().Past()
	// Resolved after the search finished, since a resolved shot is destroyed.
	for _, shot := range shots {
		s.fly(engine, scene, shot)
	}
}

func (s FlightSystem) fly(engine *box2d.World, scene *past.Scene, shot world.Entity) {
	p, _ := s.Projectiles.Get(shot)
	def, ok := s.Tuning.Shots[p.Type]
	if !ok {
		s.Log.Error("removed a shot of unknown type", slog.String("type", p.Type))
		s.Entities.Destroy(shot)
		return
	}
	pose, _ := s.Transforms.Get(shot)
	f := flight.Flight{
		Pos:       box2d.Vec2(pose.Position),
		Velocity:  box2d.Vec2(p.Velocity),
		Radius:    p.Radius,
		Remaining: p.Remaining,
	}
	side := s.Sides.Of(shot)
	a, ok := scene.Client(uint64(p.Cause.Caster), side)
	if !p.Predicted || !ok {
		a = scene.Present(side)
	}
	next, end, over := s.Tuning.Fly(engine, def, f, a, scene, physics.SecondsPerTick)
	if !over {
		p.Remaining, p.Prev = next.Remaining, physics2d.Vec2(f.Pos)
		s.Projectiles.Set(shot, p)
		s.Transforms.Set(shot, physics2d.Transform2D{Position: physics2d.Vec2(next.Pos)})
		return
	}
	if end.Hit.Meet.Payload {
		owner, _ := s.Sides.Owners.Get(shot)
		s.Damage.Push(combatcomp.DamageIntent{
			Target: world.Entity(end.Hit.Target), Credit: owner.Entity, Cause: p.Cause,
			Amount: p.Damage, Until: end.Until,
		})
	}
	t, _ := s.Sides.Teams.Get(shot)
	s.Ended.Send(component.ShotEnded{
		Shot: shot, Type: p.Type, Cause: p.Cause, Predicted: p.Predicted,
		Team: t.ID, Radius: p.Radius, Prev: f.Pos, End: end,
	})
	s.Entities.Destroy(shot)
}
