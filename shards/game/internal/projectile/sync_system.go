package projectile

import (
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	"echo_image/pkg/netsync"
	"echo_image/shards/game/internal/projectile/component"
	"echo_image/shards/game/internal/viewer"
)

// ProjectileSyncSystem (publish) sends each player the shots they may see, as ProjectileSync: those
// in flight, and each component.ShotEnded of the tick, where and when it ended, so a client draws it
// to its end. A player's own predicted shots are left out: its predictor draws them. O(P + E) to
// collect, then O(P + E) per player.
type ProjectileSyncSystem struct {
	Viewers     viewer.Viewers
	Projectiles world.Read[component.Projectile]
	Transforms  world.Read[physics2d.Transform2D]
	Ended       world.Recv[component.ShotEnded]
	Syncs       world.Emit[ProjectileSync]
}

func (s ProjectileSyncSystem) Run(t world.Tick) {
	viewers := s.Viewers.All()
	if len(viewers) == 0 {
		return
	}
	shots := netsync.Items[ProjectileState]{Teams: s.Viewers.Teams}
	predictor := map[uint64]world.Entity{} // by shot: the Body whose client predicts it
	for e, p := range s.Projectiles.All() {
		pose, ok := s.Transforms.Get(e)
		shotTeam, hasTeam := s.Viewers.Teams.Get(e)
		if !ok || !hasTeam {
			continue
		}
		pos := pose.Position
		if p.Predicted {
			predictor[uint64(e)] = p.Cause.Caster
		}
		shots.Add(e, netsync.Everyone, ProjectileState{
			EntityID: uint64(e),
			Type:     p.Type,
			Caster:   uint64(p.Cause.Caster),
			Team:     shotTeam.ID,
			PrevX:    p.Prev.X,
			PrevY:    p.Prev.Y,
			X:        pos.X,
			Y:        pos.Y,
			Radius:   p.Radius,
			Until:    1,
		}, p.Cause.Caster) // its first tick starts at its caster
	}
	for ev := range s.Ended.All() {
		if ev.Predicted {
			predictor[uint64(ev.Shot)] = ev.Cause.Caster
		}
		hit := ev.End.Hit
		reveals := []world.Entity{ev.Cause.Caster}
		if hit.OnTarget() {
			reveals = append(reveals, world.Entity(hit.Target)) // end minus offset is its center
		}
		last := netsync.Last{Team: ev.Team, X: ev.End.At.X, Y: ev.End.At.Y}
		shots.AddGone(last, netsync.Everyone, ProjectileState{
			EntityID: uint64(ev.Shot), Type: ev.Type, Caster: uint64(ev.Cause.Caster),
			Team: ev.Team, PrevX: ev.Prev.X, PrevY: ev.Prev.Y, X: ev.End.At.X, Y: ev.End.At.Y,
			Radius: ev.Radius, Until: ev.End.Until, Ended: true,
			OnTarget: hit.OnTarget(), Target: hit.Target, OffsetX: hit.Offset.X, OffsetY: hit.Offset.Y,
		}, reveals...)
	}
	lists := shots.Lists(viewers)
	for _, v := range viewers {
		s.Syncs.Send(ProjectileSync{
			To: v.Player, Tick: uint64(t.Number), Projectiles: notPredictedBy(lists.For(v), predictor, v.Entity),
		})
	}
}

// notPredictedBy is list without the shots body's client predicts.
func notPredictedBy(list world.List[ProjectileState], predictor map[uint64]world.Entity,
	body world.Entity,
) world.List[ProjectileState] {
	var out []ProjectileState
	for s := range list.Values() {
		if by, ok := predictor[s.EntityID]; !ok || by != body {
			out = append(out, s)
		}
	}
	return world.ListOf(out...)
}
