package projectile

import (
	"cmp"
	"log/slog"
	"slices"

	"github.com/argus-labs/world-engine/pkg/box2d"
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	"echo_image/pkg/team"
	"echo_image/shards/game/internal/projectile/component"
	"echo_image/shards/game/internal/projectile/flight"
)

// shotTables are the tables of a shot in flight: the shot, its team and owner, and where it is.
type shotTables struct {
	Entities    world.Entities
	Projectiles world.Write[component.Projectile]
	Teams       world.Write[team.Team]
	Owners      world.Write[team.Owner]
	Transforms  world.Write[physics2d.Transform2D]
}

// LaunchSystem (act, after every LaunchIntent pusher, before FlightSystem) drains its queue and
// launches a shot for each LaunchIntent, in sorted order, since the order they were pushed in can
// change after a restore and the order sets the shots' entity IDs. O(L log L) for L launches.
type LaunchSystem struct {
	Tuning   ProjectileTuning
	Launches world.Drain[component.LaunchIntent]
	Tables   shotTables
	Log      world.Log
}

func (s LaunchSystem) Run(world.Tick) {
	shots := s.Tuning.Shots
	for _, in := range slices.SortedFunc(s.Launches.All(), compareLaunch) {
		def, ok := shots[in.Shot]
		if !ok {
			s.Log.Error("launched no shot of unknown type", slog.String("shot", in.Shot))
			continue
		}
		s.Tables.launch(in, def)
	}
}

// launch is the one constructor of a shot: a shot of type in.Shot leaves in.From along in.Dir, for
// in.Owner on in.Team. Its flight starts as flight.Launch, which the client predictor launches with. A
// shot an input frame cast is predicted by its caster's client. The host owns it.
func (t shotTables) launch(in component.LaunchIntent, def flight.Shot) {
	f := flight.Launch(def, box2d.Vec2(in.From), box2d.Vec2(in.Dir))
	e := t.Entities.Spawn(world.HostIdentity)
	t.Projectiles.Set(e, component.Projectile{
		Type:      in.Shot,
		Cause:     in.Cause,
		Launch:    in.Launch,
		Predicted: in.Cause.Seq != 0,
		Velocity:  physics2d.Vec2(f.Velocity),
		Radius:    f.Radius,
		Damage:    def.Damage,
		Remaining: f.Remaining,
	})
	t.Teams.Set(e, team.Team{ID: in.Team})
	t.Owners.Set(e, team.Owner{Entity: in.Owner})
	t.Transforms.Set(e, physics2d.Transform2D{Position: physics2d.Vec2(f.Pos)})
}

func compareLaunch(a, b component.LaunchIntent) int {
	return cmp.Or(
		a.Cause.Compare(b.Cause),
		cmp.Compare(a.Launch, b.Launch),
		cmp.Compare(a.Shot, b.Shot),
		cmp.Compare(a.Owner, b.Owner),
		cmp.Compare(a.Team, b.Team),
		cmp.Compare(a.From.X, b.From.X),
		cmp.Compare(a.From.Y, b.From.Y),
		cmp.Compare(a.Dir.X, b.Dir.X),
		cmp.Compare(a.Dir.Y, b.Dir.Y),
	)
}
