package ability

import (
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	"echo_image/pkg/team"
	"echo_image/shards/game/internal/ability/cast"
	"echo_image/shards/game/internal/ability/component"
	"echo_image/shards/game/internal/ability/hooks"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/effect/status"
	projectilecomp "echo_image/shards/game/internal/projectile/component"
)

// CastHookSystem (act, after echo.ReplaySystem and before the owners that drain its intents) runs
// each cast's hook (cast.Run) and pushes what it asks for as intents to their owners' queues, with
// the cast's Cause and the caster's side: its team, owner and spot. O(C) for C casts.
type CastHookSystem struct {
	Tuning     AbilityTuning
	Casts      world.Recv[component.AbilityCast]
	Teams      world.Read[team.Team]
	Owners     world.Read[team.Owner]
	Transforms world.Read[physics2d.Transform2D]
	Launches   world.Push[projectilecomp.LaunchIntent]
	Effects    world.Push[effectcomp.EffectIntent]
}

func (s CastHookSystem) Run(world.Tick) {
	tuning := s.Tuning
	for c := range s.Casts.All() {
		t, hasTeam := s.Teams.Get(c.Caster)
		o, hasOwner := s.Owners.Get(c.Caster)
		pose, hasPose := s.Transforms.Get(c.Caster)
		if !hasTeam || !hasOwner || !hasPose {
			continue // caster gone this tick
		}
		pos := pose.Position
		tuning.Run(c.Ability, hooks.Cast{
			Caster: uint64(c.Caster), Owner: uint64(o.Entity), Team: t.ID,
			Pos: hooks.Vec2{X: pos.X, Y: pos.Y}, Aim: hooks.Vec2{X: c.AimX, Y: c.AimY},
		}, intents{system: s, cause: c.Cause, owner: o.Entity, team: t.ID})
	}
}

// intents is a cast.Sink that pushes one cast's requests as intents.
type intents struct {
	system CastHookSystem
	cause  component.Cause
	owner  world.Entity
	team   uint8
}

func (s intents) Launch(l cast.Launch) {
	s.system.Launches.Push(projectilecomp.LaunchIntent{
		Shot: l.Shot, Cause: s.cause, Launch: l.Launch, Owner: s.owner, Team: s.team,
		From: physics2d.Vec2{X: l.From.X, Y: l.From.Y}, Dir: physics2d.Vec2{X: l.Dir.X, Y: l.Dir.Y},
	})
}

func (s intents) Effect(in status.Intent) { s.system.Effects.Push(effectcomp.EffectIntent(in)) }
