package echo

import (
	"slices"

	"github.com/argus-labs/world-engine/pkg/cardinal"
	"github.com/argus-labs/world-engine/pkg/plugin/physics2d"

	historyplugin "echo_image/pkg/history"
	"echo_image/pkg/ref"
	"echo_image/pkg/team"
	areacomp "echo_image/shards/game/internal/area/component"
	combatcomp "echo_image/shards/game/internal/combat/component"
	"echo_image/shards/game/internal/echo/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/interact"
	"echo_image/shards/game/internal/physics"
	playercomp "echo_image/shards/game/internal/player/component"
)

// bodyRow is a player Body an Echo shadows: identity (Player marks Body-only archetypes and gives the
// PlayerID), champion (whose Echo it gets), team (copied onto the Echo for friendly-fire), pose (the
// Echo's spawn point + first recorded frame), and the Health its claim gave it, which the Echo takes.
type bodyRow struct {
	Player    playercomp.Player
	Champion  playercomp.Champion
	Team      team.Team
	Transform physics2d.Transform2D
	Health    combatcomp.Health
}

// echoRow is the Echo entity: identity + trail, the Health it carries, team and owner, the physics2d
// trio, its effect list, and its history (the rows screens draw it from and shots meet it by).
// BodyTypeManual means the replay owns the pose; the collider is the hurtbox projectile tests shots
// against.
type echoRow struct {
	Spawn     ref.Spawn
	Echo      component.Echo
	Path      component.PathHistory
	Health    combatcomp.Health
	Team      team.Team
	Owner     team.Owner
	Transform physics2d.Transform2D
	Velocity  physics2d.Velocity2D
	Body      physics2d.PhysicsBody2D
	Effects   effectcomp.Effects
	History   historyplugin.History
}

// SpawnSystem (Update) gives a Body its one Echo on its BodyClaimed, which fires once per Body: no
// resurrection (a dead Echo stays dead, across restore too) and no pre-death (no Echo burns down
// before its player first moves). The Echo takes its Body's Health, so only the Echo takes damage.
type SpawnSystem struct {
	Tuning EchoTuning
}

func (s *SpawnSystem) Run(w *cardinal.World) {
	bodies := w.Contains[bodyRow]()
	for claim := range w.SystemEvents[playercomp.BodyClaimed]() {
		body, err := bodies.GetByID(claim.Body)
		if err != nil {
			continue // claimed Body vanished the same tick — nothing to shadow
		}
		spawnEcho(w, s.Tuning, body)
	}
}

func spawnEcho(w *cardinal.World, tuning EchoTuning, body cardinal.Entity) {
	champion := body.Get[playercomp.Champion]().ID
	def, ok := tuning.Champions[champion]
	if !ok {
		w.Logger().Error().Str("champion", champion).Msg("no Echo: the champion isn't in echo tuning")
		return
	}
	pose := body.Get[physics2d.Transform2D]()
	playerID := body.Get[playercomp.Player]().ID
	allegiance := body.Get[team.Team]()
	delay := def.DelayTicks()

	// Size the trail to exactly the champion's delay (delay+1 so the read slot never collides with the
	// write slot) and prefill it with the spawn pose: for the first delay window the Echo sits at spawn
	// ("you were at spawn N seconds ago") instead of snapping in from the origin.
	hist := component.PathHistory{Poses: cardinal.SliceOf(slices.Repeat([]physics2d.Vec2{pose.Position}, delay+1)...)}

	e := w.Create[echoRow]()
	e.Set(ref.Spawn{Serial: ref.Next(w)})
	e.Set(component.Echo{PlayerID: playerID})
	e.Set(hist)
	e.Set(body.Get[combatcomp.Health]())
	body.Remove[combatcomp.Health]()
	e.Set(allegiance)
	e.Set(team.Owner{Entity: body.ID()})
	e.Set(pose)
	e.Set(physics2d.Velocity2D{})
	e.Set(historyplugin.History{Predicted: true})
	e.Set(physics.NewBody2D(physics2d.BodyTypeManual, physics2d.ColliderShape{
		ShapeType:    physics2d.ShapeTypeCircle,
		Radius:       tuning.HitRadius,
		Density:      1,
		CategoryBits: uint64(interact.Echo),
		MaskBits:     uint64(interact.Shot | interact.Area), // shots read this circle, and areas query it
	}))
	// Its area acts once the trail holds real history. Until then the Echo replays the spawn pose, on
	// top of its Body.
	if def.Area != "" {
		e.Set(areacomp.Area{Kind: def.Area, Start: w.TickHeight() + uint64(delay)})
	}

	w.Logger().Info().
		Uint64("owner", uint64(body.ID())).Uint32("player", playerID).
		Float64("x", pose.Position.X).Float64("y", pose.Position.Y).
		Msg("echo spawned")
}
