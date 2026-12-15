package player

import (
	"log/slog"

	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	historyplugin "echo_image/pkg/history"
	"echo_image/pkg/levelstate"
	"echo_image/pkg/team"
	abilitycomp "echo_image/shards/game/internal/ability/component"
	"echo_image/shards/game/internal/arena"
	combatcomp "echo_image/shards/game/internal/combat/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/interact"
	"echo_image/shards/game/internal/physics"
	"echo_image/shards/game/internal/player/component"
)

// bodyTables are the tables of a player Body: identity, champion, team, owner (itself), input, speed,
// the physics2d trio, its effect list, its cooldowns, its history (the rows screens draw it from and
// shots meet it by), and Downable: its Health, which claim gives it, goes down at 0 rather than dying
// (EliminationSystem puts it out).
type bodyTables struct {
	Entities   world.Entities
	Players    world.Write[component.Player]
	Champions  world.Write[component.Champion]
	Teams      world.Write[team.Team]
	Owners     world.Write[team.Owner]
	Queues     world.Write[component.InputQueue]
	Speeds     world.Write[component.MoveSpeed]
	Transforms world.Write[physics2d.Transform2D]
	Velocities world.Write[physics2d.Velocity2D]
	Bodies     world.Write[physics2d.PhysicsBody2D]
	Effects    world.Write[effectcomp.Effects]
	Abilities  world.Write[abilitycomp.Abilities]
	Histories  world.Write[historyplugin.History]
	Downables  world.Write[combatcomp.Downable]
	Log        world.Log
}

// DevSpawnSystem makes the dev roster's Bodies (content: dev_spawns) at world init, numbered from 1 in
// order, on the live map's spawns: each team's Bodies take its spawns in file order, one each (the boot
// checks every map has enough). Players claim them in that order. This is dev scaffolding — real
// spawning will be command-driven (matchmaking / client join). Replace this system when that lands.
type DevSpawnSystem struct {
	Tuning MovementTuning
	Levels levelstate.Live
	Tables bodyTables
}

func (s DevSpawnSystem) Run(world.Tick) {
	spawns, taken := arena.Spawns(s.Levels.Map()), map[uint8]int{}
	for i, d := range s.Tuning.DevSpawns {
		at := spawns[d.Team][taken[d.Team]]
		taken[d.Team]++
		s.Tables.spawn(s.Tuning, s.Tuning.DevChampion, uint32(i+1), d.Nickname, d.Team, physics2d.Vec2{X: at.X, Y: at.Y})
	}
}

// spawn is the one constructor for a player Body; every spawn path uses it, so no Body is missing a
// component another system needs. Its champion's numbers set its speed and size. The host owns it.
func (t bodyTables) spawn(tuning MovementTuning, champion string, id uint32, nickname string, teamID uint8,
	pos physics2d.Vec2,
) {
	def := tuning.Champions[champion]
	b := t.Entities.Spawn(world.HostIdentity)
	// Persona left empty: the Body is unclaimed until the first Input command from a persona claims it
	// (see InputSystem). Real matchmaking will assign the persona at spawn instead.
	t.Players.Set(b, component.Player{ID: id, Nickname: nickname})
	t.Champions.Set(b, component.Champion{ID: champion})
	t.Teams.Set(b, team.Team{ID: teamID})
	t.Owners.Set(b, team.Owner{Entity: b})
	t.Queues.Set(b, component.InputQueue{})
	t.Speeds.Set(b, component.MoveSpeed{Value: def.MoveSpeed})
	t.Transforms.Set(b, physics2d.Transform2D{Position: pos})
	t.Velocities.Set(b, physics2d.Velocity2D{})
	t.Effects.Set(b, effectcomp.Effects{})
	t.Abilities.Set(b, abilitycomp.Abilities{})
	t.Histories.Set(b, historyplugin.History{Predicted: true})
	t.Downables.Set(b, combatcomp.Downable{})
	// Manual: MovementSystem owns the pose and stops it at walls with Box2D's mover. Box2D itself never
	// moves or blocks it.
	t.Bodies.Set(b, physics.NewBody2D(physics2d.BodyTypeManual, physics2d.ColliderShape{
		ShapeType:    physics2d.ShapeTypeCircle,
		Radius:       def.Radius,
		Density:      1,
		CategoryBits: uint64(interact.Body),
		MaskBits:     uint64(interact.Wall | interact.Area | interact.Shot), // Bodies pass through each other, for now
	}))
	t.Log.Info("player spawned (dev)",
		slog.Uint64("id", uint64(id)), slog.String("nickname", nickname), slog.String("champion", champion),
		slog.Uint64("team", uint64(teamID)), slog.Float64("x", pos.X), slog.Float64("y", pos.Y))
}

// radius is the radius of a Body's collider: spawn's one circle.
func radius(body physics2d.PhysicsBody2D) float64 { return body.Shapes.At(0).Radius }
