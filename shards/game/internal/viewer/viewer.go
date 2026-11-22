// Package viewer finds Echo's viewers for the netsync plugin: each claimed Body's player.
package viewer

import (
	"github.com/argus-labs/world-engine/pkg/cardinal"

	"echo_image/pkg/netsync"
	"echo_image/pkg/team"
	playercomp "echo_image/shards/game/internal/player/component"
)

type viewerRow struct {
	Player playercomp.Player
	Team   team.Team
}

// All returns this tick's viewers. O(B).
func All(w *cardinal.World) []netsync.Viewer {
	var viewers []netsync.Viewer
	for e := range w.Contains[viewerRow]().Iter() {
		if p := e.Get[playercomp.Player](); p.Persona != "" {
			viewers = append(viewers, netsync.Viewer{Player: p.Persona, Team: e.Get[team.Team]().ID, Entity: e})
		}
	}

	return viewers
}
