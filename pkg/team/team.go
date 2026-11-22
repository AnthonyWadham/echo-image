// Package team holds allegiance: an entity's Team, and its Owner, the entity it acts for. Together they
// make its interact.Side, which interact rules read as own, ally or enemy.
//
// Team is never in Box2D category bits. Enemy is relational and teams are set at match start, so
// friend or foe is read from these components when two things meet.
package team

import (
	"github.com/argus-labs/world-engine/pkg/cardinal"

	"echo_image/pkg/interact"
)

// Team is an entity's allegiance.
type Team struct {
	ID uint8
}

// Name is the ECS component name.
func (Team) Name() string { return "team" }

// Owner is the entity a thing acts for: itself, or the one that made it.
type Owner struct {
	Entity cardinal.EntityID
}

// Name is the ECS component name.
func (Owner) Name() string { return "owner" }

// SideOf returns who e acts for, for interact rules. e must have an Owner and a Team.
func SideOf(e cardinal.Entity) interact.Side {
	return interact.Side{Owner: uint32(e.Get[Owner]().Entity), Team: e.Get[Team]().ID}
}

// RegisterTypes registers Team and Owner with the world.
func RegisterTypes(w *cardinal.World) {
	w.RegisterComponent[Team]()
	w.RegisterComponent[Owner]()
}
