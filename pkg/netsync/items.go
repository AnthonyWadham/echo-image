package netsync

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/team"
)

// Audience is who may receive an entity's state.
type Audience uint8

const (
	// Everyone sends to every team that can see the entity.
	Everyone Audience = iota
	// Allies sends only to the entity's own team, e.g. cooldowns.
	Allies
)

// Items collects one kind of per-entity state for this tick. Teams is where Add finds an entity's team.
type Items[S any] struct {
	Teams world.Read[team.Team]
	list  []item[S]
}

type item[S any] struct {
	entity   world.Entity // unset when gone
	last     Last         // set when gone
	gone     bool
	team     uint8
	hasTeam  bool
	audience Audience
	reveals  []world.Entity
	state    S
}

// Add queues e's state for the viewers a allows. The team comes from e's Team component. reveals are the
// other entities the state gives away, like the entity that caused it.
func (it *Items[S]) Add(e world.Entity, a Audience, state S, reveals ...world.Entity) {
	i := item[S]{entity: e, audience: a, reveals: reveals, state: state}
	if t, ok := it.Teams.Get(e); ok {
		i.team, i.hasTeam = t.ID, true
	}

	it.list = append(it.list, i)
}

// Last is where an entity destroyed this tick last was, and its team.
type Last struct {
	Team uint8
	X, Y float64
}

// AddGone queues the last state of an entity destroyed this tick, for the viewers a allows. reveals as
// for Add.
func (it *Items[S]) AddGone(last Last, a Audience, state S, reveals ...world.Entity) {
	it.list = append(it.list, item[S]{
		last: last, gone: true, team: last.Team, hasTeam: true, audience: a, reveals: reveals, state: state,
	})
}

// Lists is the states each viewer team may get. Viewers on a team share one list, so don't modify it.
type Lists[S any] map[uint8]world.List[S]

// For returns v's list.
func (l Lists[S]) For(v Viewer) world.List[S] { return l[v.Team] }

// Lists filters the items once per viewer team: O(T·N).
func (it *Items[S]) Lists(viewers []Viewer) Lists[S] {
	lists := Lists[S]{}
	for _, v := range viewers {
		if _, done := lists[v.Team]; done {
			continue
		}

		var states []S

		for _, i := range it.list {
			if i.allowed(v.Team) {
				states = append(states, i.state)
			}
		}

		lists[v.Team] = world.ListOf(states...)
	}

	return lists
}

// allowed reports whether team t may get the item: Allies by team, Everyone if t sees the entity, or
// where it last was, and all it reveals.
func (i item[S]) allowed(t uint8) bool {
	if i.audience == Allies {
		return i.hasTeam && i.team == t
	}

	if i.gone {
		if !lastSeenBy(i.last, t) {
			return false
		}
	} else if !seenBy(i.entity, t) {
		return false
	}

	for _, e := range i.reveals {
		if !seenBy(e, t) {
			return false
		}
	}

	return true
}

// seenBy reports whether team sees e. Everything is visible: no game has invisibility or line of
// sight yet.
func seenBy(_ world.Entity, _ uint8) bool { return true }

// lastSeenBy reports whether team sees where a gone entity last was.
func lastSeenBy(_ Last, _ uint8) bool { return true }
