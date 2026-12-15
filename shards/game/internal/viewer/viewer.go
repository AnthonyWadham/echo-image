// Package viewer finds Echo's viewers for the netsync plugin: each claimed Body's player.
package viewer

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/netsync"
	"echo_image/pkg/team"
	playercomp "echo_image/shards/game/internal/player/component"
)

// Viewers reads who is sent the syncs. A sync system holds one.
type Viewers struct {
	Players world.Read[playercomp.Player]
	Teams   world.Read[team.Team]
}

// All returns this tick's viewers. O(B).
func (v Viewers) All() []netsync.Viewer {
	var viewers []netsync.Viewer
	for e, p := range v.Players.All() {
		t, ok := v.Teams.Get(e)
		if ok && p.Persona != "" {
			viewers = append(viewers, netsync.Viewer{Player: p.Persona, Team: t.ID, Entity: e})
		}
	}

	return viewers
}
