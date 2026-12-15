package echo

import (
	"log/slog"
	"slices"

	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	historyplugin "echo_image/pkg/history"
	"echo_image/pkg/team"
	areacomp "echo_image/shards/game/internal/area/component"
	combatcomp "echo_image/shards/game/internal/combat/component"
	"echo_image/shards/game/internal/echo/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/interact"
	"echo_image/shards/game/internal/physics"
	playercomp "echo_image/shards/game/internal/player/component"
)

// echoTables are the tables a Body's Echo is read from and made in. A Body gives its identity
// (Player, and the PlayerID), champion (whose Echo it gets), team (copied onto the Echo for
// friendly-fire), pose (the Echo's spawn point and first recorded frame), and the Health its claim
// gave it, which the Echo takes. The Echo gets identity and trail, that Health, team and owner, the
// physics2d trio, its effect list, its history (the rows screens draw it from and shots meet it by),
// and its area. BodyTypeManual means the replay owns the pose; the collider is the hurtbox projectile
// tests shots against.
type echoTables struct {
	Entities   world.Entities
	Players    world.Read[playercomp.Player]
	Champions  world.Read[playercomp.Champion]
	Echoes     world.Write[component.Echo]
	Paths      world.Write[component.PathHistory]
	Health     world.Write[combatcomp.Health]
	Teams      world.Write[team.Team]
	Owners     world.Write[team.Owner]
	Transforms world.Write[physics2d.Transform2D]
	Velocities world.Write[physics2d.Velocity2D]
	Bodies     world.Write[physics2d.PhysicsBody2D]
	Effects    world.Write[effectcomp.Effects]
	Histories  world.Write[historyplugin.History]
	Areas      world.Write[areacomp.Area]
	Log        world.Log
}

// SpawnSystem (act) gives a Body its one Echo on its BodyClaimed, which fires once per Body: no
// resurrection (a dead Echo stays dead, across restore too) and no pre-death (no Echo burns down
// before its player first moves). The Echo takes its Body's Health, so only the Echo takes damage.
type SpawnSystem struct {
	Tuning  EchoTuning
	Claimed world.Recv[playercomp.BodyClaimed]
	Tables  echoTables
}

func (s SpawnSystem) Run(t world.Tick) {
	for claim := range s.Claimed.All() {
		s.Tables.spawn(s.Tuning, claim.Body, uint64(t.Number))
	}
}

// spawn makes body's Echo. A Body missing a table it reads (gone the same tick) gets none.
func (t echoTables) spawn(tuning EchoTuning, body world.Entity, tick uint64) {
	p, isPlayer := t.Players.Get(body)
	champion, hasChampion := t.Champions.Get(body)
	allegiance, hasTeam := t.Teams.Get(body)
	pose, hasPose := t.Transforms.Get(body)
	health, hasHealth := t.Health.Get(body)
	if !isPlayer || !hasChampion || !hasTeam || !hasPose || !hasHealth {
		return // claimed Body vanished the same tick: nothing to shadow
	}
	def, ok := tuning.Champions[champion.ID]
	if !ok {
		t.Log.Error("no Echo: the champion isn't in echo tuning", slog.String("champion", champion.ID))
		return
	}
	delay := def.DelayTicks()

	// Size the trail to exactly the champion's delay (delay+1 so the read slot never collides with the
	// write slot) and prefill it with the spawn pose: for the first delay window the Echo sits at spawn
	// ("you were at spawn N seconds ago") instead of snapping in from the origin.
	hist := component.PathHistory{Poses: world.ListOf(slices.Repeat([]physics2d.Vec2{pose.Position}, delay+1)...)}

	e := t.Entities.Spawn(world.HostIdentity)
	t.Echoes.Set(e, component.Echo{PlayerID: p.ID})
	t.Paths.Set(e, hist)
	t.Health.Set(e, health)
	t.Health.Delete(body)
	t.Teams.Set(e, allegiance)
	t.Owners.Set(e, team.Owner{Entity: body})
	t.Transforms.Set(e, pose)
	t.Velocities.Set(e, physics2d.Velocity2D{})
	t.Effects.Set(e, effectcomp.Effects{})
	t.Histories.Set(e, historyplugin.History{Predicted: true})
	t.Bodies.Set(e, physics.NewBody2D(physics2d.BodyTypeManual, physics2d.ColliderShape{
		ShapeType:    physics2d.ShapeTypeCircle,
		Radius:       tuning.HitRadius,
		Density:      1,
		CategoryBits: uint64(interact.Echo),
		MaskBits:     uint64(interact.Shot | interact.Area), // shots read this circle, and areas query it
	}))
	// Its area acts once the trail holds real history. Until then the Echo replays the spawn pose, on
	// top of its Body.
	if def.Area != "" {
		t.Areas.Set(e, areacomp.Area{Kind: def.Area, Start: tick + uint64(delay)})
	}

	t.Log.Info("echo spawned", slog.Uint64("owner", uint64(body)), slog.Uint64("player", uint64(p.ID)),
		slog.Float64("x", pose.Position.X), slog.Float64("y", pose.Position.Y))
}
