package player

import (
	"github.com/argus-labs/world-engine/world"
	physics2d "github.com/argus-labs/world-engine/world/physics"

	"echo_image/pkg/levelstate"
	"echo_image/pkg/netsync"
	"echo_image/pkg/team"
	abilitycomp "echo_image/shards/game/internal/ability/component"
	combatcomp "echo_image/shards/game/internal/combat/component"
	echocomp "echo_image/shards/game/internal/echo/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/physics"
	"echo_image/shards/game/internal/player/component"
	projectilecomp "echo_image/shards/game/internal/projectile/component"
	"echo_image/shards/game/internal/viewer"
)

// BodySyncSystem (publish) sends each player the Bodies they may see, and their own prediction data, as
// BodySync. O(B + P + E) to collect for B Bodies, P shots and E Echoes, then one event per player.
type BodySyncSystem struct {
	Tuning     MovementTuning
	SimVersion string // echoimage.SimVersion: the sim this shard runs

	Viewers     viewer.Viewers
	Players     world.Read[component.Player]
	Champions   world.Read[component.Champion]
	Queues      world.Read[component.InputQueue]
	Speeds      world.Read[component.MoveSpeed]
	Transforms  world.Read[physics2d.Transform2D]
	Bodies      world.Read[physics2d.PhysicsBody2D] // for a Body's radius
	Effects     world.Read[effectcomp.Effects]
	Health      world.Read[combatcomp.Health]
	Abilities   world.Read[abilitycomp.Abilities]
	Projectiles world.Read[projectilecomp.Projectile]
	Echoes      world.Read[echocomp.Echo]
	Paths       world.Read[echocomp.PathHistory]
	Owners      world.Read[team.Owner]
	Died        world.Recv[combatcomp.Died]
	Current     world.ReadSingleton[levelstate.Current]
	Syncs       world.Emit[BodySync]
}

func (s BodySyncSystem) Run(t world.Tick) {
	viewers := s.Viewers.All()
	if len(viewers) == 0 {
		return
	}
	tick := uint64(t.Number)
	bodies := netsync.Items[BodyState]{Teams: s.Viewers.Teams}
	next := tick + 1
	for e, p := range s.Players.All() {
		champion, ok := s.Champions.Get(e)
		fx, affected := s.Effects.Get(e)
		if !ok || !affected || !s.Viewers.Teams.Has(e) || !s.Transforms.Has(e) || !s.Bodies.Has(e) {
			continue
		}
		h, _ := s.Health.Get(e)
		bodies.Add(e, netsync.Everyone, BodyState{
			EntityID: uint64(e),
			PlayerID: p.ID,
			Nickname: p.Nickname,
			Champion: champion.ID,
			Effects:  fx.Shown(next),
			HP:       h.HP,
			MaxHP:    h.MaxHP,
		})
	}

	shots := map[world.Entity][]ShotState{} // by the caster whose client predicts them
	for e, p := range s.Projectiles.All() {
		pose, ok := s.Transforms.Get(e)
		if !ok || !p.Predicted {
			continue
		}
		pos := pose.Position
		shots[p.Cause.Caster] = append(shots[p.Cause.Caster], ShotState{
			Type: p.Type, Ability: p.Cause.Ability, Seq: p.Cause.Seq, Launch: p.Launch,
			PrevX: p.Prev.X, PrevY: p.Prev.Y, X: pos.X, Y: pos.Y, VelX: p.Velocity.X, VelY: p.Velocity.Y,
			Radius: p.Radius, Remaining: p.Remaining,
		})
	}

	died := map[world.Entity]bool{}
	for d := range s.Died.All() {
		died[d.Target] = true
	}

	echoes := map[world.Entity]world.Entity{} // by owner Body, of Echoes still there next tick
	for e := range s.Echoes.All() {
		owner, ok := s.Owners.Get(e)
		if ok && s.Paths.Has(e) && !died[e] {
			echoes[owner.Entity] = e
		}
	}

	tuning := s.Tuning
	ahead := tuning.EchoPathTicks()
	lists := bodies.Lists(viewers)
	for _, v := range viewers {
		y := s.you(v.Entity, shots[v.Entity])
		q, _ := s.Queues.Get(v.Entity)
		y.InputCap = uint32(tuning.BufferFrames())
		y.InputTarget = uint32(q.Queue().TargetAt(tick, tuning.Pacing()))
		def := tuning.Champions[y.Champion]
		y.SnapSeconds, y.FadeSeconds = def.SnapSeconds, def.FadeSeconds
		if e, ok := echoes[v.Entity]; ok {
			h, _ := s.Paths.Get(e)
			y.EchoDelay, y.EchoPath = uint32(h.Delay()), world.ListOf(h.Path(ahead)...)
			y.Echo = uint64(e)
		}
		s.Syncs.Send(BodySync{
			To:          v.Player,
			Tick:        tick,
			TickSeconds: physics.SecondsPerTick,
			SimVersion:  s.SimVersion,
			MapID:       s.Current.Get().ID,
			You:         y,
			Bodies:      lists.For(v),
		})
	}
}

// you returns a viewer's own data, with the shots their client predicts.
func (s BodySyncSystem) you(e world.Entity, shots []ShotState) YouState {
	q, _ := s.Queues.Get(e)
	pose, _ := s.Transforms.Get(e)
	body, _ := s.Bodies.Get(e)
	t, _ := s.Viewers.Teams.Get(e)
	speed, _ := s.Speeds.Get(e)
	champion, _ := s.Champions.Get(e)
	kit, _ := s.Abilities.Get(e)
	pos := pose.Position
	y := YouState{
		Body: uint64(e), Team: t.ID, X: pos.X, Y: pos.Y, Radius: radius(body),
		Shots:        world.ListOf(shots...),
		InputSession: q.Session, InputAck: q.Queue().Ack(), InputQueued: uint32(q.Pending.Len()), InputHealth: q.Health,
		MoveSpeed: speed.Value, Champion: champion.ID,
	}
	y.Cooldowns = kit.Cooldowns
	if fx, ok := s.Effects.Get(e); ok {
		y.Effects, y.EffectsNext = fx.List, fx.Next
	}
	return y
}
