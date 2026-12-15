package player

import (
	"cmp"
	"context"
	"log/slog"
	"slices"

	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/input"
	combatcomp "echo_image/shards/game/internal/combat/component"
	"echo_image/shards/game/internal/player/component"
)

// InputSystem (move, the first system) queues each Input command's frames on the sender's Body, then
// applies exactly one queued frame per Body per tick, in Seq order, by the input plugin's rules. One
// frame per tick keeps the Body, and the Echo replaying it, smooth when frames arrive late or bunched.
// The client paces its frames by the queue's depth, which YouState sends, so the queue's cap only stops
// abuse. Systems act on the applied frame through InputQueue.Applied. It is the only writer of
// InputQueue, and sends BodyClaimed the first tick each Body is claimed.
//
// Metrics are counted outside the simulation, so a replay of the journal counts its ticks again.
type InputSystem struct {
	Tuning  MovementTuning
	Metrics InputMetrics

	Inputs    world.Cmds[Input]
	Players   world.Write[component.Player]
	Queues    world.Write[component.InputQueue]
	Champions world.Read[component.Champion]
	Health    world.Write[combatcomp.Health]
	Claimed   world.Send[component.BodyClaimed]
	Log       world.Log
}

func (s InputSystem) Run(t world.Tick) {
	s.receive()
	s.advance(uint64(t.Number))
}

// receive queues every Input this tick on its sender's Body. O(B + C·L²) for C commands and a queue of L
// frames: Bodies are indexed once.
func (s InputSystem) receive() {
	pacing := s.Tuning.Pacing()
	limit := pacing.Limit
	var index *bodyIndex
	s.Inputs.Each(func(cmd world.Cmd[Input]) error {
		if sub, ok := cmd.Sender.Player(); !ok || sub == "" {
			// An empty player would claim a fresh Body every tick. Only players drive Bodies.
			return world.Reject("input: only a player drives a Body")
		}
		if index == nil {
			index = s.indexBodies()
		}
		player := cmd.Sender
		if cmd.Body.Frames.Len() > limit {
			// YouState.InputCap tells clients the limit, so only abuse sends more, and merging it costs O(n²).
			// Counted, not logged, so a bad client can't flood the logs.
			s.Metrics.oversized.Add(context.Background(), 1)
			if body, ok := index.owned[player]; ok {
				s.Queues.Update(body, func(q *component.InputQueue) { q.Health.OversizedInputs++ })
			}
			return nil
		}
		body, ok := index.resolve(s, player)
		if !ok {
			return world.Reject("input: no free player Body to control")
		}
		q, _ := s.Queues.Get(body)
		next := q.Queue().Enqueue(cmd.Body.Session, cmd.Body.Frames.Values(), pacing)
		if dropped := next.Health.DroppedFrames - q.Health.DroppedFrames; dropped > 0 {
			s.Metrics.dropped.Add(context.Background(), int64(dropped))
		}
		s.Queues.Set(body, component.InputQueue(next))
		return nil
	})
}

// advance applies each Body's next queued frame, its view no older than the largest so far. A queue
// that runs dry while its client sends raises the client's target: a coast is a correction. O(B).
func (s InputSystem) advance(tick uint64) {
	ctx, pacing := context.Background(), s.Tuning.Pacing()
	for body, q := range s.Queues.All() {
		next, did := q.Queue().Advance(tick, pacing)
		if did == (input.Advanced{}) {
			continue
		}
		s.Queues.Set(body, component.InputQueue(next))
		if did.Coasted {
			s.Metrics.coasts.Add(ctx, 1)
		}
		if did.Floored {
			s.Metrics.floored.Add(ctx, 1)
		}
		if did.Applied {
			s.Metrics.queued.Record(ctx, int64(next.Pending.Len()))
		}
	}
}

// bodyIndex finds a player's Body: the one they own, or else the unclaimed one with the lowest Player
// ID, so players claim in the dev roster's order whatever order storage holds them in. Claim on first
// command is dev-spawn scaffolding; matchmaking will assign owners at spawn.
type bodyIndex struct {
	owned map[world.Identity]world.Entity
	free  []world.Entity // by Player ID
}

func (s InputSystem) indexBodies() *bodyIndex {
	ix := &bodyIndex{owned: map[world.Identity]world.Entity{}}
	ids := map[world.Entity]uint32{}
	for e, p := range s.Players.All() {
		if !s.Queues.Has(e) {
			continue
		}
		if p.Persona != "" {
			ix.owned[p.Persona] = e
		} else {
			ix.free = append(ix.free, e)
			ids[e] = p.ID
		}
	}
	slices.SortFunc(ix.free, func(a, b world.Entity) int { return cmp.Compare(ids[a], ids[b]) })
	return ix
}

// resolve returns player's Body, claiming a free one on their first command.
func (ix *bodyIndex) resolve(s InputSystem, player world.Identity) (world.Entity, bool) {
	if e, ok := ix.owned[player]; ok {
		return e, true
	}
	if len(ix.free) == 0 {
		return 0, false
	}
	e := ix.free[0]
	ix.free = ix.free[1:]
	ix.owned[player] = e
	s.claim(e, player)
	return e, true
}

// claim makes player the Body's owner, gives it its champion's Health, and sends BodyClaimed. A Body is
// claimed once (Persona is never cleared), so it is set up once, and an unclaimed Body takes no damage.
func (s InputSystem) claim(e world.Entity, player world.Identity) {
	p, _ := s.Players.Get(e)
	p.Persona = player
	s.Players.Set(e, p)
	champion, _ := s.Champions.Get(e)
	hp := s.Tuning.Champions[champion.ID].MaxHP
	s.Health.Set(e, combatcomp.Health{HP: hp, MaxHP: hp})
	s.Claimed.Send(component.BodyClaimed{Body: e})
	s.Log.Info("player Body claimed", slog.String("player", string(player)), slog.Uint64("id", uint64(p.ID)))
}
