package shard

import (
	"github.com/argus-labs/world-engine/world"
	"github.com/argus-labs/world-engine/world/replica"
)

// Interest shows each session no entity: World's physics tables are Public, echo's syncs go To one
// player through netsync, and phase 4 replaces it with a per-team Interest on netsync's seenBy.
func Interest(*world.World) replica.Interest { return noEntities{} }

type noEntities struct{}

func (noEntities) Visible(world.Identity) replica.EntitySet { return replica.EntitySet{} }
