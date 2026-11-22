package history

import (
	"github.com/argus-labs/world-engine/pkg/cardinal"

	core "echo_image/pkg/history"
	"echo_image/pkg/ref"
	"echo_image/shards/game/internal/interact"
	"echo_image/shards/game/internal/netsync"
)

// syncRow is a recorded thing players may be sent.
type syncRow struct {
	Spawn   ref.Spawn
	History core.History
}

// SyncSystem (PostUpdate, after core.RecordSystem) sends each player the recorded things they
// may see, each as the row RecordSystem recorded this tick, so their screen draws it and their predictor
// places it as the server's judges do. O(T) to collect, then one send per player.
type SyncSystem struct{}

func (s *SyncSystem) Run(w *cardinal.World) {
	viewers := netsync.Viewers(w)
	if len(viewers) == 0 {
		return
	}
	tick := w.TickHeight()
	var targets netsync.Items[TargetState]
	for e := range w.Contains[syncRow]().Iter() {
		r, ok := e.Get[core.History]().At(tick)
		if !ok {
			continue
		}
		targets.Add(e, netsync.Everyone, TargetState{
			EntityID: uint32(e.ID()), Serial: e.Get[ref.Spawn]().Serial, Kind: interact.Kind(r.Kind), Owner: r.Side.Owner,
			Team: r.Side.Team, X: r.Center.X, Y: r.Center.Y, Radius: r.Radius, Tags: interact.Tags(r.Tags), Until: r.Until,
		})
	}
	lists := targets.Lists(viewers)
	for _, v := range viewers {
		w.SendTo(v.Player, TargetSync{Tick: tick, Targets: lists.For(v)})
	}
}
