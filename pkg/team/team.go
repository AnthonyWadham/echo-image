// Package team holds allegiance: an entity's Team, and its Owner, the entity it acts for. Together they
// make its interact.Side, which interact rules read as own, ally or enemy.
//
// Team is never in Box2D category bits. Enemy is relational and the game can change teams, so
// friend or foe is read from these components when two things meet.
package team

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/interact"
)

// Team is an entity's allegiance.
type Team struct {
	ID uint8
}

// Owner is the entity a thing acts for: itself, or the one that made it.
type Owner struct {
	Entity world.Entity
}

// Module declares Team and Owner.
func Module() world.ModuleDef {
	return world.Module("team", world.Component[Team](), world.Component[Owner]())
}

// Sides reads allegiance. A system holds one to find who an entity acts for.
type Sides struct {
	Teams  world.Read[Team]
	Owners world.Read[Owner]
}

// Of returns who e acts for, for interact rules. e must have an Owner and a Team.
func (s Sides) Of(e world.Entity) interact.Side {
	t, _ := s.Teams.Get(e)
	o, _ := s.Owners.Get(e)

	return interact.Side{Owner: uint64(o.Entity), Team: t.ID}
}
