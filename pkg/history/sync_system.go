package history

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/netsync"
	"echo_image/pkg/team"
)

// Targets sends each player the recorded things they may see, each as the row a Recorder recorded this
// tick, so their screen draws it and their predictor places it as the server's judges do. A game's
// system holds one, after its Recorder, and calls Sync once a tick.
type Targets struct {
	Histories world.Read[History]
	Teams     world.Read[team.Team]
	Syncs     world.Emit[TargetSync]
}

// Sync sends tick's rows to viewers. O(T) to collect, then one event per viewer.
func (t Targets) Sync(tick uint64, viewers []netsync.Viewer) {
	if len(viewers) == 0 {
		return
	}

	targets := netsync.Items[TargetState]{Teams: t.Teams}

	for e, h := range t.Histories.All() {
		r, ok := h.At(tick)
		if !ok {
			continue
		}

		targets.Add(e, netsync.Everyone, TargetState{
			EntityID: uint64(e), Kind: r.Kind, Owner: r.Side.Owner,
			Team: r.Side.Team, X: r.Center.X, Y: r.Center.Y, Radius: r.Radius, Tags: r.Tags, Until: r.Until,
		})
	}

	lists := targets.Lists(viewers)
	for _, v := range viewers {
		t.Syncs.Send(TargetSync{To: v.Player, Tick: tick, Targets: lists.For(v)})
	}
}
