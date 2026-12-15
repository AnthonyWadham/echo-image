package echo

import (
	"github.com/argus-labs/world-engine/world"

	"echo_image/pkg/netsync"
	combatcomp "echo_image/shards/game/internal/combat/component"
	"echo_image/shards/game/internal/echo/component"
	effectcomp "echo_image/shards/game/internal/effect/component"
	"echo_image/shards/game/internal/viewer"
)

// EchoSyncSystem (publish) sends each player the Echoes they may see, as EchoSync. One that died this
// tick is sent once more, at HP 0: its row says when it died. O(E) to collect, then one event per
// player.
type EchoSyncSystem struct {
	Viewers viewer.Viewers
	Echoes  world.Read[component.Echo]
	Health  world.Read[combatcomp.Health]
	Effects world.Read[effectcomp.Effects]
	Syncs   world.Emit[EchoSync]
}

func (s EchoSyncSystem) Run(t world.Tick) {
	viewers := s.Viewers.All()
	if len(viewers) == 0 {
		return
	}
	tick := uint64(t.Number)
	echoes := netsync.Items[EchoState]{Teams: s.Viewers.Teams}
	next := tick + 1
	for e, echo := range s.Echoes.All() {
		h, hasHealth := s.Health.Get(e)
		fx, hasEffects := s.Effects.Get(e)
		if !hasHealth || !hasEffects {
			continue
		}
		echoes.Add(e, netsync.Everyone, EchoState{
			EntityID: uint64(e),
			PlayerID: echo.PlayerID,
			Effects:  fx.Shown(next),
			HP:       h.HP,
			MaxHP:    h.MaxHP,
		})
	}
	lists := echoes.Lists(viewers)
	for _, v := range viewers {
		s.Syncs.Send(EchoSync{To: v.Player, Tick: tick, Echoes: lists.For(v)})
	}
}
