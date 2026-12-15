// Package shard is the game's manifest: the modules World builds the shard from, in schedule order.
package shard

import (
	"github.com/argus-labs/world-engine/world"
	"github.com/argus-labs/world-engine/world/server"
	"go.opentelemetry.io/otel/metric"

	echoimage "echo_image"
	historyplugin "echo_image/pkg/history"
	"echo_image/pkg/levelstate"
	"echo_image/pkg/team"
	"echo_image/shards/game/internal/ability"
	"echo_image/shards/game/internal/area"
	"echo_image/shards/game/internal/combat"
	"echo_image/shards/game/internal/echo"
	"echo_image/shards/game/internal/effect"
	"echo_image/shards/game/internal/history"
	"echo_image/shards/game/internal/physics"
	"echo_image/shards/game/internal/player"
	"echo_image/shards/game/internal/projectile"
)

// The stages a tick runs, in order: move is the predictor's step (input, casts, moves, the Echo
// replay, then the physics step), act is everything the moves set off, and publish reads the tick's
// final state and sends it. A new writer goes in act.
const (
	Move    world.StageName = "move"
	Act     world.StageName = "act"
	Publish world.StageName = "publish"
)

// Stages are the stages in run order, for the world's options.
var Stages = []world.StageName{Move, Act, Publish}

// Modules is the game: the map first, so the live map is set before any system reads it; then each
// feature's types; then the game's systems; then physics, whose step runs after every mover. The
// game's metrics go to meters.
//
//world:game
func Modules(c Catalog, meters metric.MeterProvider) []world.ModuleDef {
	inputMetrics, err := player.NewInputMetrics(meters)
	if err != nil {
		panic(err)
	}
	levels := levelstate.Live{Maps: c.levels}
	return []world.ModuleDef{
		levelstate.Module(c.levels, Move),
		team.Module(),
		playerTypes(),
		echoTypes(),
		abilityTypes(),
		projectileTypes(),
		historyplugin.Module(c.history.Window),
		combatTypes(),
		effectTypes(),
		areaTypes(),
		world.Module("game",
			// Input, cast, move: the predictor's step order, before the physics step. The Echo replay
			// follows movement. The dev roster (Init) follows the map: replace it with command-driven
			// spawning.
			world.Stage(Move,
				world.Init(player.DevSpawnSystem{Tuning: c.movement, Levels: levels}),
				world.System(player.InputSystem{Tuning: c.movement, Metrics: inputMetrics}),
				world.System(ability.CastSystem{Tuning: c.abilities}),
				world.System(player.MovementSystem{Tuning: c.movement, Levels: levels}),
				world.System(echo.ReplaySystem{}),
			),
			world.Stage(Act,
				// Echo spawn reads move's BodyClaimed; the scene follows it, before every judge.
				world.System(echo.SpawnSystem{Tuning: c.echoes}),
				world.System(history.SceneSystem{}),
				// Ability hooks, before every drainer of their intents.
				world.System(ability.CastHookSystem{Tuning: c.abilities}),
				// Projectiles: launch, then fly, so a shot moves the tick it launches.
				world.System(projectile.LaunchSystem{Tuning: c.shots}),
				world.System(projectile.FlightSystem{Tuning: c.shots, Levels: levels}),
				world.System(area.AreaSystem{Tuning: c.areas}),
				// Combat, after every DamageIntent and HealIntent pusher.
				world.System(combat.DamageResolveSystem{}),
				// Elimination, after damage resolves, before effects.
				world.System(player.BodyEliminationSystem{Tuning: c.movement}),
				world.System(echo.EchoEliminationSystem{Tuning: c.echoes}),
				// Effects, after every EffectIntent pusher and status reader.
				world.System(effect.ResolveSystem{Tuning: c.effects}),
			),
			world.Stage(Publish,
				// Histories first, then each feature sends each player this tick's final state it may
				// see, then deaths, after each sync.
				world.System(history.RecordSystem{Recorder: historyplugin.Recorder{Window: c.history.Window}}),
				world.System(player.BodySyncSystem{Tuning: c.movement, SimVersion: echoimage.SimVersion()}),
				world.System(echo.EchoSyncSystem{}),
				world.System(ability.AbilitySyncSystem{Tuning: c.abilities}),
				world.System(projectile.ProjectileSyncSystem{}),
				world.System(history.TargetSyncSystem{}),
				world.System(combat.DeathSystem{}),
			),
		),
		physics.Module(Move),
		// Lets world reset (the debug service) start the game over: server.DebugModule, with its
		// system in a stage, since World refuses a stageless system in a world that declares stages.
		// The reset applies when the tick commits, so the first stage works and publish keeps
		// DeathSystem last.
		world.Module(server.DebugModuleName,
			world.Signal[server.ResetRequested](world.External),
			world.Stage(Move, world.System(server.ResetSystem{})),
		),
	}
}
